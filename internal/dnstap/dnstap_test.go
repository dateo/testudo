package dnstap

import (
	"encoding/binary"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// pb builds protobuf fields.
func pbBytes(num uint64, v []byte) []byte {
	out := binary.AppendUvarint(nil, num<<3|2)
	out = binary.AppendUvarint(out, uint64(len(v)))
	return append(out, v...)
}
func pbVarint(num, v uint64) []byte {
	return binary.AppendUvarint(binary.AppendUvarint(nil, num<<3), v)
}

// frame is a dnstap client response: client asked name, answered addrs.
func frame(t *testing.T, client, name string, at time.Time, addrs ...string) []byte {
	t.Helper()
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{Response: true})
	_ = b.StartQuestions()
	n := dnsmessage.MustNewName(name + ".")
	_ = b.Question(dnsmessage.Question{Name: n, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET})
	_ = b.StartAnswers()
	for _, a := range addrs {
		ip := netip.MustParseAddr(a)
		h := dnsmessage.ResourceHeader{Name: n, Class: dnsmessage.ClassINET, TTL: 60}
		if ip.Is4() {
			_ = b.AResource(h, dnsmessage.AResource{A: ip.As4()})
		} else {
			_ = b.AAAAResource(h, dnsmessage.AAAAResource{AAAA: ip.As16()})
		}
	}
	resp, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	c := netip.MustParseAddr(client).AsSlice()
	msg := append(pbVarint(1, clientResponse), pbBytes(4, c)...)
	msg = append(msg, pbVarint(12, uint64(at.Unix()))...)
	msg = append(msg, pbBytes(14, resp)...)
	return append(pbVarint(15, 1), pbBytes(14, msg)...)
}

func TestDecode(t *testing.T) {
	at := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	a, ok := Decode(frame(t, "10.0.0.5", "graph.microsoft.com", at, "20.190.151.68", "2603:1026::1"))
	if !ok || a.Client.String() != "10.0.0.5" || a.Name != "graph.microsoft.com" || len(a.Addrs) != 2 || !a.At.Equal(at) {
		t.Fatalf("%v %+v", ok, a)
	}
	// A client query (no answer yet) is not an answer.
	q := append(pbVarint(1, 5), pbBytes(4, []byte{10, 0, 0, 5})...)
	if _, ok := Decode(pbBytes(14, q)); ok {
		t.Error("a query was taken")
	}
	if _, ok := Decode([]byte{0xff, 0xff}); ok {
		t.Error("garbage was taken")
	}
}

// The reader's side of Frame Streams: READY → ACCEPT, START, data, STOP →
// FINISH.
func TestFrameStream(t *testing.T) {
	a, b := net.Pipe()
	got := make(chan []byte, 1)
	done := make(chan error, 1)
	go func() { done <- Serve(b, func(f []byte) { got <- f }) }()
	ctrl := func(typ uint32, ct string) {
		if _, err := a.Write(control(typ, ct)); err != nil {
			t.Fatal(err)
		}
	}
	readCtrl := func() uint32 {
		hdr := make([]byte, 12)
		if _, err := io.ReadFull(a, hdr); err != nil {
			t.Fatal(err)
		}
		body := make([]byte, binary.BigEndian.Uint32(hdr[4:8])-4)
		if _, err := io.ReadFull(a, body); err != nil {
			t.Fatal(err)
		}
		return binary.BigEndian.Uint32(hdr[8:12])
	}
	ctrl(ctrlReady, ContentType)
	if typ := readCtrl(); typ != ctrlAccept {
		t.Fatalf("answer to READY: %d", typ)
	}
	ctrl(ctrlStart, ContentType)
	payload := []byte("dnstap frame")
	_, _ = a.Write(binary.BigEndian.AppendUint32(nil, uint32(len(payload))))
	_, _ = a.Write(payload)
	if f := <-got; string(f) != "dnstap frame" {
		t.Fatalf("frame %q", f)
	}
	ctrl(ctrlStop, "")
	if typ := readCtrl(); typ != ctrlFinish {
		t.Fatalf("answer to STOP: %d", typ)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// §6.4 DNS name: a flow to a CDN address carries the name the client
// resolved just before; another client's answer, or one too old, does not
// count.
func TestJoinWithinTheWindow(t *testing.T) {
	r := NewRecent(0)
	at := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	a, _ := Decode(frame(t, "10.0.0.5", "graph.microsoft.com", at, "20.190.151.68"))
	r.Add(a)
	if got := r.Name("10.0.0.5", "20.190.151.68", at.Add(2*time.Second)); got != "graph.microsoft.com" {
		t.Errorf("join: %q", got)
	}
	if got := r.Name("10.0.0.6", "20.190.151.68", at.Add(2*time.Second)); got != "" {
		t.Errorf("another client: %q", got)
	}
	if got := r.Name("10.0.0.5", "20.190.151.68", at.Add(2*time.Minute)); got != "" {
		t.Errorf("too old: %q", got)
	}
}
