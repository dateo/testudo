// Package dnstap reads what the resolver answered whom (§6.1 of
// docs/development/testing/journeys.md, ADR I6): Unbound writes dnstap to a Unix
// socket, this reads its client responses, and a flow to an address is
// joined with the name its client asked for just before ("the client
// resolved graph.microsoft.com"), not only the address.
//
// It speaks Frame Streams (bidirectional, as Unbound does on a Unix
// socket) and decodes the few protobuf fields of dnstap.Dnstap it needs
// by hand, so no module is added.
package dnstap

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// ContentType is what the frames carry.
const ContentType = "protobuf:dnstap.Dnstap"

// Frame Streams control frames.
const (
	ctrlAccept = 0x01
	ctrlStart  = 0x02
	ctrlStop   = 0x03
	ctrlReady  = 0x04
	ctrlFinish = 0x05

	fieldContentType = 0x01
)

// Answer is one answer the resolver gave a client.
type Answer struct {
	Client netip.Addr
	Name   string
	Addrs  []netip.Addr
	At     time.Time
	// PTR is the name a reverse query answered, for the address in Addrs.
	PTR string
	// TTL is the shortest time to live of the address records.
	TTL time.Duration
}

// Window is how long after an answer a connection is joined with it.
const Window = 60 * time.Second

// Recent keeps the answers of the last Window per client. Safe for
// concurrent use.
type Recent struct {
	mu    sync.Mutex
	by    map[netip.Addr][]Answer
	keep  time.Duration
	total uint64
	names *Names
	// watchers are told of every address answer (access by lookup, ADR
	// 0036 DA5).
	watchers []func(Answer)
}

// Names is what the answers said of each address, kept a day (ADR 0032,
// E4): the name a reverse query answered and the names clients resolved
// to it. It answers "what is this address called" without a live query.
// Safe for concurrent use.
type Names struct {
	mu  sync.Mutex
	by  map[netip.Addr]*Seen
	max int
}

// Seen is what the answers said of one address.
type Seen struct {
	PTR      string    `json:"ptr,omitempty"`
	PTRAt    time.Time `json:"ptr_at,omitzero"`
	Resolved []string  `json:"resolved,omitempty"` // names that answered with it, newest first, at most 5
	At       time.Time `json:"at"`                 // when it was last seen in an answer
}

// NamesKeep is how long an address's names are kept; NamesMax how many
// addresses at most.
const (
	NamesKeep = 24 * time.Hour
	NamesMax  = 100_000
)

func (n *Names) add(a Answer) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, x := range a.Addrs {
		s := n.by[x]
		if s == nil {
			if len(n.by) >= n.max {
				n.evict(a.At)
			}
			s = &Seen{}
			n.by[x] = s
		}
		s.At = a.At
		if a.PTR != "" {
			s.PTR, s.PTRAt = a.PTR, a.At
			continue
		}
		if i := slices.Index(s.Resolved, a.Name); i >= 0 {
			s.Resolved = slices.Delete(s.Resolved, i, i+1)
		}
		s.Resolved = append([]string{a.Name}, s.Resolved...)
		if len(s.Resolved) > 5 {
			s.Resolved = s.Resolved[:5]
		}
	}
}

// evict drops what is older than NamesKeep, and if that is not enough the
// oldest tenth.
func (n *Names) evict(now time.Time) {
	for a, s := range n.by {
		if now.Sub(s.At) > NamesKeep {
			delete(n.by, a)
		}
	}
	if len(n.by) < n.max {
		return
	}
	ats := make([]time.Time, 0, len(n.by))
	for _, s := range n.by {
		ats = append(ats, s.At)
	}
	slices.SortFunc(ats, func(a, b time.Time) int { return a.Compare(b) })
	cut := ats[len(ats)/10]
	for a, s := range n.by {
		if !s.At.After(cut) {
			delete(n.by, a)
		}
	}
}

// Of is what the answers of the last day said of an address.
func (n *Names) Of(a netip.Addr, now time.Time) (Seen, bool) {
	if n == nil {
		return Seen{}, false
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	s := n.by[a.Unmap()]
	if s == nil || now.Sub(s.At) > NamesKeep {
		return Seen{}, false
	}
	out := *s
	out.Resolved = slices.Clone(s.Resolved)
	return out, true
}

// Names is the store of names per address the answers fill.
func (r *Recent) Names() *Names { return r.names }

// Total is how many answers were added since start.
func (r *Recent) Total() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.total
}

// NewRecent keeps answers for keep (Window when zero).
func NewRecent(keep time.Duration) *Recent {
	if keep == 0 {
		keep = Window
	}
	return &Recent{by: map[netip.Addr][]Answer{}, keep: keep, names: &Names{by: map[netip.Addr]*Seen{}, max: NamesMax}}
}

