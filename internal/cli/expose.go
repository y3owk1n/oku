package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/y3owk1n/oku/internal/expose"
	"github.com/y3owk1n/oku/internal/manifest"
	"github.com/y3owk1n/oku/internal/profile"
	"github.com/y3owk1n/oku/internal/service"
	"github.com/y3owk1n/oku/internal/store"
	"github.com/y3owk1n/oku/internal/tempdir"
)

const (
	systemFlag  = "system"
	systemUsage = "apply system-scope apps, fonts and services, which needs administrator rights"
	// systemApply is the hidden command that oku runs as root for one item.
	systemApply = "system-apply"
)

// userDirs returns where this OS reads per-user apps and fonts from.
func (e env) userDirs() (expose.Dirs, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return expose.Dirs{}, err
	}

	// e.data is "<XDG data home>/oku".
	return expose.UserDirs(home, filepath.Dir(e.data)), nil
}

func systemDirs(opts Options) expose.Dirs {
	if opts.SystemDirs != nil {
		return *opts.SystemDirs
	}

	return expose.SystemDirs()
}

// wantedItems lists the apps, fonts and services of pkgs and the files of a
// generation, with the definitions of the services by name.
func (e env) wantedItems(
	opts Options,
	pkgs []profile.Package,
	files []profile.File,
	wantedSettings []profile.Setting,
) ([]expose.Item, map[string]service.Definition, error) {
	dirs, err := e.userDirs()
	if err != nil {
		return nil, nil, err
	}

	var wanted []expose.Item

	for _, pkg := range pkgs {
		meta, err := store.ReadMeta(pkg.StorePath)
		if err != nil {
			continue
		}

		into := dirs
		if pkg.System {
			into = systemDirs(opts)
		}

		wanted = append(
			wanted,
			expose.Wanted(pkg.Name, pkg.StorePath, meta.Launchers, into, pkg.System)...,
		)
	}

	for _, f := range files {
		if len(f.Secrets) > 0 {
			wanted = append(wanted, expose.Item{
				Kind: "secret", Source: e.secretPath(f), Target: f.Target, Hash: f.Hash,
				Dir: parentMode(f),
			})

			continue
		}

		source := f.Link
		if source == "" {
			source = e.globalProfile().ContentPath(f)
		}

		item := expose.Item{Kind: "file", Source: source, Target: f.Target, Dir: parentMode(f)}

		// Windows gets a copy of a file, which oku recognizes by its hash, and a
		// junction for a directory.
		if runtime.GOOS == "windows" {
			item.Hash = f.Hash
		}

		wanted = append(wanted, item)
	}

	for _, s := range wantedSettings {
		wanted = append(wanted, expose.Item{
			Kind: "setting", Domain: s.Domain, Key: s.Key, Source: s.Value,
			Target: settingName(s),
		})
	}

	services, defs, err := e.serviceItems(opts, pkgs)

	return append(wanted, services...), defs, err
}

// exposePlan is what a change exposes, decided before the first change.
type exposePlan struct {
	wanted []expose.Item
	defs   map[string]service.Definition
	// secrets is the decrypted content of the files that use secrets, by target.
	// It exists in memory only.
	secrets map[string]sealed
	// elevated reports that the user agreed to change system scope.
	elevated bool
	// rewritten are the targets whose content the change gives other bytes. Such
	// a file changes through "current" and not through the ledger.
	rewritten []string
	// drifted are the settings of the ledger that changed outside oku, with the
	// value each one has now as its Prior.
	drifted []expose.Item
}

// repairs are the settings of drifted that the change writes again. One that
// leaves the list or gets another value changes through the ledger.
func (p exposePlan) repairs() []expose.Item {
	return slices.DeleteFunc(slices.Clone(p.drifted), func(item expose.Item) bool {
		return !expose.Holds(p.wanted, item)
	})
}

