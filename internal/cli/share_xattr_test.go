//go:build darwin || linux

package cli_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestB362AFileWithItsOwnAttributesKeepsItsCopy(t *testing.T) {
	m := newMachine(t)

	for _, name := range []string{"one", "two"} {
		_, err := m.run(t, "", "add", m.blobManifest(t, name))
		must(t, err)
	}

	m.oldCopies(t, "one", "two")

	const attr = "user.oku-test"

	two := m.blobOf(t, "two")
	if err := unix.Setxattr(two, attr, []byte("two"), 0); errors.Is(err, unix.ENOTSUP) {
		t.Skip("the filesystem has no extended attributes")
	} else if err != nil {
		t.Fatal(err)
	}

	out, err := m.run(t, "", "gc")
	must(t, err)

	if strings.Contains(out, "freed") {
		t.Fatalf("gc shares a file that has its own attribute:\n%s", out)
	}

	value := make([]byte, 8)
	if n, err := unix.Getxattr(two, attr, value); err != nil || string(value[:n]) != "two" {
		t.Fatalf("two lost its attribute: %v", err)
	}

	infoOne, err := os.Stat(m.blobOf(t, "one"))
	must(t, err)
	infoTwo, err := os.Stat(two)
	must(t, err)

	if os.SameFile(infoOne, infoTwo) {
		t.Fatal("one and two are the same file, so one has the attribute of two")
	}

	// two shares nothing, and gc must not read it again every time.
	out, err = m.run(t, "", "gc", "--dry-run")
	must(t, err)

	if strings.Contains(out, "would share") {
		t.Fatalf("a second gc reads two again:\n%s", out)
	}
}
