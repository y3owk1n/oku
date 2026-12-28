package settings

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Registry is the registry of the current user, through reg.exe.
type Registry struct{}

func reg(args ...string) (string, error) {
	out, err := exec.Command(regPath(), args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("reg %s: %w: %s", args[0], err, bytes.TrimSpace(out))
	}

	return string(out), nil
}

func (Registry) Unavailable() string { return "" }

func (Registry) Encode(value any) (string, error) { return EncodeRegistry(value) }

// Same compares the texts, because RegistryFragment gives the form that
// EncodeRegistry does.
func (Registry) Same(want, have string) bool { return want == have }

// Read asks Windows itself, since reg.exe prints text in the code page of the
// console and loses the characters that are not in it.
func (Registry) Read(key string, names ...string) (map[string]string, error) {
	found := map[string]string{}
	_, path, _ := strings.Cut(key, `\`)

	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return found, nil
	}

	if err != nil {
		return nil, fmt.Errorf("open the registry key %s: %w", key, err)
	}
	defer func() { _ = k.Close() }()

	for _, name := range names {
		size, _, err := k.GetValue(name, nil)
		if errors.Is(err, registry.ErrNotExist) {
			continue
		}

		data := make([]byte, size)

		var kind uint32
		if err == nil {
			size, kind, err = k.GetValue(name, data)
		}

		if err != nil {
			return nil, fmt.Errorf("read the registry value %s %s: %w", key, name, err)
		}

		found[name] = RegistryFragment(kind, data[:size])
	}

	return found, nil
}

func (Registry) Write(key, name, fragment string) error {
	kind, data, _ := strings.Cut(fragment, ":")

	_, err := reg("add", key, "/v", name, "/t", kind, "/d", data, "/f")

	return err
}

func (r Registry) Delete(key, name string) error {
	if have, err := r.Read(key, name); err != nil || len(have) == 0 {
		return err
	}

	_, err := reg("delete", key, "/v", name, "/f")

	return err
}

// Applied does nothing. A program reads the registry when it needs a value.
func (Registry) Applied([]string) {}

// OS returns the settings mechanism of this OS.
func OS() (Store, string) { return Registry{}, "registry" }

// regPath is reg.exe of the system directory, so a reg.exe on PATH does not
// run in its place.
func regPath() string {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return "reg"
	}

	return filepath.Join(dir, "reg.exe")
}
