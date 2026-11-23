package discovery

import (
	"os/exec"
	"syscall"
)

// killGroup makes cmd the leader of its own process group and ends the
// whole group when its context ends, so nothing it started lives on.
func killGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
