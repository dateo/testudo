package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/netip"
	"os"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"

	"github.com/noahzmr/testudo/internal/config"
)

// cmdHA handles `testudo ha fence`, which keepalived runs every two seconds
// on a fenced HA pair: it exits 0 while this node may hold the virtual
// addresses and 1 (saying why) when it may not; and `testudo ha stonith`,
// which keepalived runs when the node becomes active: the running daemon
// powers the partner off if it does not answer.
func cmdHA(args []string) error {
	if len(args) > 0 && args[0] == "stonith" {
		return haStonith(args[1:])
	}
	if len(args) == 0 || args[0] != "fence" {
		return errors.New("usage: testudo ha fence [--witness ADDR]... [--cluster] [--storage DIR] | testudo ha stonith [--storage DIR]")
	}
	cfg := config.Default()
	fs := flag.NewFlagSet("ha fence", flag.ExitOnError)
	storageDir := fs.String("storage", cfg.StorageDir, "storage directory (for --cluster)")
	needCluster := fs.Bool("cluster", false, "also need the running daemon to be in contact with the cluster's majority")
	timeout := fs.Duration("timeout", time.Second, "how long a witness has to answer")
	var witnesses multiFlag
	fs.Var(&witnesses, "witness", "an address this node must reach (repeat; one answer is enough)")
	_ = fs.Parse(args[1:])
	if err := fenceCheck(witnesses, *needCluster, *storageDir, *timeout); err != nil {
		fmt.Fprintln(os.Stderr, "fence: "+err.Error())
		os.Exit(1)
	}
	return nil
}

func haStonith(args []string) error {
	cfg := config.Default()
	fs := flag.NewFlagSet("ha stonith", flag.ExitOnError)
	storageDir := fs.String("storage", cfg.StorageDir, "storage directory")
	_ = fs.Parse(args)
	c, err := dialControl(*storageDir)
	if err != nil {
		return err
	}
	// Confirming a power-off can take a minute, asking the partner a few
	// seconds.
	c.hc.Timeout = 3 * time.Minute
	var out struct {
		Result string `json:"result"`
	}
	if err := c.call("POST", "/api/v1/ha/stonith", nil, 0, &out); err != nil {
		return fmt.Errorf("stonith: %w", err)
	}
	fmt.Println(out.Result)
	return nil
}

type multiFlag []string

func (m *multiFlag) String() string     { return fmt.Sprint(*m) }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func fenceCheck(witnesses []string, needCluster bool, storage string, timeout time.Duration) error {
	if len(witnesses) > 0 {
		reached := false
		var last error
		for _, w := range witnesses {
			if err := ping(w, timeout); err == nil {
				reached = true
				break
			} else {
				last = err
			}
		}
		if !reached {
			return fmt.Errorf("no witness answers (%v)", last)
		}
	}
	if needCluster {
		c, err := dialControl(storage)
		if err != nil {
			return err
		}
		c.hc.Timeout = 3 * time.Second
		var st struct {
			Member bool `json:"member"`
			Quorum bool `json:"quorum"`
		}
		if err := c.call("GET", "/api/v1/cluster", nil, 0, &st); err != nil {
			return fmt.Errorf("the daemon does not answer: %w", err)
		}
		if st.Member && !st.Quorum {
			return errors.New("this member has lost the cluster's majority")
		}
	}
	return nil
}

// ping sends one ICMP echo and waits for its reply: on a raw socket as
// root, or on a ping socket where the system allows that.
func ping(addr string, timeout time.Duration) error {
	ip, err := netip.ParseAddr(addr)
	if err != nil {
		return err
	}
	ip = ip.Unmap()
	network, proto, typ, reply := "ip4:icmp", 1, icmp.Type(ipv4.ICMPTypeEcho), icmp.Type(ipv4.ICMPTypeEchoReply)
	if ip.Is6() {
		network, proto, typ, reply = "ip6:ipv6-icmp", 58, ipv6.ICMPTypeEchoRequest, ipv6.ICMPTypeEchoReply
	}
	c, err := icmp.ListenPacket(network, "")
	var dst net.Addr = &net.IPAddr{IP: ip.AsSlice()}
	if err != nil {
		udp := "udp4"
		if ip.Is6() {
			udp = "udp6"
		}
		if c, err = icmp.ListenPacket(udp, ""); err != nil {
			return err
		}
		dst = &net.UDPAddr{IP: ip.AsSlice()}
	}
	defer c.Close()
	id := os.Getpid() & 0xffff
	msg := icmp.Message{Type: typ, Body: &icmp.Echo{ID: id, Seq: 1, Data: []byte("testudo-fence")}}
	b, err := msg.Marshal(nil)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	deadline, _ := ctx.Deadline()
	_ = c.SetDeadline(deadline)
	if _, err := c.WriteTo(b, dst); err != nil {
		return err
	}
	buf := make([]byte, 1500)
	for {
		n, from, err := c.ReadFrom(buf)
		if err != nil {
			return fmt.Errorf("%s: %w", addr, err)
		}
		m, err := icmp.ParseMessage(proto, buf[:n])
		if err != nil || m.Type != reply {
			continue
		}
		fromIP := from.String()
		if u, ok := from.(*net.UDPAddr); ok {
			fromIP = u.IP.String()
		} else if a, ok := from.(*net.IPAddr); ok {
			fromIP = a.IP.String()
		}
		if p, perr := netip.ParseAddr(fromIP); perr == nil && p.Unmap() == ip {
			return nil
		}
	}
}
