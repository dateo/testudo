// Package harender turns an HA pair of the model into what the two nodes
// run: keepalived (VRRP: which node holds the virtual addresses) and
// conntrackd (the connection table, kept in step over the sync link), and
// the two scripts that hand the connection table over when a node becomes
// active or steps back.
package harender

import (
	"fmt"
	"net"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// Options are the node-local facts.
type Options struct {
	SiteID, NodeID string
	// Dir holds the configuration and scripts; it has to be writable by
	// root only, because keepalived runs the scripts as root. RunDir holds
	// pid files, the lock and conntrackd's control socket; its path has to
	// be short (a UNIX socket path has at most 107 characters).
	Dir, RunDir string
	// Fence is the command that tells whether this node may hold the
	// virtual addresses (testudo ha fence --storage DIR); the pair's
	// witnesses and cluster check are added to it. Empty is DefaultFence.
	Fence []string
	// LocalAddresses are the addresses this node has on its interfaces when
	// it renders, virtual ones included (they are left out here). conntrackd
	// ignores them: see the Filter below.
	LocalAddresses []string
}

// DefaultFence is the packaged fence command.
var DefaultFence = []string{"/usr/bin/testudo", "ha", "fence", "--storage", "/var/lib/testudo"}

// File names in Dir.
const (
	KeepalivedConf = "keepalived.conf"
	ConntrackdConf = "conntrackd.conf"
	MasterScript   = "become-active.sh"
	BackupScript   = "become-standby.sh"
	FenceScript    = "fence.sh"
	SyncPort       = 3780
)

// Result is what the HA stage applies on this node.
type Result struct {
	// Enabled is false when this node is in no enabled pair; then nothing
	// of HA runs here.
	Enabled bool              `json:"enabled"`
	Pair    string            `json:"pair,omitempty"`
	Files   map[string]string `json:"files,omitempty"`
	// Interfaces carry VRRP; SyncInterface carries conntrackd; Peer is the
	// partner's sync address. The packet filter lets these in.
	Interfaces    []string `json:"interfaces,omitempty"`
	SyncInterface string   `json:"sync_interface,omitempty"`
	Peer          string   `json:"peer,omitempty"`
	VirtualIPs    []string `json:"virtual_ips,omitempty"`
}

// Render builds the node's HA setup.
func Render(st *confstore.State, opt Options) (Result, error) {
	var res Result
	var pair *model.HAPair
	for _, e := range st.List(model.KindHAPair) {
		p := e.(*model.HAPair)
		if !p.Enabled || !model.AppliesTo(p, opt.SiteID, opt.NodeID) {
			continue
		}
		for _, n := range p.Nodes {
			if n.ID == opt.NodeID {
				if pair != nil {
					return res, fmt.Errorf("harender: node is in two HA pairs, %q and %q", pair.Name, p.Name)
				}
				pair = p
			}
		}
	}
	if pair == nil {
		return res, nil
	}
	var me, peer *model.ClusterNode
	index := 0
	for i, r := range pair.Nodes {
		e, ok := st.Get(model.KindClusterNode, r.ID)
		if !ok {
			return res, fmt.Errorf("harender: pair %q names a node that does not exist", pair.Name)
		}
		if r.ID == opt.NodeID {
			me, index = e.(*model.ClusterNode), i
		} else {
			peer = e.(*model.ClusterNode)
		}
	}
	if me.SyncAddress == "" || peer.SyncAddress == "" {
		return res, fmt.Errorf("harender: pair %q: both nodes need an address on the sync link", pair.Name)
	}
	priority := me.VRRPPriority
	if priority == 0 {
		priority = []int{150, 100}[index]
	}
	advert := pair.AdvertMs
	if advert == 0 {
		advert = 1000
	}
	res = Result{Enabled: true, Pair: pair.Name, Files: map[string]string{}, SyncInterface: st.Device(pair.SyncInterface.ID, opt.SiteID, opt.NodeID), Peer: peer.SyncAddress}

	ctl := func(flag string) string {
		return fmt.Sprintf("/usr/sbin/conntrackd -C %s %s", filepath.Join(opt.Dir, ConntrackdConf), flag)
	}
	// Becoming active: put the partner's connections into the kernel,
	// empty the local cache, ask the partner for everything again and send
	// it ours. Stepping back: start over with the kernel's table and stop
	// pushing state.
	stonith := ""
	if pair.Stonith {
		// The partner this node took over from is powered off if it does
		// not answer; in the background, keepalived does not wait.
		args := append([]string(nil), opt.Fence...)
		if len(args) == 0 {
			args = append(args, DefaultFence...)
		}
		for i, a := range args {
			if a == "fence" {
				args[i] = "stonith"
				break
			}
		}
		quoted := make([]string, len(args))
		for i, a := range args {
			quoted[i] = shellQuote(a)
		}
		stonith = strings.Join(quoted, " ") + " >/dev/null 2>&1 &\n"
	}
	res.Files[MasterScript] = "#!/bin/sh\n# Written by testudo for HA pair " + pair.Name + ".\n" + stonith +
		ctl("-c") + "\n" + ctl("-f") + "\n" + ctl("-R") + "\n" + ctl("-B") + "\nexit 0\n"
	res.Files[BackupScript] = "#!/bin/sh\n# Written by testudo for HA pair " + pair.Name + ".\n" +
		ctl("-t") + "\n" + ctl("-n") + "\nexit 0\n"

	var k strings.Builder
	fmt.Fprintf(&k, "# Written by testudo for HA pair %s; changes are overwritten.\n", pair.Name)
	fmt.Fprintf(&k, "global_defs {\n  router_id %s\n  enable_script_security\n  script_user root\n  vrrp_version 3\n}\n", word(me.Name))
	insts := append([]model.VRRPInstance(nil), pair.Instances...)
	sort.Slice(insts, func(i, j int) bool { return insts[i].VRID < insts[j].VRID })
	names := make([]string, 0, len(insts))
	for _, in := range insts {
		names = append(names, fmt.Sprintf("vi%d", in.VRID))
	}
	fmt.Fprintf(&k, "vrrp_sync_group %s {\n  group {\n", word(pair.Name))
	for _, n := range names {
		fmt.Fprintf(&k, "    %s\n", n)
	}
	fmt.Fprintf(&k, "  }\n  notify_master %q\n  notify_backup %q\n  notify_fault %q\n}\n",
		filepath.Join(opt.Dir, MasterScript), filepath.Join(opt.Dir, BackupScript), filepath.Join(opt.Dir, BackupScript))
	fence := len(pair.Witnesses) > 0 || pair.FenceOnCluster
	if fence {
		args := append([]string(nil), opt.Fence...)
		if len(args) == 0 {
			args = DefaultFence
		}
		for _, w := range pair.Witnesses {
			args = append(args, "--witness", w)
		}
		if pair.FenceOnCluster {
			args = append(args, "--cluster")
		}
		quoted := make([]string, len(args))
		for i, a := range args {
			quoted[i] = shellQuote(a)
		}
		res.Files[FenceScript] = "#!/bin/sh\n# Written by testudo for HA pair " + pair.Name + ": exits 0 while this node may hold the addresses.\nexec " +
			strings.Join(quoted, " ") + "\n"
		// Two failed checks in a row put the instances in FAULT: the
		// addresses go to the partner. Three good ones bring the node back.
		fmt.Fprintf(&k, "vrrp_script fence {\n  script %q\n  interval 2\n  timeout 4\n  fall 2\n  rise 3\n}\n",
			filepath.Join(opt.Dir, FenceScript))
	}
	seen := map[string]bool{}
	for i, in := range insts {
		dev := st.Device(in.Interface.ID, opt.SiteID, opt.NodeID)
		fmt.Fprintf(&k, "vrrp_instance %s {\n  state BACKUP\n  interface %s\n  virtual_router_id %d\n  priority %d\n  advert_int %.2f\n",
			names[i], dev, in.VRID, priority, float64(advert)/1000)
		if !pair.Preempt {
			k.WriteString("  nopreempt\n")
		}
		if fence {
			k.WriteString("  track_script {\n    fence\n  }\n")
		}
		k.WriteString("  virtual_ipaddress {\n")
		for _, ip := range in.VirtualIPs {
			fmt.Fprintf(&k, "    %s dev %s\n", ip, dev)
			res.VirtualIPs = append(res.VirtualIPs, ip)
		}
		k.WriteString("  }\n}\n")
		if !seen[dev] {
			seen[dev] = true
			res.Interfaces = append(res.Interfaces, dev)
		}
	}
	res.Files[KeepalivedConf] = k.String()

	fam := "IPv4"
	if ip := net.ParseIP(me.SyncAddress); ip != nil && ip.To4() == nil {
		fam = "IPv6"
	}
	var c strings.Builder
	fmt.Fprintf(&c, "# Written by testudo for HA pair %s; changes are overwritten.\n", pair.Name)
	fmt.Fprintf(&c, "Sync {\n  Mode FTFW {\n    DisableExternalCache Off\n  }\n  UDP {\n    %s_address %s\n    %s_Destination_Address %s\n    Port %d\n    Interface %s\n    Checksum on\n  }\n}\n",
		fam, me.SyncAddress, fam, peer.SyncAddress, SyncPort, res.SyncInterface)
	fmt.Fprintf(&c, "General {\n  HashSize 32768\n  HashLimit 131072\n  LockFile %s\n  UNIX {\n    Path %s\n  }\n  Syslog off\n  NetlinkEventsReliable On\n",
		filepath.Join(opt.RunDir, "conntrackd.lock"), filepath.Join(opt.RunDir, "conntrackd.ctl"))
	// Loopback, the sync link and the node's own addresses stay out of the
	// sync: their connections end on this node and never move to the
	// partner. The filter also spares them when conntrackd empties the
	// kernel's table a minute after the node steps back (become-standby.sh,
	// -t): the node's own sessions (SSH, the console, BGP) would lose their
	// entries, and with nf_conntrack_tcp_loose off (the SYN proxy) their
	// next packet is invalid and dropped.
	c.WriteString("  Filter From Kernelspace {\n    Address Ignore {\n")
	for _, a := range ignoredAddresses(pair, me.SyncAddress, peer.SyncAddress, opt.LocalAddresses) {
		if net.ParseIP(a).To4() != nil {
			fmt.Fprintf(&c, "      IPv4_address %s\n", a)
		} else {
			fmt.Fprintf(&c, "      IPv6_address %s\n", a)
		}
	}
	c.WriteString("    }\n  }\n}\n")
	res.Files[ConntrackdConf] = c.String()
	sort.Strings(res.Interfaces)
	return res, nil
}

func word(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, s)
}

