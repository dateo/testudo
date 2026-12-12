package netops

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/dateo/testudo/internal/update"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

// Appliance updates (docs/decisions/0047-appliance-updates.md). Testudo
// fetches and checks a release itself; the privileged side only installs
// what is already checked in <storage>/updates, reboots, and rolls back.

const (
	// OpSystemUpdate installs a staged release, reboots or rolls back
	// (Op.Update).
	OpSystemUpdate OpKind = "system_update"
	// OpQuerySlots reports the root slots and boot entries.
	OpQuerySlots OpKind = "system_slots"
	// OpQueryImageState reports the image install's unit.
	OpQueryImageState OpKind = "system_image_state"
)

// Update actions.
const (
	UpdateImage    = "image"    // systemd-sysupdate into the free slot, then carry the box's identity over
	UpdatePackage  = "package"  // apt-get install of a staged .deb in testudo-update.service
	UpdateReboot   = "reboot"   // systemctl reboot
	UpdateRollback = "rollback" // mark the running UKI bad and reboot into the other slot
	// UpdateImageState reports the image install's unit: running, done,
	// or failed with the end of its log.
	UpdateImageState = "image-state"
)

// ImageUnit is the transient unit an image install runs in.
const ImageUnit = "testudo-update-image"

// UpdateRequest is an update action. Dir and File must be below Base, the
// storage's updates directory, which the caller names and the request
// check keeps to it.
type UpdateRequest struct {
	Action  string `json:"action"`
	Version string `json:"version,omitempty"`
	Base    string `json:"base,omitempty"`
	Dir     string `json:"dir,omitempty"`
	File    string `json:"file,omitempty"`
}

// Slots is what the box boots from.
type Slots struct {
	// AB says the box has two root slots (the appliance on a disk with
	// room for slot B); without, updates come as a package.
	AB bool `json:"ab"`
	// Booted is the running image's version (IMAGE_VERSION).
	Booted string `json:"booted,omitempty"`
	// Slots are the root partitions: their label's version, or "" for
	// the empty one.
	Slots []string `json:"slots,omitempty"`
	// Entries are the boot entries (UKIs) in the ESP, by file name.
	Entries []string `json:"entries,omitempty"`
}

// Paths the update actions use; tests replace them.
var (
	sysupdateBin   = "/usr/lib/systemd/systemd-sysupdate"
	sysupdateDefs  = "/usr/lib/testudo/sysupdate.d"
	partlabelDir   = "/dev/disk/by-partlabel"
	osReleasePath  = "/usr/lib/os-release"
	espCandidates  = []string{"/efi", "/boot", "/boot/efi"}
	updateCommand  = func(name string, args ...string) ([]byte, error) { return exec.Command(name, args...).CombinedOutput() }
	carryOverFiles = []string{"/etc/machine-id", "/root/.ssh/authorized_keys", "/etc/testudo/root-password-expired"}
)

var versionRe = regexp.MustCompile(`^[0-9][0-9A-Za-z.+~-]{0,63}$`)

// SystemUpdate does an update action.
func (w *Writer) SystemUpdate(req UpdateRequest) error {
	if !w.AllowWrites {
		return ErrWritesDisabled
	}
	return w.mutate(Op{Kind: OpSystemUpdate, Update: &req})
}

// ImageState follows an image install: "activating" while it runs,
// "active" when it is done, an error when it failed.
func (w *Writer) ImageState() (string, error) {
	var res NftResult
	if err := w.queryInto(Op{Kind: OpQueryImageState}, &res); err != nil {
		return "", err
	}
	if res.Error != "" {
		return res.Output, errors.New(res.Error)
	}
	return res.Output, nil
}

// imageState asks the runner (in the helper) for the image unit's state.
func imageState() NftResult {
	updateRunnerMu.RLock()
	fn := updateRunner
	updateRunnerMu.RUnlock()
	if fn == nil {
		fn = RunUpdate
	}
	return fn(UpdateRequest{Action: UpdateImageState})
}

// SystemSlots reports the root slots and boot entries.
func (w *Writer) SystemSlots() (Slots, error) {
	var s Slots
	err := w.queryInto(Op{Kind: OpQuerySlots}, &s)
	return s, err
}

