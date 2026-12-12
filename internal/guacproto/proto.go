// Package guacproto speaks the Guacamole protocol to guacd: instructions
// as guacd writes them, and the select/connect handshake the console's
// tunnel makes before it copies a session's instructions both ways
// (docs/decisions/0046-managed-guacd.md).
//
// An instruction is elements separated by "," and ended by ";"; each
// element is its length in Unicode code points, a ".", and its value:
//
//	4.size,4.1024,3.768;
//
// The first element is the opcode. The opcode "" is the tunnel's own
// (guacamole-common-js's internal opcode): it never reaches guacd.
package guacproto

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxInstruction bounds one instruction, as guacd does (8 KiB); an image
// is sent as many blobs.
const MaxInstruction = 8192

// Instruction is one decoded instruction.
type Instruction struct {
	Opcode string
	Args   []string
}

// Encode writes an instruction.
func Encode(opcode string, args ...string) []byte {
	var b strings.Builder
	elem := func(s string) {
		b.WriteString(strconv.Itoa(utf8.RuneCountInString(s)))
		b.WriteByte('.')
		b.WriteString(s)
	}
	elem(opcode)
	for _, a := range args {
		b.WriteByte(',')
		elem(a)
	}
	b.WriteByte(';')
	return []byte(b.String())
}

// String is the instruction encoded.
func (in Instruction) String() string { return string(Encode(in.Opcode, in.Args...)) }

// ErrMalformed is the error of input that is not instructions.
var ErrMalformed = errors.New("guacproto: malformed instruction")

// Reader reads instructions from a stream.
type Reader struct{ r *bufio.Reader }

// NewReader reads from r.
func NewReader(r io.Reader) *Reader { return &Reader{r: bufio.NewReaderSize(r, MaxInstruction)} }

// Buffered is how many bytes are read from the stream but not returned.
func (r *Reader) Buffered() int { return r.r.Buffered() }

// Read returns the next instruction and its bytes as they came.
func (r *Reader) Read() (Instruction, []byte, error) {
	var in Instruction
	raw := make([]byte, 0, 64)
	first := true
	for {
		n := 0
		digits := 0
		for {
			c, err := r.r.ReadByte()
			if err != nil {
				if err == io.EOF && (!first || digits > 0) {
					err = io.ErrUnexpectedEOF
				}
				return in, nil, err
			}
			raw = append(raw, c)
			if c == '.' {
				break
			}
			if c < '0' || c > '9' || digits >= 5 {
				return in, nil, ErrMalformed
			}
			n = n*10 + int(c-'0')
			digits++
		}
		if digits == 0 {
			return in, nil, ErrMalformed
		}
		start := len(raw)
		for i := 0; i < n; i++ {
			c, _, err := r.r.ReadRune()
			if err != nil {
				return in, nil, io.ErrUnexpectedEOF
			}
			raw = utf8.AppendRune(raw, c)
			if len(raw) > MaxInstruction {
				return in, nil, fmt.Errorf("%w: longer than %d bytes", ErrMalformed, MaxInstruction)
			}
		}
		val := string(raw[start:])
		if first {
			in.Opcode = val
			first = false
		} else {
			in.Args = append(in.Args, val)
		}
		c, err := r.r.ReadByte()
		if err != nil {
			return in, nil, io.ErrUnexpectedEOF
		}
		raw = append(raw, c)
		switch c {
		case ';':
			return in, raw, nil
		case ',':
		default:
			return in, nil, ErrMalformed
		}
	}
}

// Parse decodes all of a buffer's whole instructions; rest is the start
// of one that is not complete yet.
func Parse(b []byte) (ins []Instruction, rest []byte, err error) {
	for len(b) > 0 {
		end, ok := complete(b)
		if !ok {
			return ins, b, nil
		}
		in, _, err := NewReader(strings.NewReader(string(b[:end]))).Read()
		if err != nil {
			return ins, nil, err
		}
		ins = append(ins, in)
		b = b[end:]
	}
	return ins, nil, nil
}

