package signins

import (
	"strings"
	"testing"
)

func TestNames(t *testing.T) {
	k := Key("token")
	if !ValidKey(k) || strings.Contains(Name(Session, "", k), "token") {
		t.Fatalf("key %q", k)
	}
	for _, c := range []struct {
		name, member string
	}{{Name(Session, "", k), ""}, {Name(Session, "fw-1", k), "fw-1"}, {Name(Grant, "a-b-c", k), "a-b-c"}} {
		p := Kind(c.name)
		m, key, ok := Parse(p, c.name)
		if !ok || m != c.member || key != k {
			t.Errorf("Parse(%q) = %q %q %v", c.name, m, key, ok)
		}
	}
	for _, bad := range []string{"session-abc", "session-" + strings.Repeat("A", 64), "session-n-" + k, "session-x" + k,
		"session-nfw" + k, "access-r-" + k, "session-" + k + "x"} {
		if _, _, ok := Parse(Kind(bad), bad); ok && Kind(bad) != "" {
			t.Errorf("Parse accepted %q", bad)
		}
	}
}
