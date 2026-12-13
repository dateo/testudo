package update

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/dateo/testudo/internal/backup"
)

// The update manager of a node (docs/decisions/0047-appliance-updates.md):
// it checks the policy's source, takes a backup, stages a release and has
// the privileged side install it; after a reboot it tells whether the new
// version came up or the box went back.

// Phases of an update.
const (
	PhaseIdle       = "idle"
	PhaseInstalling = "installing"
	PhaseInstalled  = "installed" // an image waits in the other slot for the reboot
	PhaseRebooting  = "rebooting"
	PhaseFailed     = "failed"
)

// Events, for the audit log and alerts.
const (
	EvAvailable  = "update.available"
	EvStarted    = "update.started"
	EvBackup     = "update.backup"
	EvInstalled  = "update.installed"
	EvRebooting  = "update.rebooting"
	EvCompleted  = "update.completed"
	EvFailed     = "update.failed"
	EvRolledBack = "update.rolled_back"
	EvRollback   = "update.rollback"
)

// KeepBackups is how many backups made before updates are kept.
const KeepBackups = 5

// Free space an update needs on the storage besides its backup.
const (
	needImage   = 2 << 30
	needPackage = 256 << 20
)

// Policy is what the manager reads of the node's update_policy.
type Policy struct {
	Channel     string
	Pin         string
	Source      string
	Interval    time.Duration
	AutoInstall bool
	RebootAuto  bool
	InWindow    func(time.Time) bool
}

// Slots is what the box boots from (netops.Slots).
type Slots struct {
	AB      bool     `json:"ab"`
	Booted  string   `json:"booted,omitempty"`
	Slots   []string `json:"slots,omitempty"`
	Entries []string `json:"entries,omitempty"`
}

// Installer is the privileged side.
type Installer interface {
	Image(version, base, dir string) error
	Package(base, file string) error
	Reboot() error
	Rollback() error
	Slots() (Slots, error)
}

// Event is one step, for the audit log and, when Alert, the alerts.
type Event struct {
	Kind    string
	Actor   string
	Version string
	Message string
	Err     error
	Alert   string // severity of an alert; "" for the audit log only
}

// State is the update state of the node, kept in <storage>/updates/state.json.
type State struct {
	Phase     string    `json:"phase"`
	CheckedAt time.Time `json:"checked_at,omitzero"`
	CheckErr  string    `json:"check_error,omitempty"`
	// Available is the newest release the source offers above the
	// running version, checked against the trusted keys.
	Available *Release `json:"available,omitempty"`
	KeyID     string   `json:"key_id,omitempty"`
	// From and Target are the versions of the update under way, or of
	// the last one: after the reboot the running version tells which
	// came up.
	From   string `json:"from,omitempty"`
	Target string `json:"target,omitempty"`
	Mode   string `json:"mode,omitempty"`
	Actor  string `json:"actor,omitempty"`
	// Backup is the archive taken before it.
	Backup   string    `json:"backup,omitempty"`
	BackupAt time.Time `json:"backup_at,omitzero"`
	Error    string    `json:"error,omitempty"`
	// Outcome of the last update after its reboot: completed or
	// rolled_back; Restored says a rolled-back box restored the backup.
	Outcome string `json:"outcome,omitempty"`
	// Manual is a roll back someone asked for.
	Manual   bool      `json:"manual,omitempty"`
	Restored bool      `json:"restored,omitempty"`
	At       time.Time `json:"at,omitzero"`
}

// Manager runs updates of one node.
type Manager struct {
	StorageDir string
	Current    string // the running version (image version)
	KeyDir     string
	Installer  Installer
	Emit       func(Event)
	// Backup writes a backup archive; nil is backup.Create of StorageDir.
	Backup func(path string, pass []byte) error

	mu    sync.Mutex
	state State
	busy  bool
}

