//go:build darwin || linux

package store

import (
	"errors"
	"strings"

	"golang.org/x/sys/unix"
)

// shareable reports whether file has no extended attributes apart from the ones
// the kernel sets.
func shareable(file string) bool {
	buf := make([]byte, 4096)

	n, err := unix.Listxattr(file, buf)
	if errors.Is(err, unix.ERANGE) {
		return false
	}

	if err != nil {
		return errors.Is(err, unix.ENOTSUP)
	}

	for name := range strings.SplitSeq(string(buf[:n]), "\x00") {
		if name != "" && !kernelSets(name) {
			return false
		}
	}

	return true
}

// kernelSets reports whether the kernel sets the extended attribute name.
// Linux sets security. attributes by the file's path. macOS sets
// com.apple.provenance on the files that a tracked app writes, and ignores a
// call that changes or removes it.
func kernelSets(name string) bool {
	return name == "com.apple.provenance" || strings.HasPrefix(name, "security.")
}