// below says whether p is a path inside base (both cleaned, absolute).
func below(base, p string) bool {
	if !filepath.IsAbs(base) || !filepath.IsAbs(p) {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(base), filepath.Clean(p))
	return err == nil && rel != "." && !strings.HasPrefix(rel, "..")
}

func checkUpdate(r UpdateRequest) error {
	switch r.Action {
	case UpdateImage:
		if !versionRe.MatchString(r.Version) || !below(r.Base, r.Dir) {
			return errors.New("update: an image needs its version and its directory below the updates directory")
		}
	case UpdatePackage:
		if !below(r.Base, r.File) || !strings.HasSuffix(r.File, ".deb") {
			return errors.New("update: a package must be a .deb below the updates directory")
		}
	case UpdateReboot, UpdateRollback, UpdateImageState:
	default:
		return fmt.Errorf("update: unknown action %q", r.Action)
	}
	return nil
}

var (
	updateRunnerMu sync.RWMutex
	updateRunner   func(UpdateRequest) NftResult
)

// SetUpdateRunner routes every update request of this process through fn
// (the privileged helper's runner, which may start programs).
func SetUpdateRunner(fn func(UpdateRequest) NftResult) {
	updateRunnerMu.Lock()
	updateRunner = fn
	updateRunnerMu.Unlock()
}

func runSystemUpdate(r UpdateRequest) error {
	if err := checkUpdate(r); err != nil {
		return err
	}
	updateRunnerMu.RLock()
	fn := updateRunner
	updateRunnerMu.RUnlock()
	if fn == nil {
		fn = RunUpdate
	}
	if res := fn(r); res.Error != "" {
		return errors.New(res.Error)
	}
	return nil
}

// SlotCommand is the program a transient unit runs for an image install
// or a roll back: testudo itself (InstallImage, MarkRunningBad), outside
// testudo.service's sandbox, which keeps the disks and the ESP read-only.
var SlotCommand = func() string {
	exe, err := os.Executable()
	if err != nil {
		return "/usr/bin/testudo"
	}
	return exe
}

// Hidden subcommands of testudo the transient units run.
const (
	SlotInstallArg = "__update-slot"
	SlotMarkBadArg = "__update-mark-bad"
)

// RunUpdate does an update action; the runner calls it. Every action that
// writes the disk runs in a transient unit of its own (systemd-run), as
// root outside Testudo's sandbox; a package install outlives Testudo's
// restart that way.
func RunUpdate(r UpdateRequest) NftResult {
	if err := checkUpdate(r); err != nil {
		return NftResult{Error: err.Error()}
	}
	unit := func(name string, args ...string) error {
		out, err := updateCommand("systemd-run", append([]string{"--unit=" + name, "--wait", "--pipe", "--collect", "--quiet",
			"--property=Type=exec", "--"}, args...)...)
		if err != nil {
			return fmt.Errorf("%s: %v: %s", name, err, tail(out))
		}
		return nil
	}
	var err error
	switch r.Action {
	case UpdateImage:
		// Writing a slot takes minutes: started, not waited for (the
		// runner serves the firewall too); UpdateImageState follows it.
		_, _ = updateCommand("systemctl", "stop", ImageUnit+".service")
		_, _ = updateCommand("systemctl", "reset-failed", ImageUnit+".service")
		out, cerr := updateCommand("systemd-run", "--unit="+ImageUnit, "--no-block", "--quiet",
			"--property=Type=oneshot", "--property=RemainAfterExit=yes", "--",
			SlotCommand(), SlotInstallArg, r.Version, r.Dir)
		if cerr != nil {
			err = fmt.Errorf("%s: %v: %s", ImageUnit, cerr, tail(out))
		}
	case UpdateImageState:
		out, _ := updateCommand("systemctl", "show", "-P", "ActiveState", ImageUnit+".service")
		state := strings.TrimSpace(string(out))
		if state == "failed" {
			log, _ := updateCommand("journalctl", "-u", ImageUnit, "-n", "15", "-o", "cat", "--no-pager")
			return NftResult{Output: "failed", Error: ImageUnit + " failed: " + tail(log)}
		}
		return NftResult{Output: state}
	case UpdatePackage:
		// Not waited for: the package restarts Testudo, and this request
		// with it.
		out, cerr := updateCommand("systemd-run", "--unit=testudo-update", "--collect", "--quiet",
			"--setenv=DEBIAN_FRONTEND=noninteractive", "--",
			"apt-get", "install", "-y", "--allow-downgrades", "-o", "Dpkg::Options::=--force-confold", r.File)
		if cerr != nil {
			err = fmt.Errorf("apt-get: %v: %s", cerr, tail(out))
		}
	case UpdateRollback:
		if err = unit("testudo-update-rollback", SlotCommand(), SlotMarkBadArg); err == nil {
			err = reboot()
		}
	case UpdateReboot:
		err = reboot()
	}
	if err != nil {
		return NftResult{Error: err.Error()}
	}
	return NftResult{Output: "ok"}
}

