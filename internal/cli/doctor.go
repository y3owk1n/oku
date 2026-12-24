package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/y3owk1n/oku/internal/host"
	"github.com/y3owk1n/oku/internal/profile"
	"github.com/y3owk1n/oku/internal/sandbox"
	"github.com/y3owk1n/oku/internal/secret"
	"github.com/y3owk1n/oku/internal/status"
	"github.com/y3owk1n/oku/internal/store"
	"github.com/y3owk1n/oku/internal/ui"
)

func newDoctorCmd(opts Options) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check this machine's oku setup and say what to fix",
		Long: `Check this machine's oku setup and say what to fix.

doctor reads local files only, and writes test files in the store that it deletes
again. It prints one line per check, and exits with code 1 when a check found a
problem.`,
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runDoctor(cmd, opts)
		},
	}
}

// check is one line of the report. Status is "ok", "note" or "problem".
type check struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// report collects the checks and counts the problems.
type report struct {
	checks   []check
	problems int
}

func (r *report) add(status, format string, args ...any) {
	r.checks = append(r.checks, check{status, fmt.Sprintf(format, args...)})
}

func (r *report) ok(format string, args ...any)   { r.add("ok", format, args...) }
func (r *report) note(format string, args ...any) { r.add("note", format, args...) }

func (r *report) problem(format string, args ...any) {
	r.problems++

	r.add("problem", format, args...)
}

func runDoctor(cmd *cobra.Command, opts Options) error {
	e, err := loadEnv()
	if err != nil {
		return err
	}

	r := &report{}

	checkStore(r, e)
	checkSandbox(r)
	checkHook(r, opts, e)
	checkPath(r, e)
	checkPending(r, e)
	checkSecrets(r, e)

	if err := checkHost(r, opts, e); err != nil {
		return err
	}

	if err := checkProfiles(r, e); err != nil {
		return err
	}

	if err := checkDisk(cmd.Context(), r, e); err != nil {
		return err
	}

	if wantJSON(cmd) {
		if err := printJSON(cmd, struct {
			Problems int     `json:"problems"`
			Checks   []check `json:"checks"`
		}{r.problems, r.checks}); err != nil {
			return err
		}
	} else {
		out := cmd.OutOrStdout()
		s := ui.For(out)

		for _, c := range r.checks {
			c.Message = ui.Clean(c.Message)

			if !s.On() {
				fmt.Fprintf(out, "%-8s %s\n", c.Status, c.Message)

				continue
			}

			glyph := s.Check()

			switch c.Status {
			case "note":
				glyph = s.Note()
			case "problem":
				glyph = s.Cross()
			}

			fmt.Fprintln(out, s.Wrap(glyph+" "+s.Code(s.Homes(c.Message)), 2))
		}
	}

	if r.problems > 0 {
		return fmt.Errorf("doctor found %s", count(r.problems, "problem"))
	}

	if !wantJSON(cmd) {
		fmt.Fprintln(cmd.OutOrStdout(), "no problems found")
	}

	return nil
}

// checkSecrets reports a machine that cannot decrypt the secrets of the active
// generation, which the next sync would fail on. It decrypts nothing.
func checkSecrets(r *report, e env) {
	prof := e.globalProfile()

	files, err := prof.FilesWithContent(prof.Current())
	if err != nil {
		r.problem("%v", err)

		return
	}

	d := e.decrypter(prof.Current())
	count, needsSops := 0, false

	for _, f := range files {
		for _, ref := range f.Secrets {
			count++

			needsSops = needsSops || !secret.IsAge(ref.Data)
		}
	}

	switch {
	case count == 0:
	case !fileExists(d.Identities):
		r.problem(
			"the list has secrets, and the age identities are not at %s\n"+
				"copy your key file there, or set SOPS_AGE_KEY_FILE", d.Identities,
		)
	case needsSops && d.Sops == "":
		r.problem(
			"the list has a secret in a sops file, and sops is neither in the list nor on PATH",
		)
	default:
		r.ok("the age identities for %d secrets are at %s", count, d.Identities)
	}
}

