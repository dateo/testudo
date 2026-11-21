package netops

import (
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"strings"
)

// IPsec connections run in strongSwan's charon. The privileged side loads
// them over charon's control socket (vici): it loads the connections and
// pre-shared keys a spec names, and unloads the ones Testudo loaded before
// (named with the prefix "t-") that the spec no longer has. Connections
// that others loaded are never touched.

const (
	// OpSyncIPsec makes charon's connections match an IPsecSpec (Op.IPsec).
	OpSyncIPsec OpKind = "ipsec_sync"
	// OpQueryIPsec reports the state of the security associations.
	OpQueryIPsec OpKind = "ipsec_status"
)

// IPsecPrefix marks the connections and keys Testudo loads.
const IPsecPrefix = "t-"

// IPsecConn is one IKEv2 connection with one child (the tunnel).
type IPsecConn struct {
	Name         string   `json:"name"`
	LocalAddrs   []string `json:"local_addrs,omitempty"`
	RemoteAddrs  []string `json:"remote_addrs,omitempty"`
	LocalID      string   `json:"local_id,omitempty"`
	RemoteID     string   `json:"remote_id,omitempty"`
	Proposals    []string `json:"proposals"`
	ESPProposals []string `json:"esp_proposals"`
	LocalTS      []string `json:"local_ts"`
	RemoteTS     []string `json:"remote_ts"`
	// IfID ties the child's policies and SAs to an XFRM interface: the
	// tunnel is route-based, its traffic goes through that device.
	IfID        uint32 `json:"if_id,omitempty"`
	StartAction string `json:"start_action,omitempty"` // start, trap, none
	DPDDelay    string `json:"dpd_delay,omitempty"`
	// PSK is the pre-shared key. It never reaches the audit log.
	PSK string `json:"psk,omitempty"`
}

// IPsecSpec is every connection Testudo wants charon to have.
type IPsecSpec struct {
	// Socket is charon's vici socket.
	Socket string      `json:"socket"`
	Conns  []IPsecConn `json:"conns"`
}

// IPsecSA is the state of one connection.
type IPsecSA struct {
	Name        string `json:"name"`
	State       string `json:"state"` // ESTABLISHED, CONNECTING, ...; "" when down
	Remote      string `json:"remote,omitempty"`
	ChildUp     bool   `json:"child_up"`
	BytesIn     uint64 `json:"bytes_in"`
	BytesOut    uint64 `json:"bytes_out"`
	Established string `json:"established,omitempty"` // seconds
}

var (
	ipsecNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,62}$`)
	// A proposal is a dash-separated list of algorithm names.
	proposalRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	// An identity charon parses: an address, a name, an e-mail, a DN.
	idRe = regexp.MustCompile(`^[A-Za-z0-9@.:,=/ *_+-]{1,255}$`)
)

// Validate checks a spec before it reaches charon.
func (s IPsecSpec) Validate() error {
	if !strings.HasPrefix(s.Socket, "/") || strings.ContainsAny(s.Socket, "\n\x00") {
		return errors.New("ipsec: the vici socket must be an absolute path")
	}
	seen := map[string]bool{}
	for _, c := range s.Conns {
		if !ipsecNameRe.MatchString(c.Name) || seen[c.Name] {
			return fmt.Errorf("ipsec: bad or repeated connection name %q", c.Name)
		}
		seen[c.Name] = true
		for _, list := range [][]string{c.Proposals, c.ESPProposals} {
			if len(list) == 0 {
				return fmt.Errorf("ipsec %s: proposals are required", c.Name)
			}
			for _, p := range list {
				if !proposalRe.MatchString(p) {
					return fmt.Errorf("ipsec %s: bad proposal %q", c.Name, p)
				}
			}
		}
		for _, ts := range append(append([]string(nil), c.LocalTS...), c.RemoteTS...) {
			if _, err := netip.ParsePrefix(ts); err != nil {
				return fmt.Errorf("ipsec %s: traffic selector %q: %w", c.Name, ts, err)
			}
		}
		for _, id := range []string{c.LocalID, c.RemoteID} {
			if id != "" && !idRe.MatchString(id) {
				return fmt.Errorf("ipsec %s: bad identity %q", c.Name, id)
			}
		}
		for _, a := range append(append([]string(nil), c.LocalAddrs...), c.RemoteAddrs...) {
			if a != "%any" && !idRe.MatchString(a) {
				return fmt.Errorf("ipsec %s: bad address %q", c.Name, a)
			}
		}
		switch c.StartAction {
		case "", "start", "trap", "none":
		default:
			return fmt.Errorf("ipsec %s: start action %q", c.Name, c.StartAction)
		}
		if len(c.PSK) < 20 {
			return fmt.Errorf("ipsec %s: the pre-shared key is shorter than 20 characters", c.Name)
		}
	}
	return nil
}

// SyncIPsec makes charon's connections match spec.
func (w *Writer) SyncIPsec(spec IPsecSpec) error {
	if !w.AllowWrites {
		return fmt.Errorf("ipsec: %w", ErrWritesDisabled)
	}
	if err := spec.Validate(); err != nil {
		return err
	}
	return w.mutate(Op{Kind: OpSyncIPsec, IPsec: &spec})
}

// IPsecStatus reports the state of the connections Testudo loaded.
func (w *Writer) IPsecStatus(socket string) ([]IPsecSA, error) {
	var out []IPsecSA
	err := w.queryInto(Op{Kind: OpQueryIPsec, IPsec: &IPsecSpec{Socket: socket}}, &out)
	return out, err
}

// RedactedIPsec is what the audit log records of an IPsec sync: the
// connections, never their keys.
func RedactedIPsec(s IPsecSpec) []string {
	names := make([]string, 0, len(s.Conns))
	for _, c := range s.Conns {
		names = append(names, c.Name)
	}
	return names
}