// Watch calls f with every answer added from now on (an address answer,
// not a reverse one), outside the store's lock.
func (r *Recent) Watch(f func(Answer)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.watchers = append(r.watchers, f)
}

// Add records an answer.
func (r *Recent) Add(a Answer) {
	if r.names != nil {
		r.names.add(a)
	}
	if a.PTR == "" {
		r.mu.Lock()
		ws := r.watchers
		r.mu.Unlock()
		for _, f := range ws {
			f(a)
		}
	}
	if a.PTR != "" {
		return // a reverse answer joins no connection
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.total++
	list := r.by[a.Client]
	cut := a.At.Add(-r.keep)
	i := 0
	for i < len(list) && list[i].At.Before(cut) {
		i++
	}
	r.by[a.Client] = append(list[i:], a)
}

// Name is the name client last resolved to server at or before at, within
// the window; "" when none.
func (r *Recent) Name(client, server string, at time.Time) string {
	c, err1 := netip.ParseAddr(client)
	s, err2 := netip.ParseAddr(server)
	if err1 != nil || err2 != nil {
		return ""
	}
	c, s = c.Unmap(), s.Unmap()
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.by[c]
	for i := len(list) - 1; i >= 0; i-- {
		a := list[i]
		if a.At.After(at.Add(time.Second)) || at.Sub(a.At) > r.keep {
			continue
		}
		for _, x := range a.Addrs {
			if x == s {
				return a.Name
			}
		}
	}
	return ""
}

// Listen serves the socket until ctx ends, adding every client response
// to recent.
func Listen(ctx context.Context, path string, recent *Recent) error {
	_ = os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	// Unbound runs as its own user and connects to it.
	_ = os.Chmod(path, 0o666)
	go func() { <-ctx.Done(); ln.Close() }()
	for {
		c, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		go func() {
			defer c.Close()
			_ = Serve(c, func(frame []byte) {
				if a, ok := Decode(frame); ok {
					recent.Add(a)
				}
			})
		}()
	}
}

// Serve speaks the reader's side of a bidirectional Frame Stream: it
// answers READY with ACCEPT, takes data frames after START until STOP, and
// answers STOP with FINISH.
func Serve(rw io.ReadWriter, data func([]byte)) error {
	br := bufio.NewReader(rw)
	started := false
	for {
		var n uint32
		if err := binary.Read(br, binary.BigEndian, &n); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		if n > 0 {
			if n > 1<<20 {
				return errors.New("dnstap: frame too large")
			}
			buf := make([]byte, n)
			if _, err := io.ReadFull(br, buf); err != nil {
				return err
			}
			if started {
				data(buf)
			}
			continue
		}
		// A control frame: its length, its type, its fields.
		var clen, ctype uint32
		if err := binary.Read(br, binary.BigEndian, &clen); err != nil {
			return err
		}
		if clen < 4 || clen > 512 {
			return errors.New("dnstap: bad control frame")
		}
		body := make([]byte, clen)
		if _, err := io.ReadFull(br, body); err != nil {
			return err
		}
		ctype = binary.BigEndian.Uint32(body)
		switch ctype {
		case ctrlReady:
			if _, err := rw.Write(control(ctrlAccept, ContentType)); err != nil {
				return err
			}
		case ctrlStart:
			started = true
		case ctrlStop:
			_, err := rw.Write(control(ctrlFinish, ""))
			return err
		}
	}
}

// control is a control frame with an optional content type field.
func control(typ uint32, contentType string) []byte {
	body := binary.BigEndian.AppendUint32(nil, typ)
	if contentType != "" {
		body = binary.BigEndian.AppendUint32(body, fieldContentType)
		body = binary.BigEndian.AppendUint32(body, uint32(len(contentType)))
		body = append(body, contentType...)
	}
	out := binary.BigEndian.AppendUint32(nil, 0)
	out = binary.BigEndian.AppendUint32(out, uint32(len(body)))
	return append(out, body...)
}

// dnstap.Message.Type of a resolver's answer to a client.
const clientResponse = 6

// Decode reads a dnstap.Dnstap frame: a client response with the name
// asked and the addresses answered. Other messages are not answers.
func Decode(frame []byte) (Answer, bool) {
	msg, ok := field(frame, 14) // Dnstap.message
	if !ok {
		return Answer{}, false
	}
	typ, _ := varintField(msg, 1)
	if typ != clientResponse {
		return Answer{}, false
	}
	qa, _ := field(msg, 4) // query_address: the client
	client, ok := netip.AddrFromSlice(qa)
	if !ok {
		return Answer{}, false
	}
	sec, _ := varintField(msg, 12) // response_time_sec
	resp, ok := field(msg, 14)     // response_message
	if !ok {
		return Answer{}, false
	}
	var p dnsmessage.Parser
	if _, err := p.Start(resp); err != nil {
		return Answer{}, false
	}
	q, err := p.Question()
	if err != nil {
		return Answer{}, false
	}
	_ = p.SkipAllQuestions()
	a := Answer{Client: client.Unmap(), Name: strings.TrimSuffix(strings.ToLower(q.Name.String()), "."), At: time.Unix(int64(sec), 0).UTC()}
	for {
		h, err := p.AnswerHeader()
		if err != nil {
			break
		}
		ttl := func() {
			if d := time.Duration(h.TTL) * time.Second; a.TTL == 0 || d < a.TTL {
				a.TTL = d
			}
		}
		switch h.Type {
		case dnsmessage.TypeA:
			r, err := p.AResource()
			if err == nil {
				a.Addrs = append(a.Addrs, netip.AddrFrom4(r.A))
				ttl()
			}
		case dnsmessage.TypeAAAA:
			r, err := p.AAAAResource()
			if err == nil {
				a.Addrs = append(a.Addrs, netip.AddrFrom16(r.AAAA))
				ttl()
			}
		case dnsmessage.TypePTR:
			r, err := p.PTRResource()
			if addr, ok := reverseAddr(a.Name); err == nil && ok && a.PTR == "" {
				a.PTR = strings.TrimSuffix(strings.ToLower(r.PTR.String()), ".")
				a.Addrs = []netip.Addr{addr}
			}
		default:
			_ = p.SkipAnswer()
		}
	}
	return a, len(a.Addrs) > 0
}

// reverseAddr reads the address of a reverse name: 4.3.2.1.in-addr.arpa,
// or the 32 nibbles of an ip6.arpa name.
func reverseAddr(name string) (netip.Addr, bool) {
	if rest, ok := strings.CutSuffix(name, ".in-addr.arpa"); ok {
		p := strings.Split(rest, ".")
		if len(p) != 4 {
			return netip.Addr{}, false
		}
		slices.Reverse(p)
		a, err := netip.ParseAddr(strings.Join(p, "."))
		return a, err == nil && a.Is4()
	}
	if rest, ok := strings.CutSuffix(name, ".ip6.arpa"); ok {
		p := strings.Split(rest, ".")
		if len(p) != 32 {
			return netip.Addr{}, false
		}
		slices.Reverse(p)
		var b strings.Builder
		for i, x := range p {
			if len(x) != 1 {
				return netip.Addr{}, false
			}
			if i > 0 && i%4 == 0 {
				b.WriteByte(':')
			}
			b.WriteString(x)
		}
		a, err := netip.ParseAddr(b.String())
		return a, err == nil
	}
	return netip.Addr{}, false
}

// field is the first length-delimited field num of a protobuf message.
func field(b []byte, num uint64) ([]byte, bool) {
	for len(b) > 0 {
		key, n := uvarint(b)
		if n <= 0 {
			return nil, false
		}
		b = b[n:]
		f, wt := key>>3, key&7
		switch wt {
		case 0:
			_, n = uvarint(b)
			if n <= 0 {
				return nil, false
			}
			b = b[n:]
		case 1:
			if len(b) < 8 {
				return nil, false
			}
			b = b[8:]
		case 5:
			if len(b) < 4 {
				return nil, false
			}
			b = b[4:]
		case 2:
			l, n := uvarint(b)
			if n <= 0 || uint64(len(b)-n) < l {
				return nil, false
			}
			if f == num {
				return b[n : n+int(l)], true
			}
			b = b[n+int(l):]
		default:
			return nil, false
		}
	}
	return nil, false
}

// varintField is the first varint field num of a protobuf message.
func varintField(b []byte, num uint64) (uint64, bool) {
	for len(b) > 0 {
		key, n := uvarint(b)
		if n <= 0 {
			return 0, false
		}
		b = b[n:]
		f, wt := key>>3, key&7
		switch wt {
		case 0:
			v, n := uvarint(b)
			if n <= 0 {
				return 0, false
			}
			if f == num {
				return v, true
			}
			b = b[n:]
		case 1:
			if len(b) < 8 {
				return 0, false
			}
			b = b[8:]
		case 5:
			if len(b) < 4 {
				return 0, false
			}
			b = b[4:]
		case 2:
			l, n := uvarint(b)
			if n <= 0 || uint64(len(b)-n) < l {
				return 0, false
			}
			b = b[n+int(l):]
		default:
			return 0, false
		}
	}
	return 0, false
}

func uvarint(b []byte) (uint64, int) { return binary.Uvarint(b) }
