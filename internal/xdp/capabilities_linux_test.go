package xdp

import (
	"bufio"
	"errors"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/cilium/ebpf"
	"golang.org/x/sys/unix"
)

// capNumbers names the capabilities the service unit may list.
var capNumbers = map[string]uint{
	"CAP_CHOWN": unix.CAP_CHOWN, "CAP_DAC_OVERRIDE": unix.CAP_DAC_OVERRIDE, "CAP_DAC_READ_SEARCH": unix.CAP_DAC_READ_SEARCH,
	"CAP_FOWNER": unix.CAP_FOWNER, "CAP_KILL": unix.CAP_KILL, "CAP_SETGID": unix.CAP_SETGID, "CAP_SETUID": unix.CAP_SETUID,
	"CAP_NET_BIND_SERVICE": unix.CAP_NET_BIND_SERVICE, "CAP_NET_ADMIN": unix.CAP_NET_ADMIN, "CAP_NET_RAW": unix.CAP_NET_RAW,
	"CAP_SYS_PTRACE": unix.CAP_SYS_PTRACE, "CAP_SYS_TIME": unix.CAP_SYS_TIME, "CAP_AUDIT_WRITE": unix.CAP_AUDIT_WRITE,
	"CAP_SYS_ADMIN": unix.CAP_SYS_ADMIN, "CAP_PERFMON": unix.CAP_PERFMON, "CAP_BPF": unix.CAP_BPF,
}

// serviceCapabilities reads CapabilityBoundingSet of the packaged unit.
func serviceCapabilities(t *testing.T) (mask uint64, names []string) {
	t.Helper()
	// In the container of scripts/netns-tests.sh only the test binaries
	// and the unit are there.
	path := os.Getenv("TESTUDO_SERVICE_UNIT")
	if path == "" {
		path = "../../packaging/systemd/testudo.service"
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		v, ok := strings.CutPrefix(sc.Text(), "CapabilityBoundingSet=")
		if !ok {
			continue
		}
		for _, n := range strings.Fields(v) {
			c, ok := capNumbers[n]
			if !ok {
				t.Fatalf("the unit lists %s, which this test does not know", n)
			}
			mask |= 1 << c
			names = append(names, n)
		}
	}
	if mask == 0 {
		t.Fatal("no CapabilityBoundingSet in the unit")
	}
	return mask, names
}

// TestLoadsWithTheServiceCapabilities: the kernel takes the program from a
// loader that holds exactly the capabilities the service unit grants. The
// other kernel tests run as root with every capability; the packaged
// service has fewer, and without CAP_PERFMON the verifier refused the
// program on every node (the scan lab, Ubuntu 24.04).
// It runs in the real-kernel suite: loads the XDP program as root.
//
//testudo:netns
func TestLoadsWithTheServiceCapabilities(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root to load the program")
	}
	mask, names := serviceCapabilities(t)
	done := make(chan error)
	go func() {
		// Capabilities are a thread's: this thread keeps only the unit's
		// and is never given back to the runtime (it ends with the
		// goroutine).
		runtime.LockOSThread()
		hdr := unix.CapUserHeader{Version: unix.LINUX_CAPABILITY_VERSION_3}
		data := [2]unix.CapUserData{
			{Effective: uint32(mask), Permitted: uint32(mask)},
			{Effective: uint32(mask >> 32), Permitted: uint32(mask >> 32)},
		}
		if err := unix.Capset(&hdr, &data[0]); err != nil {
			done <- err
			return
		}
		coll, err := ebpf.NewCollection(Spec())
		if err == nil {
			coll.Close()
		}
		done <- err
	}()
	if err := <-done; err != nil {
		var ve *ebpf.VerifierError
		if errors.As(err, &ve) && len(ve.Log) > 0 {
			t.Fatalf("with the unit's %v the kernel refuses the program: %s", names, ve.Log[len(ve.Log)-2])
		}
		t.Fatalf("with the unit's %v: %v", names, err)
	}
}
