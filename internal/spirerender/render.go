// Package spirerender writes the configuration of Testudo's SPIRE server
// and agent (docs/decisions/0051-spiffe-spire-design.md §8.2) from what
// the model and the node say. It does no I/O: the stage writes the files.
package spirerender

import (
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/spiffe/go-spiffe/v2/spiffeid"
)

// The fixed places of the package testudo-spire and its units.
const (
	StateDir         = "/var/lib/testudo-spire"
	ServerConfig     = StateDir + "/server.conf"
	AgentConfig      = StateDir + "/agent.conf"
	ServerDataDir    = StateDir + "/server"
	AgentDataDir     = StateDir + "/agent"
	ServerSocket     = "/run/testudo-spire/server/private/api.sock"
	AgentSocket      = "/run/testudo-spire/agent/public/api.sock"
	AgentAdminSocket = "/run/testudo-spire/agent/private/admin.sock"
	AgentBundle      = AgentDataDir + "/bundle.pem"
	AgentKey         = AgentDataDir + "/node.key"
	AgentCert        = AgentDataDir + "/node.crt"
	// The disk UpstreamAuthority of the proof of concept: the identity
	// authority's certificate and key, and the bundle to publish. Root's,
	// 0640: Testudo writes them (the server's own directory is closed to
	// it) and the server reads them through root's group.
	UpstreamDir    = StateDir + "/upstream"
	UpstreamCert   = UpstreamDir + "/upstream.crt"
	UpstreamKey    = UpstreamDir + "/upstream.key"
	UpstreamBundle = UpstreamDir + "/upstream-bundle.pem"
)

// ExchangePrefix is the x509pop svid_prefix (ADR 0054).
const ExchangePrefix = "/spire-exchange"

// Server is what the server's configuration says.
type Server struct {
	TrustDomain spiffeid.TrustDomain
	// BindAddress is the member address agents reach the server on.
	BindAddress netip.Addr
	BindPort    uint16
	CATTL       time.Duration
	SVIDTTL     time.Duration
	JWTSVIDTTL  time.Duration
	AgentTTL    time.Duration
	// HealthPort and MetricsPort listen on loopback.
	HealthPort  uint16
	MetricsPort uint16
}

// Agent is what an agent's configuration says.
type Agent struct {
	TrustDomain   spiffeid.TrustDomain
	ServerAddress netip.Addr
	ServerPort    uint16
	// Delegates may fetch other processes' SVIDs over the admin socket:
	// the engine of this node.
	Delegates   []spiffeid.ID
	HealthPort  uint16
	MetricsPort uint16
}

// RenderServer writes server.conf.
func RenderServer(s Server) ([]byte, error) {
	if s.TrustDomain.IsZero() {
		return nil, errors.New("spirerender: the server needs a trust domain")
	}
	if !s.BindAddress.IsValid() || s.BindPort == 0 {
		return nil, errors.New("spirerender: the server needs an address and port")
	}
	if s.CATTL <= 0 || s.SVIDTTL <= 0 || s.JWTSVIDTTL <= 0 || s.AgentTTL <= 0 {
		return nil, errors.New("spirerender: every lifetime must be set")
	}
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("# Written by Testudo from the model; changes here are overwritten.\n")
	w("server {\n")
	w("  bind_address = %s\n", q(s.BindAddress.String()))
	w("  bind_port = %s\n", q(strconv.Itoa(int(s.BindPort))))
	w("  socket_path = %s\n", q(ServerSocket))
	w("  trust_domain = %s\n", q(s.TrustDomain.Name()))
	w("  data_dir = %s\n", q(ServerDataDir))
	w("  log_level = \"INFO\"\n")
	w("  log_format = \"json\"\n")
	w("  ca_key_type = \"ec-p256\"\n")
	w("  ca_ttl = %s\n", q(dur(s.CATTL)))
	w("  default_x509_svid_ttl = %s\n", q(dur(s.SVIDTTL)))
	w("  default_jwt_svid_ttl = %s\n", q(dur(s.JWTSVIDTTL)))
	w("  agent_ttl = %s\n", q(dur(s.AgentTTL)))
	w("}\n\n")
	w("plugins {\n")
	w("  DataStore \"sql\" {\n    plugin_data {\n      database_type = \"sqlite3\"\n      connection_string = %s\n    }\n  }\n", q(ServerDataDir+"/datastore.sqlite3"))
	w("  KeyManager \"disk\" {\n    plugin_data {\n      keys_path = %s\n    }\n  }\n", q(ServerDataDir+"/keys.json"))
	w("  NodeAttestor \"x509pop\" {\n    plugin_data {\n      mode = \"spiffe\"\n      svid_prefix = %s\n    }\n  }\n", q(ExchangePrefix))
	w("  UpstreamAuthority \"disk\" {\n    plugin_data {\n      cert_file_path = %s\n      key_file_path = %s\n      bundle_file_path = %s\n    }\n  }\n", q(UpstreamCert), q(UpstreamKey), q(UpstreamBundle))
	w("}\n")
	loopback(&b, s.HealthPort, s.MetricsPort)
	return []byte(b.String()), nil
}

