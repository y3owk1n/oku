//go:build unix

package sandbox_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/y3owk1n/oku/internal/sandbox"
)

// run starts sh -c script through the sandbox, as a build step does.
func run(dir, script string) (string, error) {
	cmd, _ := sandbox.Command(context.Background(), sandbox.Spec{
		Argv:     []string{"sh", "-c", script},
		Dir:      dir,
		Env:      []string{"PATH=/usr/bin:/bin"},
		Writable: []string{dir},
	})

	var out strings.Builder

	cmd.Stdout, cmd.Stderr = &out, &out
	err := sandbox.Run(cmd)

	return out.String(), err
}

// needSandbox skips the test on a host that cannot sandbox. In CI the variable is
// set and the test fails instead.
func needSandbox(t *testing.T) {
	t.Helper()

	if ok, why := sandbox.Available(); !ok {
		if os.Getenv("OKU_TEST_REQUIRE_SANDBOX") != "" {
			t.Fatal("no sandbox on this host: " + why)
		}

		t.Skip("no sandbox on this host: " + why)
	}
}

// The test binary runs itself again as the child of each test, with the
// variable naming what the child does. The sandbox also runs the current
// binary as "oku sandbox-init", and in a test that binary is this one.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == sandbox.InitCommand {
		if err := sandbox.Init(); err != nil {
			fmt.Fprintln(os.Stderr, "oku:", err)
			os.Exit(1)
		}
	}

	switch os.Getenv("OKU_SANDBOX_TEST_CHILD") {
	case "tty":
		// script gave this process a terminal. A build started from it must not
		// be able to open it.
		if f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err != nil {
			fmt.Print("child has no terminal: ", err)
			os.Exit(0)
		} else {
			f.Close()
		}

		out, _ := run(os.Getenv("OKU_SANDBOX_TEST_DIR"),
			`(: </dev/tty) 2>/dev/null && echo tty=open || echo tty=closed`)
		fmt.Print(out)
		os.Exit(0)
	case "interrupt":
		out, err := run(os.Getenv("OKU_SANDBOX_TEST_DIR"), os.Getenv("OKU_SANDBOX_TEST_SCRIPT"))
		if err != nil {
			fmt.Print(out, err)
			os.Exit(1)
		}

		os.Exit(0)
	}

	os.Exit(m.Run())
}

func TestB405BuildCommandCannotOpenTheTerminal(t *testing.T) {
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("needs script to give the child a terminal")
	}

	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("script", "-q", "/dev/null", self)
	if runtime.GOOS == "linux" {
		cmd = exec.Command("script", "-qec", self, "/dev/null")
	}

	cmd.Env = append(os.Environ(), "OKU_SANDBOX_TEST_CHILD=tty", "OKU_SANDBOX_TEST_DIR="+t.TempDir())

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("script: %v\n%s", err, out)
	}

	if strings.Contains(string(out), "child has no terminal") {
		t.Skipf("script gave the child no terminal:\n%s", out)
	}

	if !strings.Contains(string(out), "tty=closed") {
		t.Fatalf("a build command opened the terminal oku runs in:\n%s", out)
	}
}

// beat writes a counter to the file beat while it runs. In a pid namespace its
// pid is not a pid of the host, so a test watches the counter.
const beat = `sh -c 'i=0; while :; do i=$((i+1)); echo $i > beat; sleep 0.05; done'`

// detachedBeat runs beat in a session of its own, as a daemon does.
const detachedBeat = `perl -e 'use POSIX; POSIX::setsid(); exec @ARGV' ` + beat + ` </dev/null >/dev/null 2>&1 &`

// beatEnds fails when the counter in dir still grows.
func beatEnds(t *testing.T, dir string) {
	t.Helper()

	last, err := os.ReadFile(filepath.Join(dir, "beat"))
	must(t, err)

	time.Sleep(500 * time.Millisecond)

	if again, _ := os.ReadFile(filepath.Join(dir, "beat")); string(again) != string(last) {
		t.Fatal("a process of the build still runs")
	}
}

func TestB405InterruptStopsTheBuildWithItsChildren(t *testing.T) {
	interrupt(t, beat+" & wait")
}

func TestB650NoProcessOfABuildCommandOutlivesIt(t *testing.T) {
	needSandbox(t)

	t.Run("ended", func(t *testing.T) {
		dir := t.TempDir()
		if out, err := run(dir, detachedBeat+` while ! test -s beat; do sleep 0.05; done`); err != nil {
			t.Fatalf("the build failed: %v\n%s", err, out)
		}

		beatEnds(t, dir)
	})

	t.Run("interrupted", func(t *testing.T) { interrupt(t, detachedBeat+" sleep 60") })
}

// interrupt sends SIGINT to a process that runs script as a build, once script
// writes the counter.
func interrupt(t *testing.T, script string) {
	t.Helper()

	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	cmd := exec.Command(self)
	cmd.Env = append(os.Environ(), "OKU_SANDBOX_TEST_CHILD=interrupt", "OKU_SANDBOX_TEST_DIR="+dir,
		"OKU_SANDBOX_TEST_SCRIPT="+script)

	var out strings.Builder

	cmd.Stdout = &out

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	// A beat shows that the child runs. The test sends the interrupt only then,
	// because it reads the beat afterwards.
	for deadline := time.Now().Add(10 * time.Second); !exists(filepath.Join(dir, "beat")); {
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("the build did not start its child within 10 seconds:\n%s", out.String())
		}

		time.Sleep(20 * time.Millisecond)
	}

	must(t, cmd.Process.Signal(syscall.SIGINT))

	interrupted := time.Now()

	if err := cmd.Wait(); err == nil || !strings.Contains(out.String(), "stopped by interrupt") {
		t.Fatalf("the build should fail as stopped by the interrupt, got %v:\n%s", err, out.String())
	}

	if waited := time.Since(interrupted); waited > 5*time.Second {
		t.Fatalf("the build took %s to stop after the interrupt", waited)
	}

	beatEnds(t, dir)
}

func TestB589BuildCommandMovesFilesBetweenDirectories(t *testing.T) {
	out, err := run(t.TempDir(), `set -e
mkdir -p a/sub b
echo hi > a/f
mv a/f b/f
mv a/sub b/sub
ln b/f a/link`)
	if err != nil {
		t.Fatalf("a build command could not move a file to another directory: %v\n%s", err, out)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

func TestB646BuildCommandLeavesTheUserProcessesAndMemory(t *testing.T) {
	needSandbox(t)

	var limit unix.Rlimit
	must(t, unix.Getrlimit(unix.RLIMIT_NPROC, &limit))

	script, want := "ulimit -u", fmt.Sprint(limit.Cur/4*3)
	if runtime.GOOS == "linux" {
		script = `awk '/Max processes/ {print $3, $4}' /proc/self/limits; cat /proc/self/oom_score_adj`
		want += " " + want + "\n1000"
	}

	out, err := run(t.TempDir(), script)
	if err != nil || strings.TrimSpace(out) != want {
		t.Fatalf("a build command has the limits %q, want %q: %v", out, want, err)
	}
}

func must(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}
