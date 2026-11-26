//go:build !windows

package cmdruntime

import (
	"os/exec"
	"syscall"
)

// processTree kills a command together with the processes it started, by
// running it in its own process group.
type processTree struct{ cmd *exec.Cmd }

func newProcessTree(cmd *exec.Cmd) *processTree {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return &processTree{cmd: cmd}
}

func (t *processTree) attach()  {}
func (t *processTree) release() {}

func (t *processTree) kill() error {
	if t.cmd.Process == nil {
		return nil
	}
	// A negative PID signals the whole group the command leads.
	return syscall.Kill(-t.cmd.Process.Pid, syscall.SIGKILL)
}