// planExposed decides which apps, fonts and services the global profile exposes
// when it holds pkgs, and checks that no target belongs to someone else. It
// changes nothing. Project profiles expose nothing, because an app or a font is
// visible to the whole user account, not to one directory.
//
// Items in system scope change only with system set, after oku has listed them
// and the user has agreed, or with yes. Otherwise oku leaves them as they are
// and says so.
func (e env) planExposed(
	cmd *cobra.Command,
	opts Options,
	pkgs []profile.Package,
	files []profile.File,
	wantedSettings []profile.Setting,
	system, yes bool,
) (exposePlan, error) {
	notice := cmd.ErrOrStderr()

	wanted, defs, err := e.wantedItems(opts, pkgs, files, wantedSettings)
	if err != nil {
		return exposePlan{}, err
	}

	if reason := e.skippedServices(opts, pkgs); reason != "" && e.Project == "" {
		warn(notice, "services are skipped, because %s", reason)
	}

	if e.Project != "" {
		if len(wanted) > 0 {
			warn(notice, "apps, fonts and services are only set up from the global list, not from a project")
		}

		return exposePlan{}, nil
	}

	ledger, err := expose.ReadLedger(e.data)
	if err != nil {
		return exposePlan{}, err
	}

	if edited := append(ledger.Edited(wanted), e.editedContent()...); len(edited) > 0 {
		return exposePlan{}, fmt.Errorf(
			"%s changed since oku wrote it, and a sync would overwrite it\n"+
				"move the change into its source or into oku.toml, then delete the file",
			strings.Join(edited, ", "),
		)
	}

	if pending := pendingSystem(ledger.Items, wanted); len(pending) > 0 {
		if system {
			if err := checkExtensions(opts, ledger.Leaving(wanted)); err != nil {
				return exposePlan{}, err
			}

			fmt.Fprintln(notice, "this changes, with administrator rights:")
		} else {
			warn(notice, "left unchanged, because system scope needs administrator rights:")
		}

		printf(notice, "%s", strings.Join(pending, ""))

		if system && !yes {
			system = confirm(cmd.InOrStdin(), notice, "continue?")
		}

		if !system {
			hint(notice, "run `oku sync --system` to apply them")

			wanted = keepSystem(ledger.Items, wanted)
		}
	} else {
		system = false
	}

	leaving := expose.Minus(ledger.Items, wanted)
	if err := checkMerges(expose.Minus(wanted, ledger.Items), leaving); err != nil {
		return exposePlan{}, err
	}

	return exposePlan{wanted: wanted, defs: defs, elevated: system}, ledger.Check(wanted, mergeClears)
}

// placeExposed makes the apps, fonts and services on this machine match plan.
func (e env) placeExposed(cmd *cobra.Command, opts Options, plan exposePlan) error {
	if e.Project != "" {
		return nil
	}

	notice := cmd.ErrOrStderr()

	ledger, err := expose.ReadLedger(e.data)
	if err != nil {
		return err
	}

	before, replaced := slices.Clone(ledger.Items), ledger.Replaced()

	handlers, err := e.handlers(cmd.Context(), opts, plan.defs, plan.secrets)
	if err != nil {
		return err
	}

	if err := ledger.Sync(plan.wanted, handlers); err != nil {
		return err
	}

	repairs := plan.repairs()

	if err := repairSettings(settingStores(opts), repairs); err != nil {
		return err
	}

	tellSettings(opts, before, ledger.Items, repairs)

	for _, item := range repairs {
		finished(notice, "set %s again, because it changed outside oku", item.Target)
	}

	tellExposed(
		notice, before, ledger.Items, plan.rewritten,
		e.waiting(cmd.Context(), opts, plan, before), replaced,
	)

	return nil
}

