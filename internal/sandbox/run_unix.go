//go:build unix

package sandbox

import (
	"errors"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// specEnv carries the command to InitCommand.
const specEnv = "OKU_SANDBOX_SPEC"

// detach starts cmd in a session of its own. A session has no controlling
// terminal, so the command cannot open /dev/tty, read what the user types, or
// push input into the user's shell. Cancelling the context stops the command
// with its children, such as the jobs of make.
func detach(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}

	cmd.SysProcAttr.Setsid = true
	cmd.Cancel = func() error { return stop(cmd) }
}

// stopTime is how long a stopped command has to end.
const stopTime = 10 * time.Second

// stop ends cmd and its children. On macOS only the init process inside the
// sandbox can find a child in a session of its own, so it gets SIGTERM and ends
// them. Everything else gets SIGKILL.
func stop(cmd *exec.Cmd) error {
	if runtime.GOOS == "darwin" && cmd.Args[len(cmd.Args)-1] == InitCommand {
		return syscall.Kill(cmd.Process.Pid, syscall.SIGTERM)
	}

	return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}

// maxProcesses is the process limit of a build, three quarters of the user's.
// The user can then still start a program to stop a build that forks without
// end. It is 0 when the user has no limit.
func maxProcesses() uint64 {
	var limit unix.Rlimit
	if err := unix.Getrlimit(unix.RLIMIT_NPROC, &limit); err != nil || limit.Cur > math.MaxInt64/2 {
		return 0
	}

	return uint64(limit.Cur) / 4 * 3
}

// Run runs cmd from Command and waits for it. The terminal's interrupt no
// longer reaches a command in its own session, so on SIGINT, SIGTERM or SIGHUP
// Run stops the command and fails, and oku stops as after any failed build.
// When the command ends, Run kills what it left running in its session. The
// sandbox ends the processes that left the session.
func Run(cmd *exec.Cmd) error {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)

	if err := cmd.Start(); err != nil {
		return err
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case err := <-done:
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)

		return err
	case sig := <-signals:
		_ = stop(cmd)

		late := time.AfterFunc(stopTime, func() { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) })
		defer late.Stop()

		<-done //nolint:errcheck

		return errors.New("stopped by " + sig.String())
	}
}
