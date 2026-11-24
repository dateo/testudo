package infra

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/gosnmp/gosnmp"
)

// Profile is an SNMP profile with its secrets, as the engine hands it over.
type Profile struct {
	Name          string
	Version       string // v3, v2c
	Username      string
	SecurityLevel string // authPriv (default), authNoPriv
	AuthProtocol  string // SHA (default), SHA-224, SHA-256, SHA-384, SHA-512
	AuthPassword  string
	// PrivProtocol: AES (default), AES-192 and AES-256 with the standard
	// key extension (Blumenthal; net-snmp, most vendors), AES-192-C and
	// AES-256-C with the one Cisco uses (Reeder).
	PrivProtocol string
	PrivPassword string
	Context      string
	Community    string
	Port         int
	Timeout      time.Duration
	Retries      int
	// RequestsPerSecond caps the requests to the device (20 when zero;
	// network devices ADR N3: gentle on a switch's management CPU).
	RequestsPerSecond int
}

var authProtocols = map[string]gosnmp.SnmpV3AuthProtocol{"": gosnmp.SHA, "SHA": gosnmp.SHA,
	"SHA-224": gosnmp.SHA224, "SHA-256": gosnmp.SHA256, "SHA-384": gosnmp.SHA384, "SHA-512": gosnmp.SHA512}

var privProtocols = map[string]gosnmp.SnmpV3PrivProtocol{"": gosnmp.AES, "AES": gosnmp.AES,
	"AES-192": gosnmp.AES192, "AES-256": gosnmp.AES256, "AES-192-C": gosnmp.AES192C, "AES-256-C": gosnmp.AES256C}

// client is a gosnmp session for one device under one profile.
type client struct{ g *gosnmp.GoSNMP }

// Dial opens a session (UDP: nothing is sent until the first request).
func Dial(address string, p Profile) (Walker, error) {
	ip, err := netip.ParseAddr(address)
	if err != nil {
		return nil, err
	}
	g := &gosnmp.GoSNMP{Target: ip.String(), Port: uint16(161), Timeout: 2 * time.Second, Retries: 1,
		MaxRepetitions: 25, MaxOids: gosnmp.MaxOids, ExponentialTimeout: false}
	if p.Port > 0 {
		g.Port = uint16(p.Port)
	}
	if p.Timeout > 0 {
		g.Timeout = p.Timeout
	}
	if p.Retries > 0 {
		g.Retries = p.Retries
	}
	rate := p.RequestsPerSecond
	if rate <= 0 {
		rate = 20
	}
	gap := time.Second / time.Duration(rate)
	var last time.Time
	g.PreSend = func(*gosnmp.GoSNMP) {
		if wait := gap - time.Since(last); !last.IsZero() && wait > 0 {
			time.Sleep(wait)
		}
		last = time.Now()
	}
	switch p.Version {
	case "v2c":
		g.Version, g.Community = gosnmp.Version2c, p.Community
	case "v3", "":
		auth, ok := authProtocols[p.AuthProtocol]
		if !ok {
			return nil, fmt.Errorf("authentication %q is not offered", p.AuthProtocol)
		}
		priv, ok := privProtocols[p.PrivProtocol]
		if !ok {
			return nil, fmt.Errorf("privacy %q is not offered", p.PrivProtocol)
		}
		usm := &gosnmp.UsmSecurityParameters{UserName: p.Username, AuthenticationProtocol: auth,
			AuthenticationPassphrase: p.AuthPassword, PrivacyProtocol: priv, PrivacyPassphrase: p.PrivPassword}
		g.Version, g.SecurityModel, g.MsgFlags = gosnmp.Version3, gosnmp.UserSecurityModel, gosnmp.AuthPriv
		g.ContextName = p.Context
		if p.SecurityLevel == "authNoPriv" {
			g.MsgFlags = gosnmp.AuthNoPriv
			usm.PrivacyProtocol, usm.PrivacyPassphrase = gosnmp.NoPriv, ""
		}
		g.SecurityParameters = usm
	default:
		return nil, fmt.Errorf("SNMP version %q", p.Version)
	}
	if err := g.Connect(); err != nil {
		return nil, err
	}
	return &client{g: g}, nil
}

// Close ends the session.
func (c *client) Close() error { return c.g.Conn.Close() }

// Walk reads a subtree with GETBULK (v2c, v3). A device's "no such object"
// for the root is an empty walk.
func (c *client) Walk(ctx context.Context, root string) ([]Var, error) {
	c.g.Context = ctx
	var out []Var
	err := c.g.BulkWalk(root, func(pdu gosnmp.SnmpPDU) error {
		if v, ok := toVar(pdu); ok {
			out = append(out, v)
		}
		return nil
	})
	if err != nil && len(out) == 0 {
		return nil, err
	}
	return out, nil
}

func toVar(pdu gosnmp.SnmpPDU) (Var, bool) {
	v := Var{OID: strings.TrimPrefix(pdu.Name, "."), Tag: byte(pdu.Type)}
	switch pdu.Type {
	case gosnmp.NoSuchObject, gosnmp.NoSuchInstance, gosnmp.EndOfMibView, gosnmp.Null:
		return v, false
	case gosnmp.OctetString, gosnmp.Opaque:
		b, _ := pdu.Value.([]byte)
		v.Bytes = b
	case gosnmp.IPAddress:
		if s, ok := pdu.Value.(string); ok {
			if a, err := netip.ParseAddr(s); err == nil {
				v.Bytes = a.AsSlice()
			}
		}
	case gosnmp.ObjectIdentifier:
		s, _ := pdu.Value.(string)
		v.ObjID = strings.TrimPrefix(s, ".")
	default:
		n := gosnmp.ToBigInt(pdu.Value)
		if n == nil {
			return v, false
		}
		v.Num, v.IsNum = n.Uint64(), true
	}
	return v, true
}

// ErrNoAnswer is a device that answered none of the profiles.
var ErrNoAnswer = errors.New("no SNMP answer with any profile")

// Probe finds the first profile a device answers: one GET of sysObjectID
// each.
func Probe(ctx context.Context, address string, profiles []Profile) (Profile, error) {
	for _, p := range profiles {
		if ctx.Err() != nil {
			return Profile{}, ctx.Err()
		}
		w, err := Dial(address, p)
		if err != nil {
			continue
		}
		c := w.(*client)
		c.g.Context = ctx
		res, err := c.g.Get([]string{"1.3.6.1.2.1.1.2.0"})
		c.Close()
		if err == nil && res != nil && len(res.Variables) == 1 && res.Variables[0].Type == gosnmp.ObjectIdentifier {
			return p, nil
		}
	}
	return Profile{}, ErrNoAnswer
}
