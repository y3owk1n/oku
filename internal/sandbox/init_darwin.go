package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const (
	// zombie is SZOMB of sys/proc.h, the state of a process that has ended and
	// that its parent has not waited for.
	zombie = 5
	// sweepTime is how long Init tries to end what a command left running.
	sweepTime = 5 * time.Second
)

// initSpec is what the init process reads. Parent is the process id of oku.
type initSpec struct {
	Argv         []string
	Parent       int
	MaxProcesses uint64
}

// Init runs the build command from inside the sandbox and then ends every
// process the command left behind. A process in a session of its own is not in
// the command's process group, and macOS has no list of the processes in a
// sandbox. The profile lets a process signal only its own sandbox, so Init tries
// every process of the machine. Init exits with the command's exit code, and
// returns only when it fails.
func Init() error {
	var spec initSpec
	if err := json.Unmarshal([]byte(os.Getenv(specEnv)), &spec); err != nil {
		return fmt.Errorf("read the sandbox spec: %w", err)
	}

	if err := os.Unsetenv(specEnv); err != nil {
		return err
	}

	// Outside a sandbox sweep would end every process of the user. oku runs as the
	// same user, so only the sandbox can refuse a signal to it.
	if os.Getppid() != spec.Parent || !errors.Is(syscall.Kill(spec.Parent, 0), syscall.EPERM) {
		return errors.New("sandbox-init must be started by oku in the sandbox")
	}

	if spec.MaxProcesses > 0 {
		limit := unix.Rlimit{Cur: spec.MaxProcesses, Max: spec.MaxProcesses}
		if err := unix.Setrlimit(unix.RLIMIT_NPROC, &limit); err != nil {
			return fmt.Errorf("limit the processes: %w", err)
		}
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)

	cmd := exec.Command(spec.Argv[0], spec.Argv[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	if err := cmd.Start(); err != nil {
		return err
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	var err error

	select {
	case err = <-done:
	case <-stop:
		err = errors.New("stopped")
	}

	if err := sweep(); err != nil {
		return err
	}

	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return err
	}

	os.Exit(exitCode(cmd.ProcessState))

	return nil
}

// exitCode is the code a shell gives, which for a signal is 128 plus its number.
func exitCode(state *os.ProcessState) int {
	if status, ok := state.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal())
	}

	return state.ExitCode()
}

// sweep ends every other process in the sandbox. A process can start another
// one while kill reads the list, so sweep repeats kill until it finds none twice
// in a row.
func sweep() error {
	quiet := 0

	for deadline := time.Now().Add(sweepTime); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		found, err := kill()
		if err != nil {
			return fmt.Errorf("list the processes the command left running: %w", err)
		}

		if quiet++; found {
			quiet = 0
		}

		if quiet == 2 {
			return nil
		}
	}

	return errors.New("the command left programs running that oku could not end")
}

// kill sends SIGKILL to every process of the machine, and the sandbox refuses it
// for those outside. found is true when a process was in the sandbox. It is also
// true when a listed process is gone, because that one may have started another.
func kill() (found bool, err error) {
	list, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return false, err
	}

	for _, process := range list {
		// The sandbox allows a signal to any zombie, also to one of the user's.
		pid := int(process.Proc.P_pid)
		if pid <= 1 || pid == os.Getpid() || process.Proc.P_stat == zombie {
			continue
		}

		if err := syscall.Kill(pid, syscall.SIGKILL); err == nil || errors.Is(err, syscall.ESRCH) {
			found = true
		}
	}

	return found, nil
}