// waiting returns the names of the services that this sync enabled and that
// wait for the graphical session to start them.
func (e env) waiting(ctx context.Context, opts Options, plan exposePlan, before []expose.Item) []string {
	manager, err := e.services(opts)
	if err != nil {
		return nil
	}

	var names []string

	for _, item := range plan.wanted {
		if item.Kind != "service" || !item.Enabled || item.System || slices.Contains(before, item) ||
			!plan.defs[item.Name].Interactive {
			continue
		}

		if status, err := manager.Status(ctx, plan.defs[item.Name]); err == nil && status.Waiting {
			names = append(names, item.Name)
		}
	}

	return names
}

// tellExposed prints one line for each item that the change placed, changed
// or removed. An item of the same kind and target on both sides with another
// source, such as a setting with a new value, is a change. replaced are the
// targets where the user put a file of their own, which oku leaves.
func tellExposed(
	notice io.Writer, before, after []expose.Item, rewritten, waiting, replaced []string,
) {
	done := func(format string, args ...any) { finished(notice, format, args...) }
	gone := func(format string, args ...any) { removed(notice, format, args...) }

	same := func(items []expose.Item, item expose.Item) bool {
		return slices.ContainsFunc(items, func(other expose.Item) bool {
			return other.Kind == item.Kind && other.Target == item.Target
		})
	}

	for _, item := range before {
		if slices.Contains(after, item) || same(after, item) {
			continue
		}

		switch {
		case item.Kind == "secret":
			gone("removed the secret %s", item.Target)
		case item.Kind == "setting" && item.HadPrior:
			done("restored %s", item.Target)
		case item.Kind == "setting":
			gone("unset %s", item.Target)
		case item.Kind == "file" && slices.Contains(replaced, item.Target):
			done("left %s, because you replaced it with your own", item.Target)
		case item.Kind == "file":
			gone("removed %s", item.Target)
		case item.Kind != "service":
			gone("removed the %s %s", item.Kind, item.Target)
		default:
			gone("service %s is removed", item.Name)
		}
	}

	for _, target := range rewritten {
		done("changed %s", target)
	}

	for _, item := range after {
		// An item that changed, such as a service that was just enabled, is new too.
		if slices.Contains(before, item) {
			continue
		}

		changed := same(before, item)

		switch {
		case item.Kind == "secret" && changed:
			done("changed the secret %s", item.Target)
		case item.Kind == "secret":
			done("wrote the secret %s", item.Target)
		case item.Kind == "setting" && changed:
			done("changed %s", item.Target)
		case item.Kind == "setting":
			done("set %s", item.Target)
		case item.Kind == "file" && changed:
			done("changed %s", item.Target)
		case item.Kind == "file":
			done("wrote %s", item.Target)
		case item.Kind != "service":
			done("exposed %s %s", item.Kind, item.Target)
		case item.Enabled && item.System && item.User == "":
			done("service %s is running as root and starts at boot", item.Name)
		case item.Enabled && item.System:
			done("service %s is running as %s and starts at boot", item.Name, item.User)
		case item.Enabled && slices.Contains(waiting, item.Name):
			done("service %s starts with the graphical session, which has not started", item.Name)
		case item.Enabled:
			done("service %s is running and starts at login", item.Name)
		default:
			done("service %s is installed and stopped", item.Name)
		}
	}
}

// editedContent returns the target of each file with content in the active
// generation whose bytes no longer match what oku wrote, since an edit through
// the link reaches the generation's copy. A target the user deleted is placed
// again from the list. A file with secrets holds placeholders under another
// hash, and stays out.
func (e env) editedContent() []string {
	prof := e.profile()

	files, err := prof.FilesOf(prof.Current())
	if err != nil {
		return nil
	}

	var edited []string

	for _, f := range files {
		if _, err := os.Lstat(f.Target); f.Content == "" || len(f.Secrets) > 0 || err != nil {
			continue
		}

		if sum, err := expose.FileHash(prof.ContentPath(f)); err == nil && sum != f.Hash {
			edited = append(edited, f.Target)
		}
	}

	return edited
}

