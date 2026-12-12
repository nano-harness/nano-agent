//go:build windows

package process

import (
	"bytes"
	"os/exec"
	"strconv"
	"syscall"
)

func SetGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}

func KillGroup(pgid int, signal syscall.Signal) error {
	pid := -pgid
	if pid <= 0 {
		return syscall.EINVAL
	}
	args := []string{"/T", "/PID", strconv.Itoa(pid)}
	if signal == syscall.SIGKILL {
		args = append(args, "/F")
	}
	return exec.Command("taskkill", args...).Run()
}

func GroupID(pid int) (int, error) {
	return 0, syscall.EWINDOWS
}

func Exists(pid int) bool {
	output, err := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid)).Output()
	return err == nil && bytes.Contains(output, []byte(strconv.Itoa(pid)))
}
