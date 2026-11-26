//go:build windows

package cmdruntime

import (
	"os/exec"
	"unsafe"

	"golang.org/x/sys/windows"
)

// processTree kills a command together with the processes it started, by
// placing it in a job object that terminates all members when killed or
// closed. Children spawned before attach (a few instructions after start)
// escape the job; that window is accepted.
type processTree struct {
	cmd *exec.Cmd
	job windows.Handle
}

func newProcessTree(cmd *exec.Cmd) *processTree { return &processTree{cmd: cmd} }

func (t *processTree) attach() {
	if t.cmd.Process == nil {
		return
	}
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE},
	}
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		_ = windows.CloseHandle(job) // the job is unusable; fall back to killing the process
		return
	}
	proc, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(t.cmd.Process.Pid))
	if err != nil {
		_ = windows.CloseHandle(job) // the job is unusable; fall back to killing the process
		return
	}
	defer windows.CloseHandle(proc)
	if err := windows.AssignProcessToJobObject(job, proc); err != nil {
		_ = windows.CloseHandle(job) // the job is unusable; fall back to killing the process
		return
	}
	t.job = job
}

func (t *processTree) release() {
	if t.job != 0 {
		_ = windows.CloseHandle(t.job) // KILL_ON_JOB_CLOSE ends any leftover members
		t.job = 0
	}
}

func (t *processTree) kill() error {
	if t.job != 0 {
		return windows.TerminateJobObject(t.job, 1)
	}
	if t.cmd.Process != nil {
		return t.cmd.Process.Kill()
	}
	return nil
}