// pendingSystem describes the system-scope items that differ between have and
// wanted, one line each.
func pendingSystem(have, wanted []expose.Item) []string {
	var lines []string

	for _, item := range have {
		if item.System && !slices.Contains(wanted, item) {
			lines = append(lines, fmt.Sprintf("  remove %-8s %s\n", item.Kind, item.Target))
		}
	}

	for _, item := range wanted {
		if item.System && !slices.Contains(have, item) {
			note := ""
			if item.Kind == "service" && item.User == "" {
				note = "  (runs as root because of run_as = \"root\", and your user can change its files)"
			}

			lines = append(lines, fmt.Sprintf("  write  %-8s %s%s\n", item.Kind, item.Target, note))
		}
	}

	return lines
}

// keepSystem returns wanted with its system-scope items replaced by the ones in
// have, so a sync without administrator rights leaves system scope alone.
func keepSystem(have, wanted []expose.Item) []expose.Item {
	kept := slices.DeleteFunc(
		slices.Clone(wanted),
		func(item expose.Item) bool { return item.System },
	)

	for _, item := range have {
		if item.System {
			kept = append(kept, item)
		}
	}

	return kept
}

// checkExtensions refuses to remove an app in system scope while macOS runs a
// system extension of it, because deleting the app leaves the extension on.
func checkExtensions(opts Options, leaving []expose.Item) error {
	type carried struct{ app, id string }

	var extensions []carried

	for _, item := range leaving {
		if item.Kind == "app" && item.System {
			for _, id := range expose.SystemExtensions(item.Target) {
				extensions = append(extensions, carried{item.Target, id})
			}
		}
	}

	if len(extensions) == 0 {
		return nil
	}

	active := opts.ActiveExtensions
	if active == nil {
		active = expose.ActiveExtensions
	}

	on, err := active()
	if err != nil {
		return err
	}

	for _, ext := range extensions {
		if slices.Contains(on, ext.id) {
			return fmt.Errorf(
				"%s has the system extension %s turned on, and it keeps running when oku deletes the app\n"+
					"turn the extension off from the app, then run this again",
				ext.app, ext.id,
			)
		}
	}

	return nil
}

// systemChange is what oku passes to itself when it runs as root.
type systemChange struct {
	Item       expose.Item
	Definition service.Definition
}

// handlers place and remove items. This process handles an item in user scope,
// and runs "oku system-apply" as root for an item in system scope.
func (e env) handlers(
	ctx context.Context,
	opts Options,
	defs map[string]service.Definition,
	secrets map[string]sealed,
) (map[string]expose.Handler, error) {
	manager, err := e.services(opts)
	if err != nil {
		return nil, err
	}

	elevated := func(action string, item expose.Item) error {
		return e.applyAsRoot(ctx, opts, action, systemChange{item, defs[item.Name]})
	}

	handlers := map[string]expose.Handler{
		"setting": settingHandler(settingStores(opts)),
		"secret":  secretHandler(secrets),
	}

	for _, kind := range []string{"app", "font", "service", "file"} {
		local := expose.Handler{
			Place:  expose.Place,
			Remove: expose.Remove,
		}

		switch kind {
		case "service":
			local = serviceHandler(manager, defs)
		case "file":
			local = expose.Handler{Place: expose.PlaceFile, Remove: expose.RemoveFile}
		}

		handlers[kind] = expose.Handler{
			Place: func(item expose.Item) error {
				if item.System {
					return elevated("place", item)
				}

				return local.Place(item)
			},
			Remove: func(item expose.Item) error {
				if item.System {
					return elevated("remove", item)
				}

				return local.Remove(item)
			},
		}
	}

	return handlers, nil
}

