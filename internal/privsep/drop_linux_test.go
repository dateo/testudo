//go:build linux

package privsep

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

// TestDropPrivilegesSubprocess runs the irreversible drop/seccomp sequence in a
// re-exec'd child (it can't run in-process without hobbling the test runner)
// and asserts the observable result on every thread of the process:
// NO_NEW_PRIVS set, no effective, permitted or bounding caps, the seccomp
// filter installed, and a blocked syscall (ptrace) refused with EPERM.
// Capabilities, NO_NEW_PRIVS and a seccomp filter set with prctl belong to
// one thread; the Go runtime runs code on any of its threads. Found in the
// scan lab: 11 of the engine's 15 threads still held every capability.
func TestDropPrivilegesSubprocess(t *testing.T) {
	if os.Getenv("PRIVSEP_DROP_CHILD") == "1" {
		runDropChild() // exits the process
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestDropPrivilegesSubprocess", "-test.v")
	cmd.Env = append(os.Environ(), "PRIVSEP_DROP_CHILD=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("drop child failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "DROP-OK") {
		t.Fatalf("drop child did not confirm success:\n%s", out)
	}
}

func runDropChild() {
	fail := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, "DROP-FAIL: "+format+"\n", a...)
		os.Exit(2)
	}

	// The bounding set can only be emptied with CAP_SETPCAP (as root).
	start, _ := EffectiveCaps()
	setpcap := start&(1<<8) != 0
	// Threads that exist before the drop, as the engine's do.
	hold := make(chan struct{})
	ready := make(chan struct{})
	for i := 0; i < 4; i++ {
		go func() {
			runtime.LockOSThread()
			ready <- struct{}{}
			<-hold
		}()
		<-ready
	}
	if err := DropPrivileges(); err != nil {
		fail("DropPrivileges: %v", err)
	}
	for _, t := range threadStatus(fail) {
		for _, f := range []string{"CapEff", "CapPrm", "CapBnd"} {
			if f == "CapBnd" && !setpcap {
				continue
			}
			if strings.Trim(t[f], "0") != "" {
				fail("thread %s: %s=%s after the drop (want 0)", t["Pid"], f, t[f])
			}
		}
		if t["NoNewPrivs"] != "1" {
			fail("thread %s: NoNewPrivs=%s after the drop", t["Pid"], t["NoNewPrivs"])
		}
	}
	if nnp, err := NoNewPrivs(); err != nil || !nnp {
		fail("NoNewPrivs=%v err=%v", nnp, err)
	}
	if caps, err := EffectiveCaps(); err != nil || caps != 0 {
		fail("EffectiveCaps=%#x err=%v (want 0)", caps, err)
	}
	if err := InstallSeccomp(); err != nil {
		fail("InstallSeccomp: %v", err)
	}
	for _, t := range threadStatus(fail) {
		if t["Seccomp"] != "2" {
			fail("thread %s: Seccomp=%s (want 2, filtered)", t["Pid"], t["Seccomp"])
		}
	}
	// ptrace is on the denylist. PTRACE_TRACEME (request 0) normally succeeds
	// for an unprivileged process; under our filter it must fail with EPERM.
	_, _, errno := syscall.Syscall(syscall.SYS_PTRACE, 0 /*PTRACE_TRACEME*/, 0, 0)
	if errno != syscall.EPERM {
		fail("ptrace after seccomp errno=%v (want EPERM)", errno)
	}
	close(hold)
	fmt.Fprintln(os.Stdout, "DROP-OK")
	os.Exit(0)
}

// threadStatus reads /proc/self/task/<tid>/status of every thread.
func threadStatus(fail func(string, ...any)) []map[string]string {
	tasks, err := filepath.Glob("/proc/self/task/*/status")
	if err != nil || len(tasks) < 2 {
		fail("threads: %v %v", tasks, err)
	}
	var out []map[string]string
	for _, p := range tasks {
		f, err := os.Open(p)
		if err != nil {
			continue // the thread ended
		}
		m := map[string]string{}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if k, v, ok := strings.Cut(sc.Text(), ":"); ok {
				m[k] = strings.TrimSpace(v)
			}
		}
		f.Close()
		out = append(out, m)
	}
	return out
}
