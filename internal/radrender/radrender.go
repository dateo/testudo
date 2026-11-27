// Package radrender turns what Testudo decided about network access into
// FreeRADIUS's configuration (docs/decisions/0026-nac.md R2). The input is
// independent of the FreeRADIUS version; each version has its own renderer
// (v3 for FreeRADIUS 3.2), and nothing outside it knows unlang or file
// names. Rendering is pure: the same input gives the same files.
package radrender

import (
	"fmt"
	"io/fs"
	"net/netip"
	"sort"
)

// Renderer renders one FreeRADIUS major version.
type Renderer interface {
	// Version is the FreeRADIUS release series it renders for ("3.2").
	Version() string
	Render(in Input) (Files, error)
}

// File is one rendered file. Secret files hold keys or shared secrets:
// they are written 0640 root:testudo-radius and redacted where a person
// sees the artifact.
type File struct {
	Data   []byte
	Mode   fs.FileMode
	Secret bool
}

// Files are rendered files by path relative to the configuration
// directory.
type Files map[string]File

// Paths lists the files in order.
func (f Files) Paths() []string {
	out := make([]string, 0, len(f))
	for p := range f {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// Fail modes (R4).
const (
	FailDefaults = "defaults"
	FailReject   = "reject"
	FailNoAnswer = "no_answer"
)

// Input is everything one node's FreeRADIUS needs.
type Input struct {
	// Prefix is where the build is installed (/usr/lib/testudo/freeradius).
	Prefix string
	// ConfDir is the directory the files are rendered for (the active
	// one: paths inside the files point there).
	ConfDir string
	// StateDir and LogDir are writable by the daemon.
	StateDir string
	LogDir   string
	// Decision is the UNIX socket of Testudo's decision API.
	Decision string
	// Listen are the addresses requests are taken on: "*" or addresses.
	// The firewall decides which destination may reach them (R6).
	Listen []string
	// AuthPort, AcctPort default to 1812 and 1813; ExtraAcctPorts are
	// further accounting listeners (R9).
	AuthPort       int
	AcctPort       int
	ExtraAcctPorts []int
	// RadSecPort is 2083 when any client uses RADIUS over TLS.
	RadSecPort int
	Clients    []Client
	Methods    Methods
	TLS        TLS
	FailMode   string
	// Fallback is what FreeRADIUS answers alone when Testudo gives no
	// decision and the fail mode is defaults.
	Fallback Fallback
	// Threads bounds the worker pool; zero takes the default.
	Threads int
}

// Client is one RADIUS client.
type Client struct {
	// Name is unique and stable (the model object's name).
	Name     string
	Prefixes []netip.Prefix
	Secret   string
	// Vendor selects the attribute flavour (exos, voss, routeros, cisco,
	// aruba-cx, unifi, hostapd, generic).
	Vendor         string
	AccountingOnly bool
	RadSec         bool
}

// Methods are the EAP methods and MAB.
type Methods struct {
	EAPTLS bool
	PEAP   bool
	TTLS   bool
	MAB    bool
}

// Any says whether any method is on.
func (m Methods) Any() bool { return m.EAPTLS || m.PEAP || m.TTLS || m.MAB }

// EAP says whether an EAP method is on.
func (m Methods) EAP() bool { return m.EAPTLS || m.PEAP || m.TTLS }

// TLS is the server's certificate and what client certificates are
// checked against.
type TLS struct {
	ServerChainPEM string
	ServerKeyPEM   string
	// Authorities trusted for client certificates, by name.
	Authorities []Authority
	MinVersion  string // "1.2" or "1.3"
	// OCSP asks the responders in the client certificates (AIA).
	OCSP bool
}

// Authority is a trusted authority with its current CRL.
type Authority struct {
	Name     string
	ChainPEM string
	CRLPEM   string
	// CRL says a CRL is expected for it (it has a CRL source), whether or
	// not one is at hand now: FreeRADIUS then checks CRLs.
	CRL bool
}

// Fallback is the table FreeRADIUS answers from on its own (R4).
type Fallback struct {
	// Quarantined MACs (lower case, colon separated) get Quarantine.
	Quarantined []string
	Quarantine  *Reply
	// Registration is what MAB gets in an Enforce scope.
	Registration *Reply
	// Scopes in precedence order (most specific first).
	Scopes []FallbackScope
	// ZonePorts name the zone scope of a switch port ("client|NAS-Port-Id"
	// → scope name), from the switches' last polls: a run-time file,
	// reloaded without a commit.
	ZonePorts map[string]string
}

// FallbackScope is a scope decidable from the request alone.
type FallbackScope struct {
	Name string
	// Clients the scope covers (by Client.Name); empty: every client.
	Clients []string
	// Ports are NAS-Port-Id values; empty: every port.
	Ports []string
	// SSID matches the end of Called-Station-Id; empty: any.
	SSID string
	// Zone: the scope covers the ports ZonePorts names for it.
	Zone bool
	Mode string // off, monitor, enforce
	// Default is the role a valid certificate (and Monitor) gets; nil keeps
	// the port's own VLAN.
	Default *Reply
}

// Reply is a role rendered for FreeRADIUS: attributes per client, since
// the VLAN and the vendor's flavour differ by switch.
type Reply struct {
	Role string
	// PerClient are the reply attributes for each client name.
	PerClient map[string][]Attr
}

// Attr is one reply attribute.
type Attr struct {
	Name  string
	Value string
}

// Validate checks what a renderer relies on.
func (in Input) Validate() error {
	if in.Prefix == "" || in.ConfDir == "" || in.StateDir == "" || in.LogDir == "" {
		return fmt.Errorf("radrender: prefix and directories must be set")
	}
	if in.Decision == "" {
		return fmt.Errorf("radrender: no decision socket")
	}
	switch in.FailMode {
	case FailDefaults, FailReject, FailNoAnswer:
	default:
		return fmt.Errorf("radrender: fail mode %q", in.FailMode)
	}
	seen := map[string]bool{}
	for _, c := range in.Clients {
		if c.Name == "" || seen[c.Name] {
			return fmt.Errorf("radrender: client name %q empty or repeated", c.Name)
		}
		seen[c.Name] = true
		if len(c.Prefixes) == 0 {
			return fmt.Errorf("radrender: client %s has no address", c.Name)
		}
		if len(c.Secret) < 8 {
			return fmt.Errorf("radrender: client %s: the shared secret is shorter than 8 characters", c.Name)
		}
	}
	if in.Methods.EAP() && (in.TLS.ServerChainPEM == "" || in.TLS.ServerKeyPEM == "") {
		return fmt.Errorf("radrender: EAP needs the server certificate and key")
	}
	if in.Methods.EAPTLS && len(in.TLS.Authorities) == 0 {
		return fmt.Errorf("radrender: EAP-TLS needs at least one trusted authority")
	}
	return nil
}
