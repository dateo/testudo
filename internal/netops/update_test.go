package netops

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckUpdateKeepsToTheUpdatesDir(t *testing.T) {
	base := "/var/lib/testudo/updates"
	for _, r := range []UpdateRequest{
		{Action: UpdateImage, Version: "1.0.2", Base: base, Dir: "/etc"},
		{Action: UpdateImage, Version: "1.0.2", Base: base, Dir: base + "/../../etc"},
		{Action: UpdateImage, Version: "../x", Base: base, Dir: base + "/1.0.2"},
		{Action: UpdatePackage, Base: base, File: "/tmp/evil.deb"},
		{Action: UpdatePackage, Base: base, File: base + "/1.0.2/x.sh"},
		{Action: "shell"},
	} {
		if err := checkUpdate(r); err == nil {
			t.Errorf("%+v passed", r)
		}
	}
	for _, r := range []UpdateRequest{
		{Action: UpdateImage, Version: "1.0.2", Base: base, Dir: base + "/1.0.2"},
		{Action: UpdatePackage, Base: base, File: base + "/1.0.2/testudo_1.0.2_amd64.deb"},
		{Action: UpdateReboot}, {Action: UpdateRollback},
	} {
		if err := checkUpdate(r); err != nil {
			t.Errorf("%+v: %v", r, err)
		}
	}
}

func TestCarryInto(t *testing.T) {
	from, root := t.TempDir(), t.TempDir()
	write := func(base, rel, body string, mode os.FileMode) {
		p := filepath.Join(base, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(from, "etc/shadow", "root:$y$old-box:20000:0:99999:7:::\ndaemon:*:1::::::\n", 0o640)
	write(from, "etc/ssh/ssh_host_ed25519_key", "PRIVATE", 0o600)
	write(from, "etc/ssh/ssh_host_ed25519_key.pub", "PUBLIC", 0o644)
	write(from, "etc/machine-id", "0123456789abcdef0123456789abcdef\n", 0o444)
	write(from, "root/.ssh/authorized_keys", "ssh-ed25519 AAAA admin", 0o600)
	write(root, "etc/shadow", "root:$y$image:20100:0:99999:7:::\ntestudo-guacd:!:20100::::::\n", 0o640)
	write(root, "etc/machine-id", "", 0o444)

	if err := carryInto(root, from); err != nil {
		t.Fatal(err)
	}
	shadow, _ := os.ReadFile(filepath.Join(root, "etc/shadow"))
	if !strings.Contains(string(shadow), "root:$y$old-box:") || !strings.Contains(string(shadow), "testudo-guacd:!") || strings.Contains(string(shadow), "daemon:") {
		t.Fatalf("shadow: %q", shadow)
	}
	for rel, want := range map[string]string{"etc/ssh/ssh_host_ed25519_key": "PRIVATE", "etc/machine-id": "0123456789abcdef0123456789abcdef\n", "root/.ssh/authorized_keys": "ssh-ed25519 AAAA admin"} {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil || string(b) != want {
			t.Errorf("%s: %q %v", rel, b, err)
		}
	}
	if fi, _ := os.Stat(filepath.Join(root, "etc/ssh/ssh_host_ed25519_key")); fi.Mode().Perm() != 0o600 {
		t.Errorf("host key mode %v", fi.Mode())
	}
}

func TestMarkRunningBad(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "EFI", "Linux"), 0o755)
	osr := filepath.Join(dir, "os-release")
	os.WriteFile(osr, []byte("ID=debian\nIMAGE_VERSION=1.0.2\n"), 0o644)
	oldOS, oldESP := osReleasePath, espCandidates
	osReleasePath, espCandidates = osr, []string{dir}
	defer func() { osReleasePath, espCandidates = oldOS, oldESP }()

	if err := markRunningBad(); err == nil {
		t.Fatal("no entry of 1.0.2: passed")
	}
	os.WriteFile(filepath.Join(dir, "EFI", "Linux", "testudo-fw6d_1.0.2+2-1.efi"), nil, 0o444)
	if err := markRunningBad(); err == nil || !strings.Contains(err.Error(), "no other version") {
		t.Fatal("no other version: ", err)
	}
	os.WriteFile(filepath.Join(dir, "EFI", "Linux", "testudo-fw6d_1.0.1.efi"), nil, 0o444)
	if err := markRunningBad(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "EFI", "Linux", "testudo-fw6d_1.0.2+0-1.efi")); err != nil {
		t.Fatal("not marked bad:", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "EFI", "Linux", "testudo-fw6d_1.0.1.efi")); err != nil {
		t.Fatal("the other entry moved:", err)
	}
}
