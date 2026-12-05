package nac

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"

	"layeh.com/radius"
	"layeh.com/radius/rfc2865"
	"layeh.com/radius/rfc2866"
	"layeh.com/radius/rfc2869"
)

// Changes of authorization (R7): Testudo tells a switch or access point to
// re-authenticate a session (it then asks again and gets the new role) or
// to end it. Sent from the active node's shared address, with a
// Message-Authenticator, to the client's CoA port (RFC 5176).

// CoAAction is what the client is asked to do.
type CoAAction string

const (
	CoAReauthenticate CoAAction = "reauthenticate"
	CoADisconnect     CoAAction = "disconnect"
)

// CoA is one change of authorization.
type CoA struct {
	// To is the client's address and CoA port (3799 when zero).
	To     netip.Addr
	Port   int
	Secret string
	Vendor string
	Action CoAAction
	// From is the source address (the pair's shared address); invalid:
	// the system chooses.
	From netip.Addr
	// The session: what the client finds it by.
	MAC, User, Port_, SessionID string
	// MAB with a VLAN change needs the port bounced (Cisco); the others
	// re-authenticate.
	VLANChange bool
}

// CoAResult says how the client answered.
type CoAResult struct {
	Ack    bool          `json:"ack"`
	Sent   string        `json:"sent"`            // CoA-Request (reauthenticate) or Disconnect-Request
	Error  string        `json:"error,omitempty"` // Error-Cause, "no answer" or the transport error
	Elapse time.Duration `json:"elapsed_ns"`
}

// cisco VSA (vendor 9, Cisco-AVPair 1).
func ciscoAVPair(p *radius.Packet, v string) error {
	inner := append([]byte{1, byte(2 + len(v))}, v...)
	attr, err := radius.NewVendorSpecific(9, inner)
	if err != nil {
		return err
	}
	p.Add(rfc2865.VendorSpecific_Type, attr)
	return nil
}

// Build makes the packet: Cisco re-authenticates (or bounces the port of a
// MAB session whose VLAN changes) with a CoA-Request; every other vendor
// gets a Disconnect-Request, after which the port authenticates again.
func (c CoA) Build() (*radius.Packet, string, error) {
	code, sent := radius.CodeDisconnectRequest, "Disconnect-Request"
	if c.Vendor == "cisco" && c.Action == CoAReauthenticate {
		code, sent = radius.CodeCoARequest, "CoA-Request"
	}
	p := radius.New(code, []byte(c.Secret))
	// hostapd's DAS refuses a request any of whose session attributes does
	// not match; the user name it knows is the outer EAP identity (often
	// "anonymous"), so it gets the station's address and the session
	// alone (docs/decisions/0037-wifi-access-point.md W12).
	if c.User != "" && c.Vendor != "hostapd" {
		rfc2865.UserName_SetString(p, c.User)
	}
	if c.MAC != "" {
		rfc2865.CallingStationID_SetString(p, c.MAC)
	}
	if c.Port_ != "" && c.Vendor != "hostapd" {
		rfc2869.NASPortID_SetString(p, c.Port_)
	}
	if c.SessionID != "" {
		rfc2866.AcctSessionID_SetString(p, c.SessionID)
	}
	if code == radius.CodeCoARequest {
		cmd := "subscriber:command=reauthenticate"
		if c.VLANChange && c.User == "" {
			cmd = "subscriber:command=bounce-host-port"
		}
		if err := ciscoAVPair(p, cmd); err != nil {
			return nil, "", err
		}
	}
	return p, sent, nil
}

// encode writes the packet with its Message-Authenticator (RFC 5176 3.5:
// HMAC-MD5 over the packet with a zero Request Authenticator) and its
// Request Authenticator (RFC 5176 2.3, as for accounting).
func encode(p *radius.Packet) ([]byte, error) {
	p.Set(rfc2869.MessageAuthenticator_Type, make([]byte, 16))
	raw, err := p.Encode()
	if err != nil {
		return nil, err
	}
	for i := 4; i < 20; i++ {
		raw[i] = 0
	}
	off := maOffset(raw)
	if off < 0 {
		return nil, errors.New("coa: no Message-Authenticator in the packet")
	}
	mac := hmac.New(md5.New, p.Secret)
	mac.Write(raw)
	copy(raw[off:off+16], mac.Sum(nil))
	h := md5.New()
	h.Write(raw)
	h.Write(p.Secret)
	copy(raw[4:20], h.Sum(nil))
	return raw, nil
}

// maOffset is where the Message-Authenticator's value is in raw.
func maOffset(raw []byte) int {
	for i := 20; i+2 <= len(raw); {
		t, l := raw[i], int(raw[i+1])
		if l < 2 || i+l > len(raw) {
			return -1
		}
		if t == byte(rfc2869.MessageAuthenticator_Type) && l == 18 {
			return i + 2
		}
		i += l
	}
	return -1
}

// Send sends the change and waits for the answer (two tries, one second
// each).
func (c CoA) Send(ctx context.Context) CoAResult {
	start := time.Now()
	p, sent, err := c.Build()
	if err != nil {
		return CoAResult{Sent: sent, Error: err.Error()}
	}
	raw, err := encode(p)
	if err != nil {
		return CoAResult{Sent: sent, Error: err.Error()}
	}
	port := c.Port
	if port == 0 {
		port = 3799
	}
	d := net.Dialer{}
	if c.From.IsValid() {
		d.LocalAddr = &net.UDPAddr{IP: c.From.AsSlice()}
	}
	conn, err := d.DialContext(ctx, "udp", netip.AddrPortFrom(c.To, uint16(port)).String())
	if err != nil {
		return CoAResult{Sent: sent, Error: err.Error()}
	}
	defer conn.Close()
	buf := make([]byte, 4096)
	for try := 0; try < 2; try++ {
		if _, err := conn.Write(raw); err != nil {
			return CoAResult{Sent: sent, Error: err.Error()}
		}
		conn.SetReadDeadline(time.Now().Add(time.Second))
		n, err := conn.Read(buf)
		if err != nil {
			continue
		}
		if !radius.IsAuthenticResponse(buf[:n], raw, p.Secret) {
			return CoAResult{Sent: sent, Error: "the answer is not signed with the shared secret", Elapse: time.Since(start)}
		}
		resp, err := radius.Parse(buf[:n], p.Secret)
		if err != nil {
			return CoAResult{Sent: sent, Error: err.Error(), Elapse: time.Since(start)}
		}
		switch resp.Code {
		case radius.CodeCoAACK, radius.CodeDisconnectACK:
			return CoAResult{Ack: true, Sent: sent, Elapse: time.Since(start)}
		default:
			cause := ""
			if v, ok := resp.Lookup(101); ok && len(v) == 4 { // Error-Cause
				cause = fmt.Sprintf(" (Error-Cause %d)", int(v[0])<<24|int(v[1])<<16|int(v[2])<<8|int(v[3]))
			}
			return CoAResult{Sent: sent, Error: resp.Code.String() + cause, Elapse: time.Since(start)}
		}
	}
	return CoAResult{Sent: sent, Error: "no answer", Elapse: time.Since(start)}
}
