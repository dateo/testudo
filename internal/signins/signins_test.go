package signins

import (
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/secrets"
)

func TestNames(t *testing.T) {
	k := Key("token")
	if !ValidKey(k) || strings.Contains(Name(Session, "", k), "token") {
		t.Fatalf("key %q", k)
	}
	long := strings.Repeat("a-very-long-host-name.", 10)
	for _, c := range []struct {
		name, member string
	}{{Name(Session, "", k), ""}, {Name(Session, "fw-1", k), "fw-1"}, {Name(Ticket, long, k), long}, {Name(Grant, "a-b-c", k), "a-b-c"}} {
		if !secrets.ValidName(c.name) {
			t.Errorf("the secret store does not take %q", c.name)
		}
		p := Kind(c.name)
		tag, key, ok := Parse(p, c.name)
		if !ok || tag != Tag(c.member) || key != k {
			t.Errorf("Parse(%q) = %q %q %v", c.name, tag, key, ok)
		}
	}
	if Tag("fw1") == Tag("fw2") || Tag("") != "" {
		t.Error("tags")
	}
	for _, bad := range []string{"session-abc", "session-" + strings.Repeat("A", 32), "session-n-" + k, "session-x" + k,
		"session-nfw-" + k, "session-" + k + "0", "session-" + strings.Repeat("0", 64)} {
		if _, _, ok := Parse(Session, bad); ok {
			t.Errorf("Parse accepted %q", bad)
		}
	}
}