// checkHost reports each requirement of [host] in the active generation that
// the machine lacks, for the global list and the project's.
func checkHost(r *report, opts Options, e env) error {
	profiles := []*profile.Profile{e.globalProfile()}
	if e.Project != "" {
		profiles = append(profiles, e.profile())
	}

	var reqs []host.Requirement

	for _, prof := range profiles {
		got, err := prof.HostOf(prof.Current())
		if err != nil {
			return err
		}

		reqs = append(reqs, got...)
	}

	lacking, unchecked, err := missingHost(opts, reqs)
	if err != nil {
		return err
	}

	for _, line := range lacking {
		r.problem("%s", line)
	}

	for _, line := range unchecked {
		r.note("%s", line)
	}

	if len(reqs) > 0 && len(lacking)+len(unchecked) == 0 {
		r.ok("the machine has what [host] names")
	}

	return nil
}

// checkPending reports a change that stopped halfway and that oku has not put
// back yet.
func checkPending(r *report, e env) {
	p, err := e.readPending()

	switch {
	case err != nil:
		r.problem("%v", err)
	case p != nil:
		r.problem(
			"a change from generation %d to %d did not finish, and %s records how to undo it\n"+
				"run `oku sync`. It puts generation %d back first, and says why when it cannot",
			p.From, p.To, filepath.Join(e.data, pendingFile), p.From,
		)
	}
}

func checkStore(r *report, e env) {
	storeDir := filepath.Join(e.Root, "store")

	if e.Root == e.data {
		r.ok("the store is %s, in your data directory", storeDir)
	} else {
		r.ok("the store is %s, the shared root from `oku setup --system`", storeDir)
	}

	// A store that does not exist yet is a fresh install, not a problem.
	if _, err := os.Stat(e.Root); err != nil {
		return
	}

	probe, err := os.CreateTemp(e.Root, ".doctor-*")
	if err != nil {
		r.problem("oku cannot write to %s: %v", e.Root, err)

		return
	}

	probe.Close()
	os.Remove(probe.Name())
}

// manyPaths is the smallest number of old store paths that doctor notes. doctor
// counts them, since adding up the sizes of a big store takes over a minute.
const manyPaths = 50

// checkDisk notes what makes the store larger than it has to be: identical files
// that oku keeps twice, and store paths that oku gc would delete.
func checkDisk(ctx context.Context, r *report, e env) error {
	defer status.Idle(ctx, "checking what the store holds")()

	var (
		all      []string
		unshared int
	)

	for _, st := range e.stores() {
		entries, err := os.ReadDir(st.Dir())
		if errors.Is(err, os.ErrNotExist) {
			continue
		}

		if err != nil {
			return fmt.Errorf("read store: %w", err)
		}

		for _, entry := range entries {
			if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
				all = append(all, filepath.Join(st.Dir(), entry.Name()))
			}
		}

		paths, err := st.Unshared()
		if err != nil {
			return err
		}

		unshared += len(paths)
	}

	if len(all) == 0 {
		return nil
	}

	shares, err := e.Store().CanShare()

	switch {
	case err != nil:
		r.note("oku cannot tell whether packages share their identical files: %v", err)
	case !shares:
		r.note("packages do not share their identical files, so the store keeps each copy. " +
			"The filesystem has neither clones nor hard links, or oku has a bug")
	case unshared > 0:
		r.note("%s from an older oku can share identical files. Run `oku gc` to do that", count(unshared, "store path"))
	default:
		r.ok("packages share their identical files")
	}

	profiles, err := profile.All(e.data)
	if err != nil {
		return err
	}

	roots, err := e.liveRoots(profiles)
	if err != nil {
		return err
	}

	held, ruled, err := e.holdersAfterGC(profiles, roots)
	if err != nil {
		return err
	}

	unused, old := 0, 0

	for _, path := range all {
		switch h := held[path]; {
		case h == nil:
			unused++
		case !h.active:
			old++
		}
	}

	switch {
	case unused >= manyPaths && unused > len(all)/2:
		r.note("`oku gc` deletes %d of the %d store paths. No generation that oku keeps uses them", unused, len(all))
	case !ruled && old >= manyPaths && old > len(all)/2:
		r.note("only old generations use %d of the %d store paths. `oku gc --older-than 30d` deletes the generations "+
			"from before the last 30 days, and `oku du` shows the sizes", old, len(all))
	}

	return nil
}

