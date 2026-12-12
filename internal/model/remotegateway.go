package model

import (
	"maps"
	"net"
	"net/netip"
	"net/url"
	"slices"
	"time"
)

// Remote gateways (docs/decisions/0046-managed-guacd.md): what turns an ssh
// or rdp grant into a session in the browser. Managed is guacd on the node,
// which internal/guacstage runs and the console tunnels to; external is a
// Guacamole of its own, which internal/integrations/guacamole drives over
// its REST API.

const KindRemoteGateway Kind = "remote_gateway"

// Modes of a remote gateway.
const (
	GatewayManaged  = "managed"
	GatewayExternal = "external"
)

// DefaultGuacdListen is where a managed gateway's guacd listens when its
// listen field is empty: loopback, guacd's own port.
const DefaultGuacdListen = "127.0.0.1:4822"

// Defaults of a managed gateway's limits.
const (
	DefaultGatewayIdle        = 15 * time.Minute
	DefaultGatewaySessions    = 32
	DefaultGatewayUserSession = 4
)

func init() {
	register("remote-gateways", "Remote gateway", "access/remote-gateways", allLevels, func() Entity { return &RemoteGateway{} })
}

// RemoteGateway is how brokered ssh and rdp sessions of access grants are
// made on the nodes it applies to; the narrowest that applies to a node
// is the node's.
type RemoteGateway struct {
	_       KindDesc `kind:"name=remote_gateway,label=Remote gateway,group=access,perm=access.remote_gateway,ai=read+propose,risk=high" doc:"RemoteGateway is how brokered ssh and rdp sessions of access grants are made: managed runs guacd on every node it applies to and the console shows the session; external drives a Guacamole of its own over its REST API. The narrowest gateway that applies to a node is the node's."`
	Meta    `yaml:",inline"`
	Enabled bool   `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled gateway makes no sessions: grants open the network only."`
	Mode    string `json:"mode" yaml:"mode" validate:"required,oneof=managed external" ui:"label=Mode,widget=select,order=10,help=managed: guacd on this node and sessions in the console; external: a Guacamole of your own" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"managed runs guacd on every node the gateway applies to, listening on loopback only, and the console opens the sessions; external makes a connection per grant in a Guacamole of your own, which holds the targets' passwords."`

	// Managed.
	Listen        string `json:"listen,omitempty" yaml:"listen,omitempty" validate:"omitempty,hostport" ui:"label=guacd listens on,order=20,help=managed: a loopback address and port; empty is 127.0.0.1:4822. guacd is never reachable from a zone" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"host-port" doc:"For managed: where guacd listens, a loopback address and port; empty is 127.0.0.1:4822. guacd is never reachable from a zone: only the console talks to it."`
	Recording     bool   `json:"recording,omitempty" yaml:"recording,omitempty" validate:"-" ui:"label=Record sessions,order=30,help=managed: every session is recorded under its grant and can be played back on the grant's page" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For managed: guacd records every session (the screen as the user saw it) under the grant's ID in <storage>/recordings; the grant's page plays it back."`
	RetentionDays int    `json:"retention_days,omitempty" yaml:"retention_days,omitempty" validate:"omitempty,min=1,max=3650" ui:"label=Keep recordings (days),order=31,help=managed with recording: older recordings are deleted" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"days" doc:"For managed with recording: recordings older than this are deleted."`
	RetentionMB   int    `json:"retention_mb,omitempty" yaml:"retention_mb,omitempty" validate:"omitempty,min=16,max=1048576" ui:"label=Recordings at most (MB),order=32,help=managed with recording: the oldest recordings are deleted above this; empty has no cap but the days" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"MB" doc:"For managed with recording: when the recordings take more than this, the oldest are deleted; empty has no cap but the days."`
	Typescript    bool   `json:"typescript,omitempty" yaml:"typescript,omitempty" validate:"-" ui:"label=SSH typescripts,order=33,help=managed: the text of ssh sessions is kept next to their recording" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For managed: the text of ssh sessions (a typescript) is kept next to the recording, with the same retention."`
	IdleTimeout   string `json:"idle_timeout,omitempty" yaml:"idle_timeout,omitempty" validate:"omitempty,duration" ui:"label=Idle timeout,order=40,help=managed: a session nobody typed in for this long is closed; empty is 15m" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For managed: a session without input for this long is closed; empty is 15 minutes."`
	MaxSessions   int    `json:"max_sessions,omitempty" yaml:"max_sessions,omitempty" validate:"omitempty,min=1,max=1024" ui:"label=Most sessions,order=41,help=managed: sessions at once on a node; empty is 32" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" doc:"For managed: how many sessions a node runs at once; empty is 32."`
	MaxPerUser    int    `json:"max_sessions_per_user,omitempty" yaml:"max_sessions_per_user,omitempty" validate:"omitempty,min=1,max=64" ui:"label=Most sessions per user,order=42,help=managed: sessions one user has open at once; empty is 4" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" doc:"For managed: how many sessions one user has open at once over all their grants; empty is 4."`

	// External.
	URL           string                    `json:"url,omitempty" yaml:"url,omitempty" validate:"omitempty,url,max=512" ui:"label=Guacamole URL,order=50,help=external: such as https://guac.corp.example/guacamole" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url" doc:"For external: the Guacamole's address, such as https://guac.corp.example/guacamole; https unless it is on loopback."`
	APIUser       string                    `json:"api_user,omitempty" yaml:"api_user,omitempty" validate:"max=128" ui:"label=API user,order=60,help=external: the Guacamole account the per-grant connections are made with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"For external: the Guacamole account the per-grant connections are made with; it needs the right to make connections."`
	APICredential Ref[Credential]           `json:"api_credential,omitzero" yaml:"api_credential,omitempty" validate:"-" ui:"label=API password,widget=ref-picker,ref=credential,role=authenticates_with,order=70,help=external: a credential of type password" ref:"role=authenticates_with" sensitive:"none" perm:"field=security" audit:"diff" ai:"read" doc:"For external: the credential (type password) with the API user's password."`
	Trust         Ref[CertificateAuthority] `json:"trust,omitzero" yaml:"trust,omitempty" validate:"-" ui:"label=Trusted authority,widget=ref-picker,ref=certificate_authority,role=trusts,order=80,help=external: the authority of the Guacamole's certificate when it is a private one; empty takes the system's" ref:"role=trusts" sensitive:"none" perm:"field=security" audit:"diff" ai:"read" doc:"For external: the authority that issued the Guacamole's certificate, when it is a private one; empty takes the system's authorities."`
}

