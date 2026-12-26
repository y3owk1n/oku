package sandbox_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

const token = "OKU_SANDBOX_TEST_TOKEN=hunter2"

// The test binary runs itself as the process to read, which waits on its
// standard input, and in the sandbox as the reader, since the sandbox refuses to
// run ps.
func init() {
	if os.Getenv("OKU_SANDBOX_TEST_WAIT") != "" {
		_, _ = os.Stdin.Read(make([]byte, 1))
		os.Exit(0)
	}

	pid, err := strconv.Atoi(os.Getenv("OKU_SANDBOX_TEST_READ"))
	if err != nil {
		return
	}

	data, err := unix.SysctlRaw("kern.procargs2", pid)
	fmt.Printf("token=%t err=%v\n", bytes.Contains(data, []byte(token)), err)
	os.Exit(0)
}

func TestB635BuildCommandCannotReadTheEnvironmentOfAUsersProcess(t *testing.T) {
	self, err := os.Executable()
	must(t, err)

	data, err := os.ReadFile(self)
	must(t, err)

	dir := t.TempDir()
	reader := filepath.Join(dir, "reader")
	must(t, os.WriteFile(reader, data, 0o755))

	// macOS hides the environment of its own programs, such as sleep.
	other := exec.Command(reader)
	other.Env = append(os.Environ(), token, "OKU_SANDBOX_TEST_WAIT=1")

	stdin, err := other.StdinPipe()
	must(t, err)
	must(t, other.Start())
	t.Cleanup(func() {
		_ = stdin.Close()
		_ = other.Wait()
	})

	read := fmt.Sprintf("OKU_SANDBOX_TEST_READ=%d ./reader", other.Process.Pid)

	outside := exec.Command("sh", "-c", read)
	outside.Dir = dir

	if out, err := outside.CombinedOutput(); err != nil || !strings.Contains(string(out), "token=true") {
		t.Fatalf("the environment is not readable outside the sandbox either: %v\n%s", err, out)
	}

	if out, err := run(dir, read); err != nil || !strings.Contains(out, "token=false") {
		t.Fatalf("a build command read the environment of another process: %v\n%s", err, out)
	}

	// The kernel refuses the read while sleep starts.
	out, err := run(dir, `sleep 30 & pid=$!
for try in 1 2 3 4 5 6 7 8 9 10; do
	OKU_SANDBOX_TEST_READ=$pid ./reader | grep "err=<nil>" && break
	sleep 0.2
done
kill $pid`)
	if err != nil || !strings.Contains(out, "err=<nil>") {
		t.Fatalf("a build command cannot look at its own process: %v\n%s", err, out)
	}
}

func TestB636BuildCommandCannotSearchFilesWithSpotlight(t *testing.T) {
	search := []string{"/usr/bin/mdfind", "-count", "-onlyin", "/System/Applications", "kMDItemKind == '*'"}

	out, err := exec.Command(search[0], search[1:]...).Output()
	if err != nil || strings.TrimSpace(string(out)) == "0" {
		t.Skipf("Spotlight finds nothing here: %v %s", err, out)
	}

	got, _ := run(t.TempDir(), `/usr/bin/mdfind -count -onlyin /System/Applications "kMDItemKind == '*'" 2>/dev/null || true`)
	if got = strings.TrimSpace(got); got != "" && got != "0" {
		t.Fatalf("a build command found %s files with Spotlight", got)
	}
}
