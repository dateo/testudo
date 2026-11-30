package fwrender

import (
	"context"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

func managementLines(t *testing.T, zones []string, withIfs bool) []string {
	t.Helper()
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	id := func(n int) string { return "00000000-0000-4000-8000-00000000000" + string(rune('0'+n)) }
	objs := []model.Entity{
		&model.Zone{Meta: model.Meta{ID: id(1), Name: "lan"}, DefaultAction: "drop"},
		&model.Zone{Meta: model.Meta{ID: id(2), Name: "mgmt"}, DefaultAction: "drop"},
	}
	if withIfs {
		objs = append(objs,
			&model.Interface{Meta: model.Meta{ID: id(3), Name: "lan"}, Device: "port2", Zone: model.Ref[model.Zone]{ID: id(1)}, Enabled: true},
			&model.Interface{Meta: model.Meta{ID: id(4), Name: "mgmt"}, Device: "port6", Zone: model.Ref[model.Zone]{ID: id(2)}, Enabled: true})
	}
	pol := &model.FirewallPolicy{Meta: model.Meta{ID: id(5), Name: "default"}, DefaultDeny: true, AllowTCPPorts: []string{"443"}}
	for _, z := range zones {
		pol.ManagementZones = append(pol.ManagementZones, model.Ref[model.Zone]{ID: map[string]string{"lan": id(1), "mgmt": id(2)}[z]})
	}
	for _, e := range append(objs, pol) {
		if _, err := st.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
	}
	out, err := Render(st.Current(), Options{ProtectedTCPPorts: []int{22, 8443, 7000, 7001}, ClusterTCPPorts: []int{7000, 7001}})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); strings.Contains(l, "defaults:management") || strings.Contains(l, "defaults:open-tcp") {
			lines = append(lines, l)
		}
	}
	return lines
}

// Management zones keep SSH and the console to their sets; the cluster's
// ports and the always-open ports stay open from every zone. Without
// management zones, or with none that has an interface here, everything
// is open from every zone as before: never a lock-out.
func TestManagementZones(t *testing.T) {
	got := strings.Join(managementLines(t, []string{"lan", "mgmt"}, true), "\n")
	for _, want := range []string{
		`iifname @z_lan_000000 tcp dport { 22, 8443 } counter accept comment "defaults:management"`,
		`iifname @z_mgmt_000000 tcp dport { 22, 8443 } counter accept comment "defaults:management"`,
		`tcp dport { 443, 7000, 7001 } counter accept comment "defaults:open-tcp"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	all := `tcp dport { 22, 443, 7000, 7001, 8443 } counter accept comment "defaults:management"`
	for name, lines := range map[string][]string{
		"no management zones":          managementLines(t, nil, true),
		"management zones, no devices": managementLines(t, []string{"lan"}, false),
	} {
		if len(lines) != 1 || lines[0] != all {
			t.Errorf("%s: %q", name, lines)
		}
	}
}
