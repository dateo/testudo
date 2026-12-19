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
	two := spiffeProblems(t, ok, &model.SPIFFESettings{Meta: model.Meta{Name: "zz"}})
	if len(two) != 1 || !strings.Contains(two[0], "there is one SPIFFE settings object") {
		t.Errorf("two objects: %v", two)
	}
}
