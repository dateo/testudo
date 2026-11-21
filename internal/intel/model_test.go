package intel_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/model"
)

// The model offers exactly the importers and categories there are.
func TestModelMatches(t *testing.T) {
	oneof := func(field string, of ...any) []string {
		var v any = model.IntelSource{}
		if len(of) > 0 {
			v = of[0]
		}
		f, _ := reflect.TypeOf(v).FieldByName(field)
		for _, rule := range strings.Split(f.Tag.Get("validate"), ",") {
			if v, ok := strings.CutPrefix(rule, "oneof="); ok {
				out := strings.Fields(v)
				slices.Sort(out)
				return out
			}
		}
		return nil
	}
	if got, want := oneof("Importer"), intel.ImporterNames(); !slices.Equal(got, want) {
		t.Errorf("the model's formats %v, the importers %v", got, want)
	}
	var cats []string
	for _, c := range intel.Categories {
		cats = append(cats, string(c))
	}
	slices.Sort(cats)
	if got := oneof("Category"); !slices.Equal(got, cats) {
		t.Errorf("the model's categories %v, the vocabulary %v", got, cats)
	}
	if got := oneof("BlockCategories", model.DNSResolver{}); !slices.Equal(got, cats) {
		t.Errorf("the resolver's categories %v, the vocabulary %v", got, cats)
	}
	if got := oneof("ThreatCategories", model.IPSPolicy{}); !slices.Equal(got, cats) {
		t.Errorf("the IPS's categories %v, the vocabulary %v", got, cats)
	}
}