// shellQuote quotes a word for sh.
func shellQuote(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./:=@") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ignoredAddresses lists the addresses conntrackd leaves alone: loopback,
// both sync addresses and the node's own, without the pair's virtual
// addresses (connections to those move with them), each once, loopback and
// the sync link first and the rest sorted.
func ignoredAddresses(pair *model.HAPair, mine, peers string, local []string) []string {
	virtual := map[string]bool{}
	for _, in := range pair.Instances {
		for _, v := range in.VirtualIPs {
			if ip, _, err := net.ParseCIDR(v); err == nil {
				virtual[ip.String()] = true
			} else if ip := net.ParseIP(v); ip != nil {
				virtual[ip.String()] = true
			}
		}
	}
	out := []string{"127.0.0.1", "::1"}
	seen := map[string]bool{"127.0.0.1": true, "::1": true}
	add := func(a string) {
		ip := net.ParseIP(a)
		if ip == nil || virtual[ip.String()] || seen[ip.String()] {
			return
		}
		seen[ip.String()] = true
		out = append(out, ip.String())
	}
	add(mine)
	add(peers)
	own := make([]string, 0, len(local))
	for _, a := range local {
		if ip := net.ParseIP(a); ip != nil && !ip.IsLoopback() && !seen[ip.String()] && !virtual[ip.String()] {
			own = append(own, ip.String())
		}
	}
	sort.Strings(own)
	for _, a := range own {
		add(a)
	}
	return out
}