func (m *Manager) dir() string       { return filepath.Join(m.StorageDir, "updates") }
func (m *Manager) backupDir() string { return filepath.Join(m.StorageDir, "backups") }
func (m *Manager) statePath() string { return filepath.Join(m.dir(), "state.json") }
func (m *Manager) passPath() string  { return filepath.Join(m.backupDir(), "passphrase") }
func (m *Manager) emit(ev Event) {
	if m.Emit != nil {
		m.Emit(ev)
	}
}
func (m *Manager) keys() ([]Key, error) {
	dir := m.KeyDir
	if dir == "" {
		dir = KeyDir
	}
	k, err := LoadKeys(dir)
	if err == nil && len(k) == 0 {
		err = fmt.Errorf("update: no signing key is trusted (%s is empty)", dir)
	}
	return k, err
}

// Load reads the state and settles an update the box went back from: call
// it once at start, after Recover.
func (m *Manager) Load() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state = readState(m.statePath())
	if m.state.Phase == "" {
		m.state.Phase = PhaseIdle
	}
	st := &m.state
	if st.Target == "" || st.Outcome != "" || st.Phase != PhaseRebooting || m.Current != st.From || m.Current == st.Target {
		return
	}
	st.Outcome, st.Phase, st.At = "rolled_back", PhaseIdle, time.Now()
	msg := st.Target + " did not come up; the box went back to " + st.From
	sev := "error"
	if st.Manual {
		msg, sev = "rolled back from "+st.Target+" to "+st.From, "warn"
	}
	if st.Restored {
		msg += "; the configuration was restored from the backup taken before " + st.Target
	}
	m.emit(Event{Kind: EvRolledBack, Actor: st.Actor, Version: st.Target, Message: msg, Alert: sev})
	m.saveLocked()
}

// Ready settles an update once the new version is ready (the boot is
// blessed by the same signal): call it when Testudo is ready.
func (m *Manager) Ready() {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := &m.state
	if st.Target == "" || st.Outcome != "" || m.Current != st.Target || st.Manual ||
		(st.Phase != PhaseRebooting && st.Phase != PhaseInstalled && st.Phase != PhaseInstalling) {
		return
	}
	st.Outcome, st.Phase, st.At = "completed", PhaseIdle, time.Now()
	if st.Available != nil && Compare(st.Available.Version, m.Current) <= 0 {
		st.Available = nil
	}
	m.emit(Event{Kind: EvCompleted, Actor: st.Actor, Version: st.Target, Message: "now running " + st.Target + " (was " + st.From + ")", Alert: "info"})
	m.saveLocked()
}

// Status is the state as it is.
func (m *Manager) Status() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

func (m *Manager) saveLocked() {
	_ = os.MkdirAll(m.dir(), 0o700)
	b, _ := json.MarshalIndent(m.state, "", " ")
	tmp := m.statePath() + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, m.statePath())
	}
}

func readState(path string) State {
	var st State
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	return st
}

// Check reads the policy's channel and says the newest release above the
// running version, checked against the trusted keys.
func (m *Manager) Check(ctx context.Context, p Policy) (*Release, error) {
	rel, keyID, err := m.find(ctx, p)
	m.mu.Lock()
	defer m.mu.Unlock()
	before := m.state.Available
	m.state.CheckedAt = time.Now()
	m.state.CheckErr = ""
	if err != nil {
		m.state.CheckErr = err.Error()
		m.saveLocked()
		return nil, err
	}
	m.state.Available, m.state.KeyID = rel, keyID
	m.saveLocked()
	if rel != nil && (before == nil || before.Version != rel.Version) {
		m.emit(Event{Kind: EvAvailable, Actor: "system", Version: rel.Version, Message: "Testudo " + rel.Version + " is available (signed by key " + keyID + ")", Alert: "info"})
	}
	return rel, nil
}

func (m *Manager) find(ctx context.Context, p Policy) (*Release, string, error) {
	if p.Source == "" {
		return nil, "", errors.New("update: the update policy names no source")
	}
	src, err := ParseSource(p.Source)
	if err != nil {
		return nil, "", err
	}
	keys, err := m.keys()
	if err != nil {
		return nil, "", err
	}
	ix, err := src.Index(ctx, keys, p.Channel)
	if err != nil {
		return nil, "", err
	}
	ir, ok := ix.Newest(m.Current, p.Pin)
	if !ok {
		return nil, "", nil
	}
	rel, keyID, err := src.Describe(ctx, keys, ir)
	if err != nil {
		return nil, "", err
	}
	return &rel, keyID, nil
}

