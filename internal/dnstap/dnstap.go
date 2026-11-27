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
}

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
	return &Recent{by: map[netip.Addr][]Answer{}, keep: keep}
}

// Add records an answer.
func (r *Recent) Add(a Answer) {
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
		switch h.Type {
		case dnsmessage.TypeA:
			r, err := p.AResource()
			if err == nil {
				a.Addrs = append(a.Addrs, netip.AddrFrom4(r.A))
			}
		case dnsmessage.TypeAAAA:
			r, err := p.AAAAResource()
			if err == nil {
				a.Addrs = append(a.Addrs, netip.AddrFrom16(r.AAAA))
			}
		default:
			_ = p.SkipAnswer()
		}
	}
	return a, len(a.Addrs) > 0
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
