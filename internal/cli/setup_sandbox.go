package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/y3owk1n/oku/internal/sandbox"
)

// appArmorParser loads a profile into the kernel.
const appArmorParser = "/usr/sbin/apparmor_parser"

// runSetupSandbox gives oku the AppArmor profile that its sandbox needs on Ubuntu.
func runSetupSandbox(cmd *cobra.Command, opts Options, yes bool) error {
	out := cmd.OutOrStdout()

	ok, why := sandbox.Available()

	switch {
	case ok:
		fmt.Fprintln(out, "builds from source run in a sandbox already")

		return nil
	case !sandbox.AppArmorBlocks():
		return fmt.Errorf("an AppArmor profile does not help here, because %s", why)
	}

	program, err := os.Executable()
	if err == nil {
		// AppArmor compares the path without links.
		program, err = filepath.EvalSymlinks(program)
	}

	if err != nil {
		return fmt.Errorf("find the oku binary: %w", err)
	}

	text, err := sandbox.AppArmorText(program)
	if err != nil {
		return err
	}

	if _, err := os.Lstat(sandbox.AppArmorProfile); !errors.Is(err, fs.ErrNotExist) && !sandbox.HasAppArmorProfile() {
		return fmt.Errorf("%s exists and oku did not write it, remove it first", sandbox.AppArmorProfile)
	}

	fmt.Fprintln(out, "this creates and loads, with administrator rights:")
	fmt.Fprintf(out, "  %s  lets %s create user namespaces\n", sandbox.AppArmorProfile, program)

	if !yes && !confirm(cmd.InOrStdin(), out, "continue?") {
		return errors.New("setup cancelled, nothing was created")
	}

	if err := writeAppArmorProfile(cmd.Context(), opts, text); err != nil {
		return err
	}

	// AppArmor applies a profile when a program starts, so this process does not
	// have it and a new one checks.
	if said, err := exec.CommandContext(cmd.Context(), program, sandbox.InitCommand, "check").CombinedOutput(); err != nil {
		return fmt.Errorf("the profile is loaded, and the sandbox still does not start: %s", strings.TrimSpace(string(said)))
	}

	finished(out, "builds from source now run in a sandbox")

	return nil
}

func writeAppArmorProfile(ctx context.Context, opts Options, text string) error {
	dir, err := os.MkdirTemp("", "oku-apparmor-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	file := filepath.Join(dir, "oku")
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		return err
	}

	for _, argv := range [][]string{
		{"install", "-m", "0644", "-o", "root", "-g", "root", file, sandbox.AppArmorProfile},
		{appArmorParser, "--replace", sandbox.AppArmorProfile},
	} {
		if err := elevate(ctx, opts, argv); err != nil {
			return fmt.Errorf("create %s: %w", sandbox.AppArmorProfile, err)
		}
	}

	return nil
}

// removeAppArmorProfile unloads and deletes the profile that oku wrote.
func removeAppArmorProfile(ctx context.Context, opts Options) error {
	for _, argv := range [][]string{
		{appArmorParser, "--remove", sandbox.AppArmorProfile},
		{"rm", "-f", sandbox.AppArmorProfile},
	} {
		if err := elevate(ctx, opts, argv); err != nil {
			return fmt.Errorf("remove %s: %w", sandbox.AppArmorProfile, err)
		}
	}

	return nil
}