func reboot() error {
	if out, err := updateCommand("systemctl", "reboot"); err != nil {
		return fmt.Errorf("reboot: %v: %s", err, tail(out))
	}
	return nil
}

// InstallImage writes a checked release into the free slot with
// systemd-sysupdate and carries the box's identity over (testudo
// __update-slot, as root in a transient unit).
func InstallImage(version, dir string) error {
	if !versionRe.MatchString(version) || !filepath.IsAbs(dir) {
		return errors.New("update: bad version or directory")
	}
	out, err := updateCommand(sysupdateBin, "--definitions="+sysupdateDefs, "--transfer-source="+dir, "update", version)
	if err != nil {
		return fmt.Errorf("systemd-sysupdate: %v: %s", err, tail(out))
	}
	return carryOver(version)
}

// MarkRunningBad marks the running version's boot entry bad (testudo
// __update-mark-bad).
func MarkRunningBad() error { return markRunningBad() }

func tail(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 600 {
		s = "…" + s[len(s)-600:]
	}
	return s
}

// imageVersion is IMAGE_VERSION of the running image.
func imageVersion() string { return update.BootedImage(osReleasePath) }

func esp() string {
	for _, d := range espCandidates {
		if fi, err := os.Stat(filepath.Join(d, "EFI", "Linux")); err == nil && fi.IsDir() {
			return d
		}
	}
	return ""
}

// querySlots reads the slots from the partition labels and the boot
// entries from the ESP.
func querySlots() (Slots, error) {
	s := Slots{Booted: imageVersion()}
	labels, _ := os.ReadDir(partlabelDir)
	for _, l := range labels {
		switch n := l.Name(); {
		case n == "_empty":
			s.Slots = append(s.Slots, "")
		case strings.HasPrefix(n, "testudo_"):
			s.Slots = append(s.Slots, strings.TrimPrefix(n, "testudo_"))
		}
	}
	if e := esp(); e != "" {
		ents, _ := os.ReadDir(filepath.Join(e, "EFI", "Linux"))
		for _, f := range ents {
			if strings.HasPrefix(f.Name(), "testudo-fw6d_") && strings.HasSuffix(f.Name(), ".efi") {
				s.Entries = append(s.Entries, f.Name())
			}
		}
	}
	_, defs := os.Stat(sysupdateDefs)
	s.AB = s.Booted != "" && defs == nil && len(s.Slots) >= 2
	return s, nil
}

// entryRe splits a UKI's name: version, then the boot counter if any.
var entryRe = regexp.MustCompile(`^testudo-fw6d_(.+?)(\+[0-9]+(-[0-9]+)?)?\.efi$`)