// RenderAgent writes agent.conf.
func RenderAgent(a Agent) ([]byte, error) {
	if a.TrustDomain.IsZero() {
		return nil, errors.New("spirerender: the agent needs a trust domain")
	}
	if !a.ServerAddress.IsValid() || a.ServerPort == 0 {
		return nil, errors.New("spirerender: the agent needs the server's address and port")
	}
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("# Written by Testudo from the model; changes here are overwritten.\n")
	w("agent {\n")
	w("  data_dir = %s\n", q(AgentDataDir))
	w("  server_address = %s\n", q(a.ServerAddress.String()))
	w("  server_port = %s\n", q(strconv.Itoa(int(a.ServerPort))))
	w("  socket_path = %s\n", q(AgentSocket))
	w("  admin_socket_path = %s\n", q(AgentAdminSocket))
	if len(a.Delegates) > 0 {
		ids := make([]string, len(a.Delegates))
		for i, d := range a.Delegates {
			if d.TrustDomain() != a.TrustDomain {
				return nil, fmt.Errorf("spirerender: delegate %s is not in %s", d, a.TrustDomain)
			}
			ids[i] = q(d.String())
		}
		w("  authorized_delegates = [%s]\n", strings.Join(ids, ", "))
	}
	w("  trust_domain = %s\n", q(a.TrustDomain.Name()))
	w("  trust_bundle_path = %s\n", q(AgentBundle))
	// The bundle comes from the cluster's replicated state, never from
	// the network.
	w("  rebootstrap_mode = \"never\"\n")
	w("  log_level = \"INFO\"\n")
	w("  log_format = \"json\"\n")
	w("}\n\n")
	w("plugins {\n")
	w("  KeyManager \"disk\" {\n    plugin_data {\n      directory = %s\n    }\n  }\n", q(AgentDataDir))
	w("  NodeAttestor \"x509pop\" {\n    plugin_data {\n      private_key_path = %s\n      certificate_path = %s\n    }\n  }\n", q(AgentKey), q(AgentCert))
	w("  WorkloadAttestor \"unix\" {\n    plugin_data {\n      discover_workload_path = true\n    }\n  }\n")
	w("  WorkloadAttestor \"systemd\" {\n    plugin_data {}\n  }\n")
	w("}\n")
	loopback(&b, a.HealthPort, a.MetricsPort)
	return []byte(b.String()), nil
}

// loopback adds the health and Prometheus listeners, on 127.0.0.1 only.
func loopback(b *strings.Builder, health, metrics uint16) {
	if health != 0 {
		fmt.Fprintf(b, "\nhealth_checks {\n  listener_enabled = true\n  bind_address = \"127.0.0.1\"\n  bind_port = %s\n}\n", q(strconv.Itoa(int(health))))
	}
	if metrics != 0 {
		fmt.Fprintf(b, "\ntelemetry {\n  Prometheus {\n    host = \"127.0.0.1\"\n    port = %d\n  }\n}\n", metrics)
	}
}

// q quotes a string for HCL. Everything written is a trust domain, an ID,
// an address or a fixed path, so only the quote and the backslash need
// escaping; control characters are never valid there and are dropped.
func q(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// dur writes a duration as SPIRE reads it: whole hours, minutes or
// seconds ("168h", "90m", "45s").
func dur(d time.Duration) string {
	switch {
	case d%time.Hour == 0:
		return fmt.Sprintf("%dh", d/time.Hour)
	case d%time.Minute == 0:
		return fmt.Sprintf("%dm", d/time.Minute)
	default:
		return fmt.Sprintf("%ds", (d+time.Second-1)/time.Second)
	}
}