func checkSandbox(r *report) {
	if ok, why := sandbox.Available(); ok {
		r.ok("builds from source run in a sandbox")
	} else {
		r.note("builds from source run without a sandbox, because %s", why)
	}
}

func checkHook(r *report, opts Options, e env) {
	if policy := blockingScriptPolicy(); policy != "" {
		if slices.Contains(filepath.SplitList(os.Getenv("PATH")), e.globalProfile().BinDir()) {
			r.ok("Group Policy sets PowerShell's execution policy to %s, so no profile loads the hook. "+
				"oku's programs run from PATH, without completions or project environments", policy)

			return
		}

		r.note("Group Policy sets PowerShell's execution policy to %s, so no profile loads the hook. To set "+
			"oku up without it, %s", policy, setupHint(opts, e))

		return
	}

	if lines := hookLines(); len(lines) > 0 {
		r.ok("the shell hook line is in %s", strings.Join(lines, ", "))

		return
	}

	hint := setupHint(opts, e)
	if hint == "" {
		hint = "see `oku hook --help`"
	}

	r.note("no shell hook line found in a startup file. The line puts oku's programs on PATH "+
		"and activates projects. To set it up, %s", hint)
}

// checkPath looks for the global bin on PATH, and for programs earlier on PATH
// that have the name of an oku program and so run in its place.
func checkPath(r *report, e env) {
	bin := e.globalProfile().BinDir()
	dirs := filepath.SplitList(os.Getenv("PATH"))

	at := slices.Index(dirs, bin)
	if at < 0 {
		fix := "The hook line puts it there"
		if blockingScriptPolicy() != "" {
			fix = "The command above puts it there"
		}

		r.problem("%s is not on PATH, so installed programs do not run by name. %s", bin, fix)

		return
	}

	r.ok("%s is on PATH", bin)

	entries, err := os.ReadDir(bin)
	if err != nil {
		return
	}

	// One line names every program that a directory earlier on PATH also has,
	// because the fix is one change to PATH.
	type shadow struct{ name, dir string }

	var shadowed []shadow

	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".shim") {
			continue
		}

		for _, dir := range dirs[:at] {
			if info, err := os.Stat(filepath.Join(dir, entry.Name())); err == nil && !info.IsDir() {
				shadowed = append(shadowed, shadow{entry.Name(), dir})

				break
			}
		}
	}

	switch len(shadowed) {
	case 0:
	case 1:
		r.problem(
			"%s runs in place of oku's %s, because %s is earlier on PATH. "+
				"Put %s before it, or remove the other copy",
			filepath.Join(
				shadowed[0].dir,
				shadowed[0].name,
			),
			shadowed[0].name,
			shadowed[0].dir,
			bin,
		)
	default:
		names := make([]string, len(shadowed))
		for i, s := range shadowed {
			names[i] = s.name + " (" + s.dir + ")"
		}

		r.problem(
			"%d programs earlier on PATH run in place of oku's: %s. "+
				"Put %s before those directories, or remove the other copies",
			len(shadowed), strings.Join(names, ", "), bin,
		)
	}
}

// checkProfiles looks for packages whose store path is gone and for links in a
// profile's bin that point at a file that does not exist.
func checkProfiles(r *report, e env) error {
	profiles, err := profile.All(e.data)
	if err != nil {
		return err
	}

	broken := 0

	for _, prof := range profiles {
		pkgs, err := prof.Packages()
		if err != nil {
			return err
		}

		for _, pkg := range pkgs {
			if _, err := store.ReadMeta(pkg.StorePath); err != nil {
				broken++

				r.problem(
					"profile %s has %s, but %s is missing. Run `oku sync` to install it again",
					prof.Name(), pkg.Name, pkg.StorePath,
				)
			}
		}

		entries, err := os.ReadDir(prof.BinDir())
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}

		for _, entry := range entries {
			if _, err := os.Stat(filepath.Join(prof.BinDir(), entry.Name())); err != nil {
				broken++

				r.problem(
					"profile %s: %s points at a file that does not exist",
					prof.Name(),
					entry.Name(),
				)
			}
		}
	}

	if broken == 0 {
		noun := "profiles"
		if len(profiles) == 1 {
			noun = "profile"
		}

		r.ok("every link in %d %s points at a file in the store", len(profiles), noun)
	}

	return nil
}