// Busy says an install is under way.
func (m *Manager) Busy() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.busy
}

// ErrBusy is an update already under way.
var ErrBusy = errors.New("update: an update is under way")

// Install takes a backup, stages the release and installs it. An image
// goes into the other slot and waits for the reboot unless reboot is set;
// a package is installed at once and restarts Testudo. version "" is the
// newest the source offers.
func (m *Manager) Install(ctx context.Context, p Policy, version, actor string, reboot bool) error {
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return ErrBusy
	}
	m.busy = true
	m.mu.Unlock()
	defer func() { m.mu.Lock(); m.busy = false; m.mu.Unlock() }()

	fail := func(target string, err error) error {
		m.mu.Lock()
		m.state.Phase, m.state.Error = PhaseFailed, err.Error()
		m.saveLocked()
		m.mu.Unlock()
		m.emit(Event{Kind: EvFailed, Actor: actor, Version: target, Err: err, Message: err.Error(), Alert: "error"})
		return err
	}

	if version != "" {
		p.Pin = version
	}
	src, err := ParseSource(p.Source)
	if err != nil {
		return fail(version, err)
	}
	keys, err := m.keys()
	if err != nil {
		return fail(version, err)
	}
	ix, err := src.Index(ctx, keys, p.Channel)
	if err != nil {
		return fail(version, err)
	}
	ir, ok := ix.Newest(m.Current, p.Pin)
	if !ok {
		return fail(version, fmt.Errorf("update: no release above %s to install", m.Current))
	}
	slots, err := m.Installer.Slots()
	if err != nil {
		return fail(ir.Version, err)
	}
	mode := "package"
	if slots.AB {
		mode = "image"
	}

	m.mu.Lock()
	m.state = State{Phase: PhaseInstalling, From: m.Current, Target: ir.Version, Mode: mode, Actor: actor,
		Available: m.state.Available, KeyID: m.state.KeyID, CheckedAt: m.state.CheckedAt}
	m.saveLocked()
	m.mu.Unlock()
	m.emit(Event{Kind: EvStarted, Actor: actor, Version: ir.Version, Message: fmt.Sprintf("update from %s to %s (%s)", m.Current, ir.Version, mode)})

	bk, err := m.TakeBackup(ir.Version, mode)
	if err != nil {
		return fail(ir.Version, err)
	}
	m.mu.Lock()
	m.state.Backup, m.state.BackupAt = bk, time.Now()
	m.saveLocked()
	m.mu.Unlock()
	m.emit(Event{Kind: EvBackup, Actor: actor, Version: ir.Version, Message: "backup before the update: " + bk})

	staged, err := src.Stage(ctx, keys, ir, m.dir(), mode)
	if err != nil {
		return fail(ir.Version, err)
	}
	switch mode {
	case "image":
		err = m.Installer.Image(ir.Version, m.dir(), staged.Dir)
	default:
		err = m.Installer.Package(m.dir(), filepath.Join(staged.Dir, staged.Release.Package))
	}
	if err != nil {
		return fail(ir.Version, err)
	}
	m.mu.Lock()
	m.state.Phase = PhaseInstalled
	if mode == "package" {
		// The package restarts Testudo: the next start settles it.
		m.state.Phase = PhaseRebooting
	}
	m.saveLocked()
	m.mu.Unlock()
	m.emit(Event{Kind: EvInstalled, Actor: actor, Version: ir.Version, Message: fmt.Sprintf("%s installed (%s, key %s)", ir.Version, mode, staged.KeyID)})
	m.cleanStaged(ir.Version)
	if mode == "image" && reboot {
		return m.Reboot(actor)
	}
	return nil
}

// Reboot reboots into an installed image.
func (m *Manager) Reboot(actor string) error {
	m.mu.Lock()
	if m.state.Phase != PhaseInstalled {
		m.mu.Unlock()
		return errors.New("update: no installed image waits for a reboot")
	}
	m.state.Phase = PhaseRebooting
	m.saveLocked()
	target := m.state.Target
	m.mu.Unlock()
	m.emit(Event{Kind: EvRebooting, Actor: actor, Version: target, Message: "rebooting into " + target})
	return m.Installer.Reboot()
}

