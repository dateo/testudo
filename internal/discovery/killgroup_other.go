//go:build !linux

package discovery

import "os/exec"

// killGroup ends the process itself where process groups are not used.
func killGroup(cmd *exec.Cmd) {}