// markRunningBad renames the running version's UKI to +0-<done>: systemd-
// boot sorts it after the good ones and boots the other slot.
func markRunningBad() error {
	v := imageVersion()
	e := esp()
	if v == "" || e == "" {
		return errors.New("rollback: this box does not boot a Testudo image from an ESP")
	}
	dir := filepath.Join(e, "EFI", "Linux")
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	others := 0
	var mine string
	for _, f := range ents {
		m := entryRe.FindStringSubmatch(f.Name())
		if m == nil {
			continue
		}
		if m[1] == v {
			mine = f.Name()
		} else {
			others++
		}
	}
	if mine == "" {
		return fmt.Errorf("rollback: no boot entry of %s in %s", v, dir)
	}
	if others == 0 {
		return errors.New("rollback: there is no other version to go back to")
	}
	bad := fmt.Sprintf("testudo-fw6d_%s+0-1.efi", v)
	if mine == bad {
		return nil
	}
	if err := os.Rename(filepath.Join(dir, mine), filepath.Join(dir, bad)); err != nil {
		return err
	}
	unix.Sync()
	return nil
}

// waitForDevice waits for udev to make a device's link: systemd-sysupdate
// relabels the slot it wrote, and udev renames the link a moment later.
func waitForDevice(dev string, limit time.Duration) error {
	_ = exec.Command("udevadm", "settle", "--timeout=30").Run()
	deadline := time.Now().Add(limit)
	for {
		_, err := os.Stat(dev)
		if err == nil || time.Now().After(deadline) {
			return err
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// carryOver mounts the slot just written and copies what makes the box
// this box: root's password and keys, the SSH host keys, the machine ID.
// Testudo's own state is on the shared state partition.
func carryOver(version string) error {
	dev := filepath.Join(partlabelDir, "testudo_"+version)
	if err := waitForDevice(dev, 30*time.Second); err != nil {
		return fmt.Errorf("update: the new slot %s is not there: %w", dev, err)
	}
	mnt, err := os.MkdirTemp("", "testudo-slot-")
	if err != nil {
		return err
	}
	defer os.Remove(mnt)
	if err := unix.Mount(dev, mnt, "ext4", unix.MS_NOSUID|unix.MS_NODEV|unix.MS_NOEXEC, ""); err != nil {
		return fmt.Errorf("update: mount %s: %w", dev, err)
	}
	defer unix.Unmount(mnt, 0)
	if err := carryInto(mnt, "/"); err != nil {
		return err
	}
	unix.Sync()
	return nil
}

// carryInto copies the carried files from the running root (from) into
// the new slot (root).
func carryInto(root, from string) error {
	keys, _ := filepath.Glob(filepath.Join(from, "etc/ssh/ssh_host_*"))
	files := keys
	for _, f := range carryOverFiles {
		files = append(files, filepath.Join(from, f))
	}
	for _, src := range files {
		fi, err := os.Lstat(src)
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		rel, _ := filepath.Rel(from, src)
		if err := copyFile(src, filepath.Join(root, rel), fi.Mode().Perm()); err != nil {
			return err
		}
	}
	return carryRootPassword(filepath.Join(from, "etc/shadow"), filepath.Join(root, "etc/shadow"))
}

func copyFile(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst+".tmp", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := os.Chmod(dst+".tmp", mode); err != nil {
		return err
	}
	return os.Rename(dst+".tmp", dst)
}

// carryRootPassword puts root's line of the running shadow into the new
// one, leaving the new image's system accounts as they are.
func carryRootPassword(from, to string) error {
	cur, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	var root []byte
	for _, l := range bytes.Split(cur, []byte("\n")) {
		if bytes.HasPrefix(l, []byte("root:")) {
			root = l
		}
	}
	if root == nil {
		return nil
	}
	next, err := os.ReadFile(to)
	if err != nil {
		return err
	}
	lines := bytes.Split(next, []byte("\n"))
	found := false
	for i, l := range lines {
		if bytes.HasPrefix(l, []byte("root:")) {
			lines[i], found = root, true
		}
	}
	if !found {
		lines = append([][]byte{root}, lines...)
	}
	fi, err := os.Stat(to)
	if err != nil {
		return err
	}
	return writeAtomic(to, bytes.Join(lines, []byte("\n")), fi.Mode().Perm())
}

func writeAtomic(path string, b []byte, mode os.FileMode) error {
	if err := os.WriteFile(path+".tmp", b, mode); err != nil {
		return err
	}
	if err := os.Chmod(path+".tmp", mode); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
