//go:build !windows

package process

import (
	"os/exec"
	"syscall"
)

func SetGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func KillGroup(pgid int, signal syscall.Signal) error {
	return syscall.Kill(pgid, signal)
}

func GroupID(pid int) (int, error) {
	return syscall.Getpgid(pid)
}

func Exists(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}
