package engine

import (
	"testing"

	"github.com/dateo/testudo/internal/pam"
)

func TestSessionTarget(t *testing.T) {
	for _, c := range []struct {
		cidr string
		port uint16
		kind string
		host string
		want int
	}{
		{"10.0.0.5/32", 0, pam.KindSSH, "10.0.0.5", 22},
		{"10.0.0.5", 2222, pam.KindSSH, "10.0.0.5", 2222},
		{"fd00::5/128", 0, pam.KindRDP, "fd00::5", 3389},
		{"jump.example", 0, pam.KindSSH, "jump.example", 22},
		{"10.0.0.0/24", 22, pam.KindSSH, "", 0},
	} {
		h, p := sessionTarget(c.cidr, c.port, c.kind)
		if h != c.host || p != c.want {
			t.Errorf("%s: %s %d", c.cidr, h, p)
		}
	}
}
