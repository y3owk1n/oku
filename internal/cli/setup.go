package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/y3owk1n/oku/internal/dirs"
	"github.com/y3owk1n/oku/internal/source"
	"github.com/y3owk1n/oku/internal/status"
)

func newSetupCmd(opts Options) *cobra.Command {
	var system, box, yes bool

	cmd := &cobra.Command{
		Use:   "setup --system | --sandbox",
		Short: "Set up what needs administrator rights once",
		Long: `Set up what needs administrator rights once. No later command needs those
rights.

--system creates a store root that is the same path on every machine. Packages
built from source can embed their store path, so only machines with the same
store root can share them. Your user owns the root.

--sandbox lets oku run builds in its sandbox on Ubuntu, whose AppArmor policy
blocks it. It adds an AppArmor profile for the oku binary alone.`,
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if box {
				return runSetupSandbox(cmd, opts, yes)
			}

			if !system {
				return errors.New(`"oku setup" needs --system or --sandbox`)
			}

			return runSetup(cmd, opts, yes)
		},
	}

	cmd.Flags().BoolVar(&system, "system", false, "create the shared store root")
	cmd.Flags().BoolVar(&box, "sandbox", false, "let oku use its build sandbox on Ubuntu")
	cmd.MarkFlagsMutuallyExclusive("system", "sandbox")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "do not ask for confirmation")

	return cmd
}

// systemRoot is the shared store root for this OS.
func systemRoot(opts Options) string {
	if opts.SystemRoot != "" {
		return opts.SystemRoot
	}

	if runtime.GOOS == "windows" {
		return filepath.Join(dirs.ProgramData(), "oku")
	}

	return "/opt/oku"
}

func runSetup(cmd *cobra.Command, opts Options, yes bool) error {
	e, err := loadEnv()
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	root := systemRoot(opts)

	if e.Root == root {
		fmt.Fprintf(out, "the store root is already %s\n", root)

		return nil
	}

	owner, err := user.Current()
	if err != nil {
		return fmt.Errorf("find the current user: %w", err)
	}

	if err := checkRootOwner(root); err != nil {
		return err
	}

	fmt.Fprintln(out, "this creates, with administrator rights:")
	fmt.Fprintf(out, "  %s  owned by %s\n", root, owner.Username)

	if !yes && !confirm(cmd.InOrStdin(), out, "continue?") {
		return errors.New("setup cancelled, nothing was created")
	}

	if err := elevate(cmd.Context(), opts, createRootArgv(root, owner)); err != nil {
		return fmt.Errorf("create %s: %w", root, err)
	}

	path := filepath.Join(e.Config, source.FileName)

	config, err := source.Read(path)
	if err != nil {
		return err
	}

	config.StoreRoot = root
	if err := config.Write(path); err != nil {
		return err
	}

	finished(out, "the store root is now %s", root)
	hint(out, "run `oku sync` to install your packages there, then `oku gc` to delete the old copies")

	return nil
}

// elevate runs argv with administrator rights. With those rights already, it
// runs argv directly. Otherwise sudo asks for the password on unix, and Windows
// shows its own prompt.
func elevate(ctx context.Context, opts Options, argv []string) error {
	if opts.Elevate != nil {
		return opts.Elevate(ctx, argv)
	}

	defer status.Pause(ctx)()

	command := elevatedCommand(ctx, argv)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr

	if err := command.Run(); err != nil {
		return fmt.Errorf("%s: %w", strings.Join(argv, " "), err)
	}

	return nil
}
