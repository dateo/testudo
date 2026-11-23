package engine

import (
	"slices"
	"testing"

	"github.com/noahzmr/testudo/internal/config"
)

// A default-deny policy keeps SSH, the console and, on a cluster member,
// the consensus transport and the member API open: otherwise switching
// it on cuts the members apart.
func TestProtectedPortsKeepTheClusterTogether(t *testing.T) {
	cfg := config.Config{WebListen: "0.0.0.0:8443"}
	if got := firewallProtectedPorts(cfg); !slices.Equal(got, []int{22, 8443}) {
		t.Fatalf("standalone: %v", got)
	}
	cfg.ClusterRaft, cfg.ClusterAPI = "10.66.84.1:7400", "10.66.84.1:7401"
	if got := firewallProtectedPorts(cfg); !slices.Equal(got, []int{22, 8443, 7400, 7401}) {
		t.Fatalf("member: %v", got)
	}
	// The same port twice, or the console on 22, is listed once.
	cfg.WebListen, cfg.ClusterAPI = "0.0.0.0:22", "10.66.84.1:7400"
	if got := firewallProtectedPorts(cfg); !slices.Equal(got, []int{22, 7400}) {
		t.Fatalf("duplicates: %v", got)
	}
}
