package sandbox_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/y3owk1n/oku/internal/sandbox"
)

// The test binary runs itself in the sandbox to read a key, since few hosts have
// the keyctl program.
func init() {
	id, err := strconv.Atoi(os.Getenv("OKU_SANDBOX_TEST_KEY"))
	if err != nil {
		return
	}

	value := make([]byte, 64)

	n, err := unix.KeyctlBuffer(unix.KEYCTL_READ, id, value, 0)
	if err == nil {
		fmt.Printf("key=%s\n", value[:n])
	}

	os.Exit(0)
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

func TestB637BuildCommandCannotReadSharedMemoryOrKeysOfTheUser(t *testing.T) {
	needSandbox(t)

	id, err := unix.SysvShmGet(unix.IPC_PRIVATE, 4096, unix.IPC_CREAT|0o600)
	must(t, err)
	t.Cleanup(func() { _, _ = unix.SysvShmCtl(id, unix.IPC_RMID, nil) })

	// A keyring belongs to a thread, and the command inherits the one of the
	// thread that starts it.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	probe := "tail -n +2 /proc/sysvipc/shm"
	dir := t.TempDir()

	if _, err := unix.KeyctlInt(unix.KEYCTL_JOIN_SESSION_KEYRING, 0, 0, 0, 0); err == nil {
		key, err := unix.AddKey("user", "oku-test-key", []byte("hunter2"), unix.KEY_SPEC_SESSION_KEYRING)
		must(t, err)

		self, err := os.Executable()
		must(t, err)
		data, err := os.ReadFile(self)
		must(t, err)
		must(t, os.WriteFile(filepath.Join(dir, "reader"), data, 0o755))

		probe += fmt.Sprintf("; OKU_SANDBOX_TEST_KEY=%d ./reader", key)
	}

	if out, err := run(dir, probe); err != nil || strings.TrimSpace(out) != "" {
		t.Fatalf("a build command reached what the user's processes share: %v\n%s", err, out)
	}
}

// socketProbe prints the name of each kind of socket it can open.
const socketProbe = `package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

func main() {
	socket := map[string]uintptr{"386": 359, "amd64": 41, "arm64": 198}[runtime.GOARCH]
	for _, kind := range []struct {
		name         string
		family, kind uintptr
	}{{"unix", 1, 1}, {"inet", 2, 1}, {"inet6", 10, 1}, {"netlink", 16, 3}, {"alg", 38, 5}, {"vsock", 40, 1}} {
		if _, _, errno := syscall.RawSyscall(socket, kind.family, kind.kind, 0); errno == 0 {
			fmt.Println(kind.name)
		}
	}
	var params [120]byte
	if _, _, errno := syscall.RawSyscall(425, 1, uintptr(unsafe.Pointer(&params)), 0); errno == 0 {
		fmt.Println("io_uring")
	}
	if runtime.GOARCH == "386" {
		if _, err := syscall.Socket(40, 1, 0); err == nil {
			fmt.Println("vsock through socketcall")
		}
	}
}
`

func TestB640BuildCommandOpensOnlyUnixIPAndNetlinkSockets(t *testing.T) {
	needSandbox(t)

	arches := []string{runtime.GOARCH}
	if runtime.GOARCH == "amd64" {
		arches = append(arches, "386")
	}

	for _, arch := range arches {
		t.Run(arch, func(t *testing.T) {
			dir := t.TempDir()
			probe := filepath.Join(dir, "probe")
			must(t, os.WriteFile(probe+".go", []byte(socketProbe), 0o644))

			build := exec.Command("go", "build", "-o", probe, probe+".go")
			build.Env = append(os.Environ(), "GOARCH="+arch, "CGO_ENABLED=0")

			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("build the probe: %v\n%s", err, out)
			}

			outside, err := exec.Command(probe).Output()
			if err != nil && os.Getenv("OKU_TEST_REQUIRE_SANDBOX") == "" {
				t.Skipf("this host does not run %s programs: %v", arch, err)
			}
			must(t, err)

			var want []string

			for _, kind := range strings.Fields(string(outside)) {
				if slices.Contains([]string{"unix", "inet", "inet6", "netlink"}, kind) {
					want = append(want, kind)
				}
			}

			out, err := run(dir, "./probe")
			if err != nil || !slices.Equal(strings.Fields(out), want) {
				t.Fatalf("a build command opens %q, want %q: %v", strings.Fields(out), want, err)
			}
		})
	}
}

func TestB638BuildCommandHasOnlyDevicesOfItsOwn(t *testing.T) {
	needSandbox(t)

	out, err := run(t.TempDir(), `ls /dev`)
	if want := "fd full null ptmx pts random shm stderr stdin stdout tty urandom zero"; err != nil ||
		strings.Join(strings.Fields(out), " ") != want {
		t.Fatalf("a build command has the devices %q, want %q: %v", strings.Fields(out), want, err)
	}

	out, err = run(t.TempDir(), `set -e
echo gone > /dev/null
test "$(head -c 4 /dev/zero | wc -c)" -eq 4
test "$(head -c 4 /dev/urandom | wc -c)" -eq 4
test "$(echo piped | cat /dev/stdin)" = piped
echo shared > /dev/shm/file
echo error > /dev/stderr
if command -v script >/dev/null; then script -qec 'test -t 0 && echo terminal' /dev/null; else echo terminal; fi
if touch /dev/new 2>/dev/null; then echo writable; fi`)
	if err != nil || !strings.Contains(out, "terminal") || strings.Contains(out, "writable") {
		t.Fatalf("the devices of a build command do not work: %v\n%s", err, out)
	}
}