// Rollback boots the other slot's version: the running one is marked bad.
// A box that took the update as a package goes back by hand (apt install
// of the old package, then backup restore).
func (m *Manager) Rollback(actor string) error {
	slots, err := m.Installer.Slots()
	if err != nil {
		return err
	}
	if !slots.AB {
		return errors.New("update: this box has no second slot; install the previous package and restore the backup taken before the update (docs/operations/upgrades.md)")
	}
	m.mu.Lock()
	st := m.state
	other := ""
	for _, s := range slots.Slots {
		if s != "" && s != m.Current {
			other = s
		}
	}
	if other == "" {
		m.mu.Unlock()
		return errors.New("update: the other slot holds no version to go back to")
	}
	// Back means older: a newer version in the other slot is one this box
	// left, a roll back or a failed boot marked it bad. Installing it again
	// is an update.
	if Compare(other, m.Current) > 0 {
		m.mu.Unlock()
		return fmt.Errorf("update: the other slot holds %s, newer than %s: install it as an update", other, m.Current)
	}
	// After the reboot, Load sees From and says it rolled back; Recover
	// restores the backup of the update that brought the running version
	// in when the configuration has moved on.
	m.state = State{Phase: PhaseRebooting, From: other, Target: m.Current, Mode: "image", Actor: actor,
		Backup: st.Backup, BackupAt: st.BackupAt, Manual: true}
	if st.Target != m.Current || st.From != other {
		m.state.Backup, m.state.BackupAt = "", time.Time{}
	}
	m.saveLocked()
	m.mu.Unlock()
	m.emit(Event{Kind: EvRollback, Actor: actor, Version: other, Message: "rolling back from " + m.Current + " to " + other})
	return m.Installer.Rollback()
}

// Tick does what the policy says is due: check every interval, install by
// itself in the window, reboot into an installed image in the window.
func (m *Manager) Tick(ctx context.Context, p Policy, now time.Time) {
	st := m.Status()
	if now.Sub(st.CheckedAt) >= p.Interval {
		_, _ = m.Check(ctx, p)
		st = m.Status()
	}
	in := p.InWindow == nil || p.InWindow(now)
	switch {
	case st.Phase == PhaseInstalled && p.RebootAuto && in:
		_ = m.Reboot("system")
	case st.Phase == PhaseIdle && p.AutoInstall && in && st.Available != nil:
		_ = m.Install(ctx, p, st.Available.Version, "system", p.RebootAuto)
	}
}

// TakeBackup writes a backup to <storage>/backups, keeping the newest
// KeepBackups made before updates. It refuses when the storage has no room
// for the backup and the release.
func (m *Manager) TakeBackup(target, mode string) (string, error) {
	if err := os.MkdirAll(m.backupDir(), 0o700); err != nil {
		return "", err
	}
	pass, err := m.passphrase()
	if err != nil {
		return "", err
	}
	need := uint64(needPackage)
	if mode == "image" {
		need = needImage
	}
	need += uint64(dirSize(filepath.Join(m.StorageDir, "config")))
	if free := freeSpace(m.StorageDir); free < need {
		return "", fmt.Errorf("update: the storage has %d MB free, the update needs %d MB (backup and release)", free>>20, need>>20)
	}
	name := fmt.Sprintf("before-%s-%s-%s.tbk", safe(m.Current), safe(target), time.Now().UTC().Format("20060102T150405Z"))
	path := filepath.Join(m.backupDir(), name)
	write := m.Backup
	if write == nil {
		write = func(path string, pass []byte) error {
			f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
			if err != nil {
				return err
			}
			_, err = backup.Create(f, m.StorageDir, pass)
			if cerr := f.Close(); err == nil {
				err = cerr
			}
			return err
		}
	}
	if err := write(path, pass); err != nil {
		os.Remove(path)
		return "", fmt.Errorf("update: backup: %w", err)
	}
	m.rotate()
	return path, nil
}

func safe(v string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '.' || r == '-' {
			return r
		}
		return '_'
	}, v)
}

