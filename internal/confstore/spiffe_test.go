package confstore

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

func spiffeProblems(t *testing.T, objs ...*model.SPIFFESettings) []string {
	t.Helper()
	s := newState()
	s.objects[model.KindSPIFFESettings] = map[string]model.Entity{}
	for i, o := range objs {
		o.Scope = "global"
		o.ID = fmt.Sprintf("00000000-0000-4000-8000-%012d", i+1)
		s.objects[model.KindSPIFFESettings][o.ID] = o
	}
	var out []string
	for _, p := range runChecks(s) {
		if p.Kind == model.KindSPIFFESettings {
			out = append(out, p.Field+": "+p.Message)
		}
	}
	return out
}

func TestSPIFFESettingsChecks(t *testing.T) {
	ok := &model.SPIFFESettings{Meta: model.Meta{Name: "spiffe"}, TrustDomain: "fw.example.com"}
	if p := spiffeProblems(t, ok); len(p) != 0 {
		t.Fatalf("defaults refused: %v", p)
	}
	cases := []struct {
		name  string
		obj   *model.SPIFFESettings
		field string
	}{
		{"uppercase trust domain", &model.SPIFFESettings{Meta: model.Meta{Name: "a"}, TrustDomain: "FW.example.com"}, "trust_domain"},
		{"workload ttl over a sixth", &model.SPIFFESettings{Meta: model.Meta{Name: "a"}, CATTL: "24h", SVIDTTL: "5h"}, "x509_svid_ttl"},
		{"agent ttl with a short CA", &model.SPIFFESettings{Meta: model.Meta{Name: "a"}, CATTL: "24h"}, "agent_ttl"},
		{"component ttl over 7 days", &model.SPIFFESettings{Meta: model.Meta{Name: "a"}, CATTL: "1000h", ComponentSVIDTTL: "169h"}, "component_svid_ttl"},
		{"under a minute", &model.SPIFFESettings{Meta: model.Meta{Name: "a"}, SVIDTTL: "30s"}, "x509_svid_ttl"},
		{"poc_allow not an ID", &model.SPIFFESettings{Meta: model.Meta{Name: "a"}, PoCAllow: "core"}, "poc_allow"},
		{"poc_allow of another trust domain", &model.SPIFFESettings{Meta: model.Meta{Name: "a"}, TrustDomain: "fw.example.com", PoCAllow: "spiffe://other.example/x"}, "poc_allow"},
		{"poc_allow beside the default trust domain", &model.SPIFFESettings{Meta: model.Meta{Name: "a"}, PoCAllow: "spiffe://fw.example.com/x"}, "poc_allow"},
	}
	for _, c := range cases {
		p := spiffeProblems(t, c.obj)
		found := false
		for _, x := range p {
			found = found || strings.HasPrefix(x, c.field+":")
		}
		if !found {
			t.Errorf("%s: no problem on %s (%v)", c.name, c.field, p)
		}
	}
	allowed := &model.SPIFFESettings{Meta: model.Meta{Name: "spiffe"}, TrustDomain: "fw.example.com", PoCAllow: "spiffe://fw.example.com/workload/a"}
	if p := spiffeProblems(t, allowed); len(p) != 0 {
		t.Errorf("an ID of the trust domain refused: %v", p)
	}
	byDefault := &model.SPIFFESettings{Meta: model.Meta{Name: "spiffe"}, PoCAllow: "spiffe://00000000-0000-4000-8000-000000000001.testudo.invalid/workload/a"}
	if p := spiffeProblems(t, byDefault); len(p) != 0 {
		t.Errorf("an ID of the default trust domain refused: %v", p)
	}
	two := spiffeProblems(t, ok, &model.SPIFFESettings{Meta: model.Meta{Name: "zz"}})
	if len(two) != 1 || !strings.Contains(two[0], "there is one SPIFFE settings object") {
		t.Errorf("two objects: %v", two)
	}
}