func (e env) applyAsRoot(
	ctx context.Context,
	opts Options,
	action string,
	change systemChange,
) error {
	payload, err := json.Marshal(change)
	if err != nil {
		return err
	}

	// A service that runs as the user logs into oku's data directory, which the
	// user must own, so the user makes it and root does not.
	if d := change.Definition; change.Item.Kind == "service" && d.User != "" && d.LogFile != "" {
		if err := os.MkdirAll(filepath.Dir(d.LogFile), 0o755); err != nil {
			return err
		}
	}

	executable := opts.Executable
	if executable == "" {
		if executable, err = os.Executable(); err != nil {
			return err
		}
	}

	// JSON holds many quotes, and the Windows consent prompt does not keep the
	// quotes of an argument. So on Windows the change goes through a file.
	if runtime.GOOS == "windows" {
		file, err := tempdir.File("change", ".json")
		if err != nil {
			return err
		}
		defer os.Remove(file.Name())

		if _, err := file.Write(payload); err != nil {
			return err
		}

		if err := file.Close(); err != nil {
			return err
		}

		return elevate(ctx, opts, []string{executable, systemApply, action, "@" + file.Name()})
	}

	return elevate(ctx, opts, []string{executable, systemApply, action, string(payload)})
}

// newSystemApplyCmd is the command that oku runs as root. It places or removes
// one item, and refuses a target outside the directories system scope uses.
func newSystemApplyCmd(opts Options) *cobra.Command {
	return &cobra.Command{
		Use:    systemApply + " <place|remove|start|stop|logs> <change>",
		Hidden: true,
		Args:   exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload := []byte(args[1])

			// Windows passes the change in a file, see applyAsRoot.
			if path, isFile := strings.CutPrefix(args[1], "@"); isFile {
				data, err := os.ReadFile(path)
				if err != nil {
					return err
				}

				payload = data
			}

			var change systemChange
			if err := json.Unmarshal(payload, &change); err != nil {
				return fmt.Errorf("read the change: %w", err)
			}

			return applySystem(cmd, opts, args[0], change)
		},
	}
}

func applySystem(cmd *cobra.Command, opts Options, action string, change systemChange) error {
	ctx := cmd.Context()
	item, d := change.Item, change.Definition

	if item.Kind == "service" {
		// The name comes from exposed.toml too, and becomes a path and a label.
		if !manifest.ValidName(item.Name) {
			return fmt.Errorf("%q is not the name of a service", item.Name)
		}

		manager := systemServices(opts)
		d.Name = item.Name

		if manager.File(d) != item.Target {
			return fmt.Errorf("%s is not where this OS keeps the service %s", item.Target, d.Name)
		}

		switch action {
		case "place":
			return manager.Install(ctx, d, item.Enabled)
		case "remove":
			return manager.Remove(ctx, d)
		case "start":
			return manager.Start(ctx, d)
		case "stop":
			return manager.Stop(ctx, d)
		case "logs":
			text, err := manager.Logs(ctx, d, 50)
			if err == nil {
				fmt.Fprintln(cmd.OutOrStdout(), text)
			}

			return err
		}

		return fmt.Errorf("unknown action %s", action)
	}

	// The target comes from exposed.toml, which the user's own processes can
	// write, and this runs as root. A path that cleaning changes, such as
	// /Applications/.., is not a file in /Applications.
	dirs := systemDirs(opts)
	if dir := filepath.Dir(item.Target); filepath.Clean(item.Target) != item.Target ||
		dir != dirs.Apps && dir != dirs.Fonts {
		return fmt.Errorf("%s is outside %s and %s", item.Target, dirs.Apps, dirs.Fonts)
	}

	switch action {
	case "place":
		return expose.Place(item)
	case "remove":
		if err := expose.Remove(item); err != nil {
			return err
		}

		// On Linux the fonts are in a directory that oku created. Remove fails
		// while another font is in it.
		if filepath.Base(dirs.Fonts) == "oku" {
			os.Remove(dirs.Fonts)
		}

		return nil
	}

	return fmt.Errorf("unknown action %s", action)
}