// passphrase is the key of the update backups, made on first use.
func (m *Manager) passphrase() ([]byte, error) {
	if b, err := os.ReadFile(m.passPath()); err == nil {
		if p := strings.TrimSpace(string(b)); p != "" {
			return []byte(p), nil
		}
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	p := hex.EncodeToString(raw)
	if err := os.WriteFile(m.passPath(), []byte(p+"\n"), 0o600); err != nil {
		return nil, err
	}
	return []byte(p), nil
}

// rotate keeps the newest KeepBackups update backups.
func (m *Manager) rotate() {
	names, _ := filepath.Glob(filepath.Join(m.backupDir(), "before-*.tbk"))
	slices.SortFunc(names, func(a, b string) int {
		ia, _ := os.Stat(a)
		ib, _ := os.Stat(b)
		if ia == nil || ib == nil {
			return strings.Compare(a, b)
		}
		return ia.ModTime().Compare(ib.ModTime())
	})
	for len(names) > KeepBackups {
		os.Remove(names[0])
		names = names[1:]
	}
}

// Backups are the update backups, newest first.
func (m *Manager) Backups() []string {
	names, _ := filepath.Glob(filepath.Join(m.backupDir(), "before-*.tbk"))
	slices.Reverse(names)
	return names
}

// cleanStaged removes staged releases other than keep.
func (m *Manager) cleanStaged(keep string) {
	ents, _ := os.ReadDir(m.dir())
	for _, e := range ents {
		if e.IsDir() && e.Name() != keep {
			os.RemoveAll(filepath.Join(m.dir(), e.Name()))
		}
	}
}

// freeSpace is what the storage has free; tests replace it.
var freeSpace = freeBytes

func freeBytes(dir string) uint64 {
	var s unix.Statfs_t
	if unix.Statfs(dir, &s) != nil {
		return 1 << 62
	}
	return s.Bavail * uint64(s.Bsize)
}

func dirSize(dir string) int64 {
	var n int64
	_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if fi, err := d.Info(); err == nil {
				n += fi.Size()
			}
		}
		return nil
	})
	return n
}

// Recover runs before the configuration store opens: when the box came
// back to the version it was updated from and the newer version left a
// configuration this one cannot read, it restores the backup taken before
// that update. It returns what it did, for the log.
func Recover(storageDir, current string, newer func() bool) (string, error) {
	path := filepath.Join(storageDir, "updates", "state.json")
	st := readState(path)
	if st.Target == "" || st.Outcome != "" || st.Restored || current != st.From || current == st.Target {
		return "", nil
	}
	if !newer() {
		return "", nil
	}
	if st.Backup == "" {
		return "", fmt.Errorf("update: %s left a configuration %s cannot read, and no backup was taken before it", st.Target, current)
	}
	pass, err := os.ReadFile(filepath.Join(storageDir, "backups", "passphrase"))
	if err != nil {
		return "", err
	}
	f, err := os.Open(st.Backup)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := backup.Restore(f, storageDir, []byte(strings.TrimSpace(string(pass))), backup.RestoreOptions{Force: true}); err != nil {
		return "", fmt.Errorf("update: restore %s: %w", st.Backup, err)
	}
	st.Restored = true
	if st.Phase != PhaseRebooting {
		st.Phase = PhaseRebooting
	}
	b, _ := json.MarshalIndent(st, "", " ")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		return "", err
	}
	return "restored " + st.Backup + ": " + st.Target + " had moved the configuration past what " + current + " reads", nil
}

// OSRelease is the running system's os-release.
var OSRelease = "/usr/lib/os-release"

// BootedImage is IMAGE_VERSION of an os-release: the version of the image
// that runs, empty on a box installed from the package.
func BootedImage(osRelease string) string {
	b, err := os.ReadFile(osRelease)
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "IMAGE_VERSION="); ok {
			return strings.Trim(v, `"'`)
		}
	}
	return ""
}

// Running is the version this box runs: the booted image's on an image
// box (each slot carries its own), else the package's.
func Running(pkgVersion string) string {
	if v := BootedImage(OSRelease); v != "" {
		return v
	}
	return ImageVersion(pkgVersion)
}

// ImageVersion is a package version as releases name it: "+" and "~" do
// not go into image and file names (scripts/build-appliance.sh).
func ImageVersion(v string) string { return strings.NewReplacer("+", ".", "~", ".").Replace(v) }
