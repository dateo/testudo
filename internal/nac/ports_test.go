package nac

import (
	"strings"
	"testing"
)

func TestExpandPorts(t *testing.T) {
	for in, want := range map[string]string{
		"Gi1/0/1-3":        "Gi1/0/1,Gi1/0/2,Gi1/0/3",
		"1:1-1:3":          "1:1,1:2,1:3",
		"ether2-4, ether9": "ether2,ether3,ether4,ether9",
		"1/3":              "1/3",
	} {
		if got := strings.Join(ExpandPorts(in), ","); got != want {
			t.Errorf("%q: %s, want %s", in, got, want)
		}
	}
}

func TestNormalizeMAC(t *testing.T) {
	for in, want := range map[string]string{"AA-BB-CC-00-00-01": "aa:bb:cc:00:00:01", "aabb.cc00.0002": "aa:bb:cc:00:00:02", "AABBCC000003": "aa:bb:cc:00:00:03", "nope": ""} {
		if got := NormalizeMAC(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
