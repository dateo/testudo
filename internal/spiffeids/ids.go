// Package spiffeids builds and checks the SPIFFE IDs of ADR 0054: one
// trust domain per cluster, and IDs that carry only fixed words and model
// UUIDs. Nothing here does I/O.
package spiffeids

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/spiffe/go-spiffe/v2/spiffeid"
)

// Component is a Testudo daemon that takes an SVID of its own.
type Component string

// The components with an ID (ADR 0054). The privileged helper, the
// collectors and daemons without a TLS peer have none.
const (
	Core   Component = "core"
	Proxy  Component = "proxy"
	IPsec  Component = "ipsec"
	RADIUS Component = "radius"
	Guacd  Component = "guacd"
)

// Components lists every component, in a fixed order.
var Components = []Component{Core, Proxy, IPsec, RADIUS, Guacd}

// ExchangeKind is what an x509pop attestation credential stands for.
type ExchangeKind string

// The kinds of attestation credential.
const (
	ExchangeNode ExchangeKind = "node"
	ExchangeHost ExchangeKind = "host"
)

// ExchangePrefix is the x509pop svid_prefix: credentials live under it,
// and SPIRE trims it when it names the agent.
const ExchangePrefix = "/spire-exchange"

// WorkloadPrefix is where operator-defined workloads live.
const WorkloadPrefix = "/workload"

// MaxWorkloadSegments bounds a workload path below WorkloadPrefix.
const MaxWorkloadSegments = 8

// The trees no workload may use.
var reserved = []string{"/testudo", "/spire", ExchangePrefix}

// ErrReserved: a workload path inside a tree Testudo or SPIRE owns.
var ErrReserved = errors.New("spiffeids: path is reserved")

// TrustDomain parses a trust domain name; it must be lowercase, as the
// SPIFFE ID standard requires.
func TrustDomain(name string) (spiffeid.TrustDomain, error) {
	return spiffeid.TrustDomainFromString(name)
}

// DefaultTrustDomain is the name a cluster gets when the operator gives
// none: <uuid>.testudo.invalid, from a UUID only that cluster has (the
// one of its SPIFFE settings), never a guess from a hostname (ADR 0051,
// O7).
func DefaultTrustDomain(clusterID string) (spiffeid.TrustDomain, error) {
	id, err := parseUUID("cluster", clusterID)
	if err != nil {
		return spiffeid.TrustDomain{}, err
	}
	return spiffeid.TrustDomainFromString(id + ".testudo.invalid")
}

// IsDefault reports whether td is a default name that federation
// partners cannot meaningfully use.
func IsDefault(td spiffeid.TrustDomain) bool {
	return strings.HasSuffix(td.Name(), ".testudo.invalid")
}

// Node is a cluster member: spiffe://<td>/testudo/node/<uuid>.
func Node(td spiffeid.TrustDomain, nodeID string) (spiffeid.ID, error) {
	id, err := parseUUID("node", nodeID)
	if err != nil {
		return spiffeid.ID{}, err
	}
	return spiffeid.FromSegments(td, "testudo", "node", id)
}

// NodeComponent is a component on a member:
// spiffe://<td>/testudo/node/<uuid>/<component>.
func NodeComponent(td spiffeid.TrustDomain, nodeID string, c Component) (spiffeid.ID, error) {
	if !c.valid() {
		return spiffeid.ID{}, fmt.Errorf("spiffeids: unknown component %q", c)
	}
	id, err := parseUUID("node", nodeID)
	if err != nil {
		return spiffeid.ID{}, err
	}
	return spiffeid.FromSegments(td, "testudo", "node", id, string(c))
}

// Exchange is an x509pop attestation credential:
// spiffe://<td>/spire-exchange/<kind>/<uuid>.
func Exchange(td spiffeid.TrustDomain, kind ExchangeKind, id string) (spiffeid.ID, error) {
	if kind != ExchangeNode && kind != ExchangeHost {
		return spiffeid.ID{}, fmt.Errorf("spiffeids: unknown exchange kind %q", kind)
	}
	u, err := parseUUID(string(kind), id)
	if err != nil {
		return spiffeid.ID{}, err
	}
	return spiffeid.FromSegments(td, strings.TrimPrefix(ExchangePrefix, "/"), string(kind), u)
}

// NodeAgent is the SPIRE agent on a member, as x509pop in spiffe mode
// names it: spiffe://<td>/spire/agent/x509pop/node/<uuid>.
func NodeAgent(td spiffeid.TrustDomain, nodeID string) (spiffeid.ID, error) {
	return agent(td, ExchangeNode, nodeID)
}

// HostAgent is the SPIRE agent on an enrolled host.
func HostAgent(td spiffeid.TrustDomain, hostID string) (spiffeid.ID, error) {
	return agent(td, ExchangeHost, hostID)
}

func agent(td spiffeid.TrustDomain, kind ExchangeKind, id string) (spiffeid.ID, error) {
	u, err := parseUUID(string(kind), id)
	if err != nil {
		return spiffeid.ID{}, err
	}
	return spiffeid.FromSegments(td, "spire", "agent", "x509pop", string(kind), u)
}

// Workload is an operator-defined workload. path is below /workload, with
// or without that prefix: "payments/api" and "/workload/payments/api" give
// spiffe://<td>/workload/payments/api.
func Workload(td spiffeid.TrustDomain, path string) (spiffeid.ID, error) {
	p := "/" + strings.Trim(path, "/")
	if p != WorkloadPrefix && !strings.HasPrefix(p, WorkloadPrefix+"/") {
		for _, r := range reserved {
			if p == r || strings.HasPrefix(p, r+"/") {
				return spiffeid.ID{}, fmt.Errorf("%w: %s", ErrReserved, p)
			}
		}
		p = WorkloadPrefix + p
	}
	rest := strings.TrimPrefix(p, WorkloadPrefix)
	if rest == "" {
		return spiffeid.ID{}, errors.New("spiffeids: a workload needs a path below /workload")
	}
	if n := strings.Count(rest, "/"); n > MaxWorkloadSegments {
		return spiffeid.ID{}, fmt.Errorf("spiffeids: %d segments below /workload, at most %d", n, MaxWorkloadSegments)
	}
	return spiffeid.FromPath(td, p)
}

// Reserved reports whether id lies in a tree only Testudo or SPIRE issue.
func Reserved(id spiffeid.ID) bool {
	p := id.Path()
	for _, r := range reserved {
		if p == r || strings.HasPrefix(p, r+"/") {
			return true
		}
	}
	return false
}

// ParseNodeComponent is the inverse of NodeComponent: the node and
// component an ID names, and false for any other ID.
func ParseNodeComponent(id spiffeid.ID) (nodeID string, c Component, ok bool) {
	seg := strings.Split(strings.TrimPrefix(id.Path(), "/"), "/")
	if len(seg) != 4 || seg[0] != "testudo" || seg[1] != "node" {
		return "", "", false
	}
	if _, err := parseUUID("node", seg[2]); err != nil {
		return "", "", false
	}
	c = Component(seg[3])
	if !c.valid() {
		return "", "", false
	}
	return seg[2], c, true
}

func (c Component) valid() bool {
	for _, k := range Components {
		if c == k {
			return true
		}
	}
	return false
}

// parseUUID accepts a model UUID in its canonical lowercase form only,
// so one object has one ID.
func parseUUID(what, s string) (string, error) {
	u, err := uuid.Parse(s)
	if err != nil || u.String() != s {
		return "", fmt.Errorf("spiffeids: %s id %q is not a lowercase UUID", what, s)
	}
	return s, nil
}
