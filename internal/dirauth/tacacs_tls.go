package dirauth

import (
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
)

// TACACS+ over TLS 1.3 (RFC 9887): TLS protects the packets, so their
// bodies travel as they are, with the header's unencrypted flag set, and no
// shared secret is used. The TACACS+ library always applies the old MD5
// obfuscation, with an empty key here; clearConn sits between it and the
// TLS connection and turns one form into the other, both ways. The
// obfuscation is an exclusive or with a pad made from the header, so
// applying it again takes it off.

const (
	tacHeaderLen       = 12
	tacFlagUnencrypted = 0x01
	tacMaxBody         = 1 << 16
)

// tacPad applies the obfuscation of RFC 8907 §4.5 with an empty key.
func tacPad(p []byte) {
	seed := make([]byte, 0, 6)
	seed = append(seed, p[4:8]...)  // session id
	seed = append(seed, p[0], p[2]) // version, sequence number
	body := p[tacHeaderLen:]
	var sum []byte
	for len(body) > 0 {
		h := md5.New()
		h.Write(seed)
		h.Write(sum)
		sum = h.Sum(nil)
		n := min(len(sum), len(body))
		for i := range n {
			body[i] ^= sum[i]
		}
		body = body[n:]
	}
}

// clearConn translates between the library's obfuscated packets and the
// clear ones of TACACS+ over TLS.
type clearConn struct {
	net.Conn
	wmu  sync.Mutex
	wbuf []byte
	rbuf bytes.Buffer
}

func newClearConn(c net.Conn) *clearConn { return &clearConn{Conn: c} }

// Write takes the library's packets, possibly in pieces, and sends each
// whole one in the clear with the flag set.
func (c *clearConn) Write(p []byte) (int, error) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	c.wbuf = append(c.wbuf, p...)
	for len(c.wbuf) >= tacHeaderLen {
		n := int(binary.BigEndian.Uint32(c.wbuf[8:12]))
		if n > tacMaxBody {
			return 0, errors.New("tacacs: packet too large")
		}
		if len(c.wbuf) < tacHeaderLen+n {
			break
		}
		pkt := append([]byte(nil), c.wbuf[:tacHeaderLen+n]...)
		c.wbuf = c.wbuf[tacHeaderLen+n:]
		tacPad(pkt)
		pkt[3] |= tacFlagUnencrypted
		if _, err := c.Conn.Write(pkt); err != nil {
			return 0, err
		}
	}
	return len(p), nil
}

// Read hands the library the server's clear packets obfuscated, as it
// expects them. A packet without the flag is refused: over TLS a server
// must not obfuscate.
func (c *clearConn) Read(p []byte) (int, error) {
	if c.rbuf.Len() == 0 {
		hdr := make([]byte, tacHeaderLen)
		if _, err := io.ReadFull(c.Conn, hdr); err != nil {
			return 0, err
		}
		n := int(binary.BigEndian.Uint32(hdr[8:12]))
		if n > tacMaxBody {
			return 0, errors.New("tacacs: packet too large")
		}
		if hdr[3]&tacFlagUnencrypted == 0 {
			return 0, errors.New("tacacs: the server obfuscates over TLS")
		}
		pkt := make([]byte, tacHeaderLen+n)
		copy(pkt, hdr)
		if _, err := io.ReadFull(c.Conn, pkt[tacHeaderLen:]); err != nil {
			return 0, err
		}
		pkt[3] &^= tacFlagUnencrypted
		tacPad(pkt)
		c.rbuf.Write(pkt)
	}
	return c.rbuf.Read(p)
}
