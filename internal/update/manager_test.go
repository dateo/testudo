package update

import (
	"context"

	"github.com/dateo/testudo/internal/backup"
	"github.com/dateo/testudo/internal/confstore"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeBox struct {
	slots   Slots
	calls   []string
	failImg error
}

func (f *fakeBox) Image(v, base, dir string) error {
	f.calls = append(f.calls, "image "+v)
	if f.failImg != nil {
		return f.failImg
	}
	if _, err := os.Stat(filepath.Join(dir, "root.raw.zst")); err != nil {
		return err
	}
	return nil
}
func (f *fakeBox) Package(base, file string) error {
	f.calls = append(f.calls, "package "+filepath.Base(file))
	return nil
}
func (f *fakeBox) Reboot() error         { f.calls = append(f.calls, "reboot"); return nil }
func (f *fakeBox) Rollback() error       { f.calls = append(f.calls, "rollback"); return nil }
func (f *fakeBox) Slots() (Slots, error) { return f.slots, nil }

func newBox(t *testing.T, current string, ab bool) (*Manager, *fakeBox, *[]Event, Policy) {
	t.Helper()
	free := freeSpace
	freeSpace = func(string) uint64 { return 8 << 30 }
	t.Cleanup(func() { freeSpace = free })
	sec, pub, _, _ := GenerateKey()
	keys := t.TempDir()
	os.WriteFile(filepath.Join(keys, "release.pub"), pub, 0o644)
	src := t.TempDir()
	release(t, src, sec, "1.1.0", map[string]string{"root.raw.zst": "ROOT", "boot.efi": "UKI", "testudo.deb": "DEB"})
	storage := t.TempDir()
	box := &fakeBox{slots: Slots{AB: ab, Booted: current, Slots: []string{current, ""}}}
	var evs []Event
	m := &Manager{StorageDir: storage, Current: current, KeyDir: keys, Installer: box,
		Emit:   func(e Event) { evs = append(evs, e) },
		Backup: func(path string, pass []byte) error { return os.WriteFile(path, []byte("backup"), 0o600) }}
	m.Load()
	return m, box, &evs, Policy{Channel: "stable", Source: "file://" + src}
}

func kinds(evs []Event) string {
	var k []string
	for _, e := range evs {
		k = append(k, e.Kind)
	}
	return strings.Join(k, " ")
}

func TestImageUpdateComesUp(t *testing.T) {
	ctx := context.Background()
	m, box, evs, p := newBox(t, "1.0.0", true)
	rel, err := m.Check(ctx, p)
	if err != nil || rel == nil || rel.Version != "1.1.0" {
		t.Fatal(rel, err)
	}
	if err := m.Install(ctx, p, "", "alice", true); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(box.calls, ","); got != "image 1.1.0,reboot" {
		t.Fatal(got)
	}
	st := m.Status()
	if st.Phase != PhaseRebooting || st.Backup == "" || st.From != "1.0.0" || st.Target != "1.1.0" {
		t.Fatalf("%+v", st)
	}
	if _, err := os.Stat(st.Backup); err != nil {
		t.Fatal("no backup:", err)
	}
	if want := "update.available update.started update.backup update.installed update.rebooting"; kinds(*evs) != want {
		t.Fatal(kinds(*evs))
	}

	// The new version starts: not completed before it is ready.
	*evs = nil
	n := &Manager{StorageDir: m.StorageDir, Current: "1.1.0", KeyDir: m.KeyDir, Installer: box, Emit: m.Emit}
	n.Load()
	if n.Status().Outcome != "" || len(*evs) != 0 {
		t.Fatal("settled before ready", n.Status())
	}
	n.Ready()
	if n.Status().Outcome != "completed" || kinds(*evs) != "update.completed" || n.Status().Available != nil {
		t.Fatalf("%+v %s", n.Status(), kinds(*evs))
	}
}

func TestBrokenImageGoesBack(t *testing.T) {
	ctx := context.Background()
	m, _, evs, p := newBox(t, "1.0.0", true)
	if err := m.Install(ctx, p, "1.1.0", "alice", true); err != nil {
		t.Fatal(err)
	}
	// 1.1.0 runs but never gets ready (no Ready); its tries run out and
	// systemd-boot starts 1.0.0 again. 1.1.0 had moved the configuration
	// on: 1.0.0 restores the backup taken before (a real archive).
	st := m.Status()
	pass, _ := os.ReadFile(filepath.Join(m.StorageDir, "backups", "passphrase"))
	store, err := confstore.Open(filepath.Join(m.StorageDir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	store.Close()
	f, _ := os.Create(st.Backup)
	if _, err := backup.Create(f, m.StorageDir, []byte(strings.TrimSpace(string(pass)))); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if msg, err := Recover(m.StorageDir, "1.0.0", func() bool { return false }); msg != "" || err != nil {
		t.Fatal("restored a configuration 1.0.0 reads:", msg, err)
	}
	msg, err := Recover(m.StorageDir, "1.0.0", func() bool { return true })
	if err != nil || !strings.Contains(msg, "restored") {
		t.Fatal(msg, err)
	}
	if msg, _ := Recover(m.StorageDir, "1.0.0", func() bool { return true }); msg != "" {
		t.Fatal("restored twice")
	}
	*evs = nil
	back := &Manager{StorageDir: m.StorageDir, Current: "1.0.0", KeyDir: m.KeyDir, Installer: m.Installer, Emit: m.Emit}
	back.Load()
	if back.Status().Outcome != "rolled_back" || kinds(*evs) != "update.rolled_back" || (*evs)[0].Alert != "error" || !strings.Contains((*evs)[0].Message, "restored") {
		t.Fatalf("%+v %s", back.Status(), kinds(*evs))
	}
	// Once settled, a restart says nothing again.
	*evs = nil
	back.Load()
	if len(*evs) != 0 {
		t.Fatal(kinds(*evs))
	}
}

func TestManualRollback(t *testing.T) {
	ctx := context.Background()
	m, box, evs, p := newBox(t, "1.0.0", true)
	if err := m.Install(ctx, p, "", "alice", true); err != nil {
		t.Fatal(err)
	}
	box.slots = Slots{AB: true, Booted: "1.1.0", Slots: []string{"1.0.0", "1.1.0"}}
	n := &Manager{StorageDir: m.StorageDir, Current: "1.1.0", KeyDir: m.KeyDir, Installer: box, Emit: m.Emit}
	n.Load()
	n.Ready()
	if err := n.Rollback("bob"); err != nil {
		t.Fatal(err)
	}
	if box.calls[len(box.calls)-1] != "rollback" {
		t.Fatal(box.calls)
	}
	st := n.Status()
	if st.From != "1.0.0" || st.Target != "1.1.0" || st.Backup == "" || !st.Manual {
		t.Fatalf("%+v", st)
	}
	*evs = nil
	back := &Manager{StorageDir: m.StorageDir, Current: "1.0.0", KeyDir: m.KeyDir, Installer: box, Emit: m.Emit}
	back.Load()
	if back.Status().Outcome != "rolled_back" || (*evs)[0].Alert != "warn" || (*evs)[0].Actor != "bob" {
		t.Fatalf("%+v %+v", back.Status(), *evs)
	}
	// Back on 1.0.0, the other slot holds the newer 1.1.0 it left: going
	// there again is an update, not a roll back.
	calls := len(box.calls)
	if err := back.Rollback("bob"); err == nil || !strings.Contains(err.Error(), "newer") || len(box.calls) != calls {
		t.Fatalf("%v %v", err, box.calls)
	}
}

func TestRunningIsTheBootedImage(t *testing.T) {
	osr := filepath.Join(t.TempDir(), "os-release")
	old := OSRelease
	OSRelease = osr
	defer func() { OSRelease = old }()
	if v := Running("1.2.0+git1"); v != "1.2.0.git1" {
		t.Fatal(v)
	}
	if err := os.WriteFile(osr, []byte("ID=debian\nIMAGE_ID=\"testudo-fw6d\"\nIMAGE_VERSION=\"1.3.0\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v := Running("1.2.0"); v != "1.3.0" {
		t.Fatal(v)
	}
}

func TestPackageBoxAndNoRollback(t *testing.T) {
	ctx := context.Background()
	m, box, _, p := newBox(t, "1.0.0", false)
	if err := m.Install(ctx, p, "", "alice", true); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(box.calls, ","); got != "package testudo.deb" {
		t.Fatal(got)
	}
	if err := m.Rollback("bob"); err == nil || !strings.Contains(err.Error(), "no second slot") {
		t.Fatal(err)
	}
}

func TestFailedInstallIsReported(t *testing.T) {
	ctx := context.Background()
	m, box, evs, p := newBox(t, "1.0.0", true)
	box.failImg = os.ErrPermission
	if err := m.Install(ctx, p, "", "alice", false); err == nil {
		t.Fatal("passed")
	}
	if m.Status().Phase != PhaseFailed || !strings.HasSuffix(kinds(*evs), "update.failed") {
		t.Fatal(m.Status(), kinds(*evs))
	}
	// No release above: refused.
	m2, _, _, p2 := newBox(t, "1.1.0", true)
	if err := m2.Install(ctx, p2, "", "alice", false); err == nil {
		t.Fatal("installed nothing newer")
	}
}

func TestBackupsRotate(t *testing.T) {
	m, _, _, _ := newBox(t, "1.0.0", true)
	for i := 0; i < KeepBackups+3; i++ {
		if _, err := m.TakeBackup("1.1."+string(rune('0'+i)), "package"); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(m.Backups()); n != KeepBackups {
		t.Fatal(n)
	}
	if fi, err := os.Stat(filepath.Join(m.StorageDir, "backups", "passphrase")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatal(fi, err)
	}
}

func TestRefusedWithoutRoom(t *testing.T) {
	m, box, evs, p := newBox(t, "1.0.0", true)
	freeSpace = func(string) uint64 { return 100 << 20 }
	err := m.Install(context.Background(), p, "", "alice", true)
	if err == nil || !strings.Contains(err.Error(), "MB free") || len(box.calls) != 0 {
		t.Fatal(err, box.calls)
	}
	if len(m.Backups()) != 0 || !strings.HasSuffix(kinds(*evs), "update.failed") {
		t.Fatal(m.Backups(), kinds(*evs))
	}
}