func (RemoteGateway) Kind() Kind { return KindRemoteGateway }

// Managed says the gateway runs guacd on its nodes.
func (g *RemoteGateway) Managed() bool { return g.Mode == GatewayManaged }

// GuacdAddr is where a managed gateway's guacd listens.
func (g *RemoteGateway) GuacdAddr() string {
	if g.Listen == "" {
		return DefaultGuacdListen
	}
	return g.Listen
}

// Idle is how long a managed session may go without input.
func (g *RemoteGateway) Idle() time.Duration {
	if d, err := time.ParseDuration(g.IdleTimeout); err == nil && d > 0 {
		return d
	}
	return DefaultGatewayIdle
}

// SessionLimits are a managed gateway's caps: per node and per user.
func (g *RemoteGateway) SessionLimits() (total, perUser int) {
	total, perUser = DefaultGatewaySessions, DefaultGatewayUserSession
	if g.MaxSessions > 0 {
		total = g.MaxSessions
	}
	if g.MaxPerUser > 0 {
		perUser = g.MaxPerUser
	}
	return total, perUser
}

// Rules keeps the two modes' fields apart, guacd on loopback and the
// external Guacamole on https.
func (g *RemoteGateway) Rules() []FieldError {
	var out []FieldError
	managedOnly := map[string]bool{
		"listen": g.Listen != "", "recording": g.Recording, "retention_days": g.RetentionDays != 0,
		"retention_mb": g.RetentionMB != 0, "typescript": g.Typescript, "idle_timeout": g.IdleTimeout != "",
		"max_sessions": g.MaxSessions != 0, "max_sessions_per_user": g.MaxPerUser != 0,
	}
	externalOnly := map[string]bool{
		"url": g.URL != "", "api_user": g.APIUser != "", "api_credential": g.APICredential.ID != "", "trust": g.Trust.ID != "",
	}
	other := func(set map[string]bool, mode string) {
		for _, f := range slices.Sorted(maps.Keys(set)) {
			if set[f] {
				out = append(out, FieldError{Field: f, Rule: "gateway_mode", Message: "only a gateway in " + mode + " mode has it"})
			}
		}
	}
	switch g.Mode {
	case GatewayManaged:
		other(externalOnly, GatewayExternal)
		if g.Listen != "" && !loopbackHostPort(g.Listen) {
			out = append(out, FieldError{Field: "listen", Rule: "loopback", Message: "guacd listens on a loopback address only, such as 127.0.0.1:4822"})
		}
		if g.Recording && g.RetentionDays == 0 {
			out = append(out, FieldError{Field: "retention_days", Rule: "required", Message: "recordings need a retention: how many days they are kept"})
		}
		if !g.Recording && (g.RetentionDays != 0 || g.RetentionMB != 0) {
			out = append(out, FieldError{Field: "recording", Rule: "gateway_recording", Message: "a retention needs recording on"})
		}
		if g.Typescript && !g.Recording {
			out = append(out, FieldError{Field: "typescript", Rule: "gateway_recording", Message: "typescripts are kept with the recordings: turn recording on"})
		}
	case GatewayExternal:
		other(managedOnly, GatewayManaged)
		switch {
		case g.URL == "":
			out = append(out, FieldError{Field: "url", Rule: "required", Message: "an external gateway needs the Guacamole's address"})
		case !secureURL(g.URL):
			out = append(out, FieldError{Field: "url", Rule: "https", Message: "the Guacamole is reached over https (plain http only on loopback)"})
		}
		// A disabled one may wait for its account.
		if g.Enabled && g.APIUser == "" {
			out = append(out, FieldError{Field: "api_user", Rule: "required", Message: "an external gateway needs the API user"})
		}
		if g.Enabled && g.APICredential.ID == "" {
			out = append(out, FieldError{Field: "api_credential", Rule: "required", Message: "an external gateway needs the credential with the API user's password"})
		}
	}
	return out
}

// loopbackHostPort says whether hp is a loopback address with a port.
func loopbackHostPort(hp string) bool {
	host, _, err := net.SplitHostPort(hp)
	if err != nil {
		return false
	}
	a, err := netip.ParseAddr(host)
	return err == nil && a.IsLoopback()
}

// secureURL is https, or http to loopback.
func secureURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch u.Scheme {
	case "https":
		return true
	case "http":
		h := u.Hostname()
		if h == "localhost" {
			return true
		}
		a, err := netip.ParseAddr(h)
		return err == nil && a.IsLoopback()
	}
	return false
}