// complete is the length of the first whole instruction of b.
func complete(b []byte) (int, bool) {
	i := 0
	for {
		n, digits := 0, 0
		for i < len(b) && b[i] != '.' {
			if b[i] < '0' || b[i] > '9' || digits >= 5 {
				return len(b), true // malformed: Read says so
			}
			n = n*10 + int(b[i]-'0')
			digits++
			i++
		}
		if i >= len(b) {
			return 0, false
		}
		i++
		for ; n > 0; n-- {
			if i >= len(b) {
				return 0, false
			}
			_, size := utf8.DecodeRune(b[i:])
			if size == 1 && !utf8.FullRune(b[i:]) {
				return 0, false
			}
			i += size
		}
		if i >= len(b) {
			return 0, false
		}
		switch b[i] {
		case ';':
			return i + 1, true
		case ',':
			i++
		default:
			return len(b), true
		}
	}
}

// Config is what the console asks guacd for.
type Config struct {
	Protocol string            // ssh, rdp
	Params   map[string]string // the connection's parameters by name
	Width    int
	Height   int
	DPI      int
	Audio    []string // mimetypes the browser plays
	Video    []string
	Image    []string // beyond PNG and JPEG
	Timezone string
}

// Handshake selects the protocol, answers guacd's args with the
// parameters it knows (empty for the others: guacd then asks the user
// with "required" during the session, a password for instance) and waits
// for ready. It returns the connection's ID; the stream is the session
// from then on.
func Handshake(ctx context.Context, conn net.Conn, r *Reader, cfg Config) (string, error) {
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
		defer conn.SetDeadline(time.Time{})
	}
	write := func(op string, args ...string) error {
		_, err := conn.Write(Encode(op, args...))
		return err
	}
	if err := write("select", cfg.Protocol); err != nil {
		return "", err
	}
	args, err := expect(r, "args")
	if err != nil {
		return "", err
	}
	values := make([]string, len(args.Args))
	for i, name := range args.Args {
		if i == 0 && strings.HasPrefix(name, "VERSION_") {
			// The protocol version is answered with ours.
			values[i] = "VERSION_1_5_0"
			continue
		}
		values[i] = cfg.Params[name]
	}
	w, h, dpi := cfg.Width, cfg.Height, cfg.DPI
	if w <= 0 || h <= 0 {
		w, h = 1024, 768
	}
	if dpi <= 0 {
		dpi = 96
	}
	steps := [][]string{
		{"size", strconv.Itoa(w), strconv.Itoa(h), strconv.Itoa(dpi)},
		append([]string{"audio"}, cfg.Audio...),
		append([]string{"video"}, cfg.Video...),
		append([]string{"image"}, cfg.Image...),
	}
	if cfg.Timezone != "" {
		steps = append(steps, []string{"timezone", cfg.Timezone})
	}
	steps = append(steps, append([]string{"connect"}, values...))
	for _, s := range steps {
		if err := write(s[0], s[1:]...); err != nil {
			return "", err
		}
	}
	ready, err := expect(r, "ready")
	if err != nil {
		return "", err
	}
	if len(ready.Args) != 1 {
		return "", fmt.Errorf("%w: ready without a connection ID", ErrMalformed)
	}
	return ready.Args[0], nil
}

// expect reads the next instruction and wants op; guacd's error says why.
func expect(r *Reader, op string) (Instruction, error) {
	in, _, err := r.Read()
	if err != nil {
		return in, fmt.Errorf("guacd: waiting for %s: %w", op, err)
	}
	if in.Opcode == "error" {
		msg := "error"
		if len(in.Args) > 0 {
			msg = in.Args[0]
		}
		return in, fmt.Errorf("guacd: %s", msg)
	}
	if in.Opcode != op {
		return in, fmt.Errorf("guacd: %s instead of %s", in.Opcode, op)
	}
	return in, nil
}
