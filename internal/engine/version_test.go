package engine

import (
	"runtime/debug"
	"testing"
)

func TestVersionLine(t *testing.T) {
	vcs := &debug.BuildInfo{GoVersion: "go1.26.0", Settings: []debug.BuildSetting{
		{Key: "vcs.revision", Value: "5defa0f5a1b2c3d4e5f6"},
		{Key: "vcs.time", Value: "2026-12-05T10:00:00Z"},
		{Key: "vcs.modified", Value: "true"},
	}}
	for _, c := range []struct {
		stamped string
		info    *debug.BuildInfo
		want    string
	}{
		{"1.4.0", &debug.BuildInfo{GoVersion: "go1.26.0"}, "testudo 1.4.0, go1.26.0"},
		{"", vcs, "testudo development build (5defa0f5a1b2+dirty, 2026-12-05T10:00:00Z), go1.26.0"},
		{"1.4.0", vcs, "testudo 1.4.0 (5defa0f5a1b2+dirty, 2026-12-05T10:00:00Z), go1.26.0"},
	} {
		if got := versionLine(c.stamped, c.info); got != c.want {
			t.Errorf("versionLine(%q) = %q, want %q", c.stamped, got, c.want)
		}
	}
}
