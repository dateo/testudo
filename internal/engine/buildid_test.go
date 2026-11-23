package engine

import "testing"

// A packaged build names itself by its package version: the members of a
// cluster tell two releases apart by it, and the package build turns the
// toolchain's revision stamp off.
func TestBuildIDIsThePackageVersion(t *testing.T) {
	old := Version
	defer func() { Version = old }()
	Version = ""
	if id := buildID(); id == "" {
		t.Fatal("no build id without a stamped version")
	}
	Version = "1.0.0+692+gf67d708"
	if id := buildID(); id != Version {
		t.Fatalf("buildID = %q, want the stamped %q", id, Version)
	}
}
