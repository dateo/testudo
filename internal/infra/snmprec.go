package infra

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Recordings of walks (N1 of docs/development/design-system/network-devices/
// adr-network-devices.md) are kept in snmpsim's .snmprec format, one
// variable a line, `OID|TAG|VALUE`, so a recording can also be served by
// snmpsim for a manual test. Two additions, both comment lines snmpsim
// does not read (strip them with `grep -v '^#'` to serve a file):
//
//	# key: value            a header line (device, recorded at, source, …)
//	# context: vlan-20      the variables after it were read in that SNMP
//	                        context (Cisco's per-VLAN bridge tables)
//
// TAG is the ASN.1 type in decimal: 2 integer, 4 octet string (4x: the
// value is hex), 6 OID, 64 IP address, 65 counter32, 66 gauge32,
// 67 time ticks, 70 counter64.

// Recording is a device's walks: header lines and the variables per
// context ("" is the default context).
type Recording struct {
	Header   [][2]string
	Contexts map[string][]Var
}

// Get returns a header value.
func (r *Recording) Get(key string) string {
	for _, h := range r.Header {
		if h[0] == key {
			return h[1]
		}
	}
	return ""
}

// Set sets a header value.
func (r *Recording) Set(key, value string) {
	for i := range r.Header {
		if r.Header[i][0] == key {
			r.Header[i][1] = value
			return
		}
	}
	r.Header = append(r.Header, [2]string{key, value})
}

// WriteSnmprec writes the recording, variables in OID order per context.
func (r *Recording) WriteSnmprec(w io.Writer) error {
	bw := bufio.NewWriter(w)
	for _, h := range r.Header {
		fmt.Fprintf(bw, "# %s: %s\n", h[0], strings.ReplaceAll(h[1], "\n", " "))
	}
	ctxs := make([]string, 0, len(r.Contexts))
	for c := range r.Contexts {
		ctxs = append(ctxs, c)
	}
	sort.Strings(ctxs)
	for _, c := range ctxs {
		if c != "" {
			fmt.Fprintf(bw, "# context: %s\n", c)
		}
		vars := append([]Var(nil), r.Contexts[c]...)
		sortVars(vars)
		for _, v := range vars {
			line, err := snmprecLine(v)
			if err != nil {
				return err
			}
			bw.WriteString(line)
			bw.WriteByte('\n')
		}
	}
	return bw.Flush()
}

func snmprecLine(v Var) (string, error) {
	tag := v.Tag
	if tag == 0 {
		switch {
		case v.ObjID != "":
			tag = 6
		case v.IsNum:
			tag = 66
		default:
			tag = 4
		}
	}
	switch tag {
	case 6:
		return v.OID + "|6|" + v.ObjID, nil
	case 64:
		if a, ok := netip.AddrFromSlice(v.Bytes); ok {
			return v.OID + "|64|" + a.String(), nil
		}
		return v.OID + "|64x|" + hex.EncodeToString(v.Bytes), nil
	case 2:
		return v.OID + "|2|" + strconv.FormatInt(int64(v.Num), 10), nil
	case 65, 66, 67, 70:
		return fmt.Sprintf("%s|%d|%d", v.OID, tag, v.Num), nil
	case 4, 68:
		if plainText(v.Bytes) {
			return fmt.Sprintf("%s|%d|%s", v.OID, tag, v.Bytes), nil
		}
		return fmt.Sprintf("%s|%dx|%s", v.OID, tag, hex.EncodeToString(v.Bytes)), nil
	}
	return "", fmt.Errorf("snmprec: %s: type %d is not recorded", v.OID, tag)
}

// plainText is a value that survives a line of its own: printable UTF-8,
// no line breaks, no leading or trailing space (written as hex otherwise).
func plainText(b []byte) bool {
	if len(b) == 0 || !utf8.Valid(b) || strings.TrimSpace(string(b)) != string(b) {
		return len(b) == 0
	}
	for _, r := range string(b) {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// ReadSnmprec reads a recording.
func ReadSnmprec(rd io.Reader) (*Recording, error) {
	rec := &Recording{Contexts: map[string][]Var{}}
	sc := bufio.NewScanner(rd)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	ctx, n := "", 0
	for sc.Scan() {
		n++
		line := sc.Text()
		if line == "" {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "#"); ok {
			k, v, ok := strings.Cut(strings.TrimSpace(rest), ":")
			if !ok {
				continue
			}
			k, v = strings.TrimSpace(k), strings.TrimSpace(v)
			if k == "context" {
				ctx = v
			} else {
				rec.Header = append(rec.Header, [2]string{k, v})
			}
			continue
		}
		v, err := parseSnmprecLine(line)
		if err != nil {
			return nil, fmt.Errorf("snmprec line %d: %w", n, err)
		}
		rec.Contexts[ctx] = append(rec.Contexts[ctx], v)
	}
	return rec, sc.Err()
}

func parseSnmprecLine(line string) (Var, error) {
	oid, rest, ok := strings.Cut(line, "|")
	if !ok {
		return Var{}, fmt.Errorf("no tag in %q", line)
	}
	tagS, val, ok := strings.Cut(rest, "|")
	if !ok {
		return Var{}, fmt.Errorf("no value in %q", line)
	}
	isHex := strings.HasSuffix(tagS, "x")
	tagN, err := strconv.Atoi(strings.TrimSuffix(tagS, "x"))
	if err != nil || tagN < 0 || tagN > 255 {
		return Var{}, fmt.Errorf("tag %q", tagS)
	}
	v := Var{OID: strings.TrimPrefix(oid, "."), Tag: byte(tagN)}
	var raw []byte
	if isHex {
		if raw, err = hex.DecodeString(val); err != nil {
			return Var{}, err
		}
	}
	switch tagN {
	case 6:
		v.ObjID = strings.TrimPrefix(val, ".")
	case 64:
		if isHex {
			v.Bytes = raw
		} else if a, err := netip.ParseAddr(val); err == nil {
			v.Bytes = a.AsSlice()
		} else {
			return Var{}, err
		}
	case 2:
		i, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return Var{}, err
		}
		v.Num, v.IsNum = uint64(i), true
	case 65, 66, 67, 70:
		u, err := strconv.ParseUint(val, 10, 64)
		if err != nil {
			return Var{}, err
		}
		v.Num, v.IsNum = u, true
	case 4, 68:
		if isHex {
			v.Bytes = raw
		} else {
			v.Bytes = []byte(val)
		}
	default:
		return Var{}, fmt.Errorf("type %d is not read", tagN)
	}
	return v, nil
}

// oidLess orders OIDs arc by arc, as an agent walks them.
func oidLess(a, b string) bool {
	for a != "" && b != "" {
		ah, ar, _ := strings.Cut(a, ".")
		bh, br, _ := strings.Cut(b, ".")
		if ah != bh {
			ai, e1 := strconv.ParseUint(ah, 10, 64)
			bi, e2 := strconv.ParseUint(bh, 10, 64)
			if e1 == nil && e2 == nil {
				return ai < bi
			}
			return ah < bh
		}
		a, b = ar, br
	}
	return a == "" && b != ""
}

func sortVars(vs []Var) {
	sort.SliceStable(vs, func(i, j int) bool { return oidLess(vs[i].OID, vs[j].OID) })
}

// Replay answers walks from a recording, as the device answered them.
type Replay struct {
	rec     *Recording
	context string
}

// NewReplay serves the recording's default context.
func NewReplay(rec *Recording) *Replay {
	for c := range rec.Contexts {
		sortVars(rec.Contexts[c])
	}
	return &Replay{rec: rec}
}

// InContext serves another context of the same recording.
func (r *Replay) InContext(name string) *Replay { return &Replay{rec: r.rec, context: name} }

// Walk returns the subtree under root.
func (r *Replay) Walk(_ context.Context, root string) ([]Var, error) {
	var out []Var
	for _, v := range r.rec.Contexts[r.context] {
		if strings.HasPrefix(v.OID, root+".") {
			out = append(out, v)
		}
	}
	return out, nil
}
