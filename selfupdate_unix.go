//go:build !windows

package main

import (
	"os"
	"os/exec"
	goruntime "runtime"
	"strconv"
	"syscall"
	"time"
)

// relaunchAfterExit starts the app at path once this process has quit.
func relaunchAfterExit(path string) error {
	if goruntime.GOOS != "darwin" {
		return exec.ErrNotFound
	}
	pid := strconv.Itoa(os.Getpid())
	cmd := exec.Command("/bin/sh", "-c", `i=0; while kill -0 "$1" 2>/dev/null && [ $i -lt 300 ]; do sleep 0.1; i=$((i+1)); done; open "$0"`, path, pid)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd.Start()
}

// cpuTime is the processor time this process has used so far.
func cpuTime() time.Duration {
	var ru syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &ru) != nil {
		return 0
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}
