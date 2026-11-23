package icmpecho

import (
	"context"
	"errors"
	"syscall"
	"testing"

	"golang.org/x/net/icmp"
)

// Where the ping socket is refused (Ubuntu's ping_group_range "1 0"), the
// probe takes a raw socket instead of failing. Found in the scan lab: the
// gateway monitor reported "socket: permission denied" for its gateway.
func TestFallsBackToARawSocket(t *testing.T) {
	defer func() { listen = icmp.ListenPacket }()
	var tried []string
	listen = func(network, address string) (*icmp.PacketConn, error) {
		tried = append(tried, network)
		return nil, &errorString{network, syscall.EACCES}
	}
	_, err := Echo(context.Background(), "192.0.2.1", []byte("x"))
	if len(tried) != 2 || tried[0] != "udp4" || tried[1] != "ip4:icmp" {
		t.Fatalf("sockets tried: %v", tried)
	}
	if !errors.Is(err, syscall.EACCES) {
		t.Fatalf("error: %v", err)
	}
	tried = nil
	Echo(context.Background(), "2001:db8::1", []byte("x"))
	if len(tried) != 2 || tried[0] != "udp6" || tried[1] != "ip6:ipv6-icmp" {
		t.Fatalf("sockets tried for IPv6: %v", tried)
	}
}

// The loopback answers through whichever socket this system allows.
func TestEchoesTheLoopback(t *testing.T) {
	rtt, err := Echo(context.Background(), "127.0.0.1", []byte("testudo"))
	if err != nil {
		t.Skipf("no ICMP socket for this user here: %v", err)
	}
	if rtt <= 0 {
		t.Fatalf("round trip %v", rtt)
	}
}

func TestRefusesWhatIsNoAddress(t *testing.T) {
	if _, err := Echo(context.Background(), "gw.example", nil); err == nil {
		t.Fatal("a name was taken for an address")
	}
}

type errorString struct {
	op  string
	err error
}

func (e *errorString) Error() string { return e.op + ": " + e.err.Error() }
func (e *errorString) Unwrap() error { return e.err }
