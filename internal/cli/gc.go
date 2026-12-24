package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/y3owk1n/oku/internal/forge"
	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/profile"
	"github.com/y3owk1n/oku/internal/source"
	"github.com/y3owk1n/oku/internal/status"
	"github.com/y3owk1n/oku/internal/store"
	"github.com/y3owk1n/oku/internal/tempdir"
	"github.com/y3owk1n/oku/internal/ui"
)

func newGCCmd() *cobra.Command {
	var (
		keep           int
		olderThan      string
		cacheOlderThan string
		dryRun         bool
		cache          bool
	)

	cmd := &cobra.Command{
		Use:   "gc",
		Short: "Delete store paths that no generation uses",
		Long: `Delete store paths that no generation of any profile uses.

Old generations keep their packages in the store so rollback needs no download.
--keep deletes old generations first, which frees the packages only they use.
--older-than deletes the generations older than a number of hours, days or
weeks, and keeps the one that was active then, so you can still roll back to
that date.
With both, a generation stays when either flag keeps it.
[gc] in config.toml sets keep and older_than for every gc without these two
flags.
--cache also deletes the downloads that no kept store path was made from, the
downloads that no install has used for two days, and the API answers that no
command has read for a month. --cache-older-than sets that age for both and
turns --cache on. With --older-than and no --cache-older-than, both stay for
the age it names instead.

gc also shares the identical files of store paths that an older oku installed,
so the disk keeps each of them once.`,
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("keep") && keep < 1 {
				return fmt.Errorf("--keep must be at least 1, got %d", keep)
			}

			r := profile.Retention{Keep: keep}
			retain := ages{downloads: store.DownloadRetention, answers: forge.AnswerRetention}

			if olderThan != "" {
				age, err := parseAge("--older-than", olderThan)
				if err != nil {
					return err
				}

				r.Since = time.Now().Add(-age)
				retain.downloads, retain.answers = age, age
			}

			if cacheOlderThan != "" {
				age, err := parseAge("--cache-older-than", cacheOlderThan)
				if err != nil {
					return err
				}

				retain.downloads, retain.answers = age, age
				cache = true
			}

			return runGC(cmd, r, retain, dryRun, cache)
		},
	}

	cmd.Flags().
		IntVar(&keep, "keep", 0, "first delete all but the newest N generations of each profile")
	cmd.Flags().StringVar(
		&olderThan, "older-than", "",
		"first delete the generations older than this, such as 30d or 2w",
	)
	cmd.Flags().StringVar(
		&cacheOlderThan, "cache-older-than", "",
		"delete the cached downloads and API answers unread for this long, and turn on --cache",
	)
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print what would be deleted and delete nothing")
	cmd.Flags().BoolVar(
		&cache, "cache", false,
		"also delete the cached downloads and API answers that nothing needs any more",
	)

	return cmd
}

// parseAge reads a number of hours, days or weeks, such as 12h, 30d or 2w, as
// --min-release-age does. An error names the flag the age came from.
func parseAge(flag, text string) (time.Duration, error) {
	age, err := list.ParseAge(text)
	if errors.Is(err, list.ErrAgeTooLong) {
		return 0, fmt.Errorf("%s: %w", flag, err)
	}

	if err != nil || age == 0 {
		return 0, fmt.Errorf(
			"%s takes a number of hours, days or weeks, such as 12h, 30d or 2w, got %q", flag, text,
		)
	}

	return age, nil
}

// retention returns what [gc] in config.toml keeps, and a line that says so. The
// line is empty when config.toml has no [gc], and gc then keeps every generation.
func (e env) retention() (profile.Retention, string, error) {
	config, err := source.Read(e.ConfigPath())
	if err != nil {
		return profile.Retention{}, "", err
	}

	var (
		r    profile.Retention
		kept []string
	)

	if n := config.GC.Keep; n != nil {
		r.Keep = *n
		kept = append(kept, "the newest "+count(*n, "generation"))
	}

	if text := config.GC.OlderThan; text != nil {
		age, err := list.ParseAge(*text)
		if err != nil {
			return profile.Retention{}, "", err
		}

		r.Since = time.Now().Add(-age)
		kept = append(kept, "the generations of the last "+*text)
	}

	if len(kept) == 0 {
		return r, "", nil
	}

	return r, "[gc] in config.toml keeps " + strings.Join(kept, " and "), nil
}

// ages is how long each part of the cache stays after oku last read it.
type ages struct {
	downloads time.Duration
	answers   time.Duration
}

// gcRun is one run of oku gc.
type gcRun struct {
	e      env
	ctx    context.Context
	out    io.Writer
	dryRun bool
	// verb is the first word of each removal line. gone formats that line, and
	// done formats a closing line.
	verb       string
	gone, done func(string) string
	report     gcReport
	// saved counts the bytes that sharing files freed.
	saved int64
}

func runGC(cmd *cobra.Command, r profile.Retention, retain ages, dryRun, cache bool) error {
	e, err := loadEnv()
	if err != nil {
		return err
	}

	// A revert needs the generation and the store paths it goes back to.
	if p, err := e.readPending(); err != nil || p != nil {
		return errors.Join(err, errors.New(
			"the last change did not finish. Run `oku sync` first, which puts the machine back",
		))
	}

	rule := ""

	if r.Keep == 0 && r.Since.IsZero() {
		if r, rule, err = e.retention(); err != nil {
			return err
		}
	}

	profiles, err := profile.All(e.data)
	if err != nil {
		return err
	}

	// Before any generation goes, since the closure of what the ledger and the
	// running sessions use comes from the generations.
	roots, err := e.liveRoots(profiles)
	if err != nil {
		return err
	}

	g := newGCRun(cmd, e, dryRun)

	if profiles, err = g.projects(profiles); err != nil {
		return err
	}

	pruned, err := g.generations(profiles, r, rule)
	if err != nil {
		return err
	}

	// A dry run deleted nothing, so skip the generations it would have pruned.
	holders, err := e.storeHolders(profiles, pruned, roots)
	if err != nil {
		return err
	}

	used := map[string]bool{}
	for path := range holders {
		used[path] = true
	}

	if err := g.storePaths(used); err != nil {
		return err
	}

	if err := g.share(); err != nil {
		return err
	}

	if err := g.leftovers(); err != nil {
		return err
	}

	if cache {
		if err := g.cacheFiles(used, retain); err != nil {
			return err
		}
	}

	if wantJSON(cmd) {
		return printJSON(cmd, g.report)
	}

	fmt.Fprintln(g.out, g.done(g.summary(cache)))

	return nil
}

func newGCRun(cmd *cobra.Command, e env, dryRun bool) *gcRun {
	out := cmd.OutOrStdout()
	s := ui.For(out)

	// A removal gets a minus and the closing line a check. A dry run changes
	// nothing, so each of its lines gets a tilde.
	g := &gcRun{
		e: e, ctx: cmd.Context(), out: out, dryRun: dryRun, verb: "removed", gone: printed(s.Gone), done: printed(s.Done),
		report: gcReport{
			Projects: []string{}, Generations: []gcGeneration{}, StorePaths: []gcPath{}, Temporary: []gcPath{},
		},
	}
	if dryRun {
		g.verb, g.gone, g.done = "would remove", printed(s.Would), printed(s.Would)
	}

	// --json prints the report at the end in place of a line per item.
	if wantJSON(cmd) {
		g.out = io.Discard
	}

	return g
}

// printed runs ui.Line before style, since a store path holds the version that a
// manifest or a release named.
func printed(style func(string) string) func(string) string {
	return func(text string) string { return style(ui.Line(text)) }
}

// projects removes the profile of each project whose folder is gone. gc then frees
// the store paths that only that project used. It returns the other profiles.
func (g *gcRun) projects(profiles []*profile.Profile) ([]*profile.Profile, error) {
	projects, err := g.e.removeGoneProjects(g.out, profiles, g.verb, g.gone, g.dryRun)
	if err != nil {
		return nil, err
	}

	for _, project := range projects {
		g.report.Projects = append(g.report.Projects, project.dir)
	}

	return slices.DeleteFunc(profiles, func(prof *profile.Profile) bool {
		return slices.ContainsFunc(projects, func(s projectState) bool { return s.prof == prof })
	}), nil
}

// generations deletes the generations that r does not keep, and those that a
// killed oku left half done. rule is the line that says r comes from config.toml,
// or empty.
func (g *gcRun) generations(
	profiles []*profile.Profile,
	r profile.Retention,
	rule string,
) (map[*profile.Profile][]int, error) {
	pruned := map[*profile.Profile][]int{}

	if !g.dryRun {
		for _, prof := range profiles {
			if err := prof.DropUnfinished(); err != nil {
				return nil, err
			}
		}
	}

	if r.Keep == 0 && r.Since.IsZero() {
		return pruned, nil
	}

	for _, prof := range profiles {
		numbers, err := prof.Prune(r, g.dryRun)
		if err != nil {
			return nil, err
		}

		if len(numbers) > 0 && rule != "" {
			fmt.Fprintln(g.out, rule)

			rule = ""
		}

		for _, n := range numbers {
			g.report.Generations = append(g.report.Generations, gcGeneration{Profile: prof.Name(), Number: n})
			fmt.Fprintln(g.out, g.gone(fmt.Sprintf("%s generation %d", g.verb, n)))
		}

		pruned[prof] = numbers
	}

	return pruned, nil
}

// storePaths deletes the store paths that are not in used.
func (g *gcRun) storePaths(used map[string]bool) error {
	for _, st := range g.e.stores() {
		done := status.Start(g.ctx, "scanning the store for unused packages")
		found, err := st.Unreferenced(used)

		done()

		if err != nil {
			return err
		}

		for _, path := range slices.Sorted(maps.Keys(found)) {
			if !g.dryRun {
				if err := st.Remove(path); err != nil {
					return fmt.Errorf("delete %s: %w", path, err)
				}
			}

			g.report.Bytes += found[path]
			g.report.StorePaths = append(g.report.StorePaths, gcPath{Path: path, Bytes: found[path]})
			fmt.Fprintln(g.out, g.gone(fmt.Sprintf(
				"%s %s (%s)", g.verb, filepath.Base(path), status.Size(found[path]),
			)))
		}

		if !g.dryRun {
			if err := st.DropLinks(); err != nil {
				return err
			}
		}
	}

	return nil
}

// share shares the identical files of store paths from before oku shared files.
func (g *gcRun) share() error {
	for _, st := range g.e.stores() {
		paths, err := st.Unshared()
		if err != nil {
			return err
		}

		// A dry run deleted nothing, so skip the store paths it would have deleted.
		paths = slices.DeleteFunc(paths, func(path string) bool {
			return slices.ContainsFunc(g.report.StorePaths, func(p gcPath) bool { return p.Path == path })
		})

		g.report.Shared += len(paths)

		if g.dryRun || len(paths) == 0 {
			continue
		}

		done := status.Start(
			g.ctx, "sharing the identical files of %s", count(len(paths), "store path"),
		)

		for _, path := range paths {
			n, err := st.Share(path)
			g.saved += n

			if err != nil {
				done()

				return err
			}
		}

		done()
	}

	shared := count(g.report.Shared, "store path")

	switch {
	case g.dryRun && g.report.Shared > 0:
		fmt.Fprintln(g.out, g.done("would share the identical files of "+shared))
	case g.saved > 0:
		g.report.Bytes += g.saved
		fmt.Fprintln(g.out, g.done(fmt.Sprintf(
			"shared the identical files of %s (%s)", shared, status.Size(g.saved),
		)))
	}

	return nil
}

// leftovers deletes the files that ended oku processes left in the temporary
// directory. gc holds the lock of the busy package, so an oku process that
// changes the machine does not use these.
func (g *gcRun) leftovers() error {
	paths, err := tempdir.Stale()
	if err != nil {
		return err
	}

	for _, path := range paths {
		size := tempdir.Size(path)

		if !g.dryRun {
			if err := tempdir.Remove(path); err != nil {
				return fmt.Errorf("delete %s: %w", path, err)
			}
		}

		g.report.Bytes += size
		g.report.Temporary = append(g.report.Temporary, gcPath{Path: path, Bytes: size})
		fmt.Fprintln(g.out, g.gone(fmt.Sprintf(
			"%s %s, left by an oku process that ended (%s)", g.verb, path, status.Size(size),
		)))
	}

	return nil
}

// cacheFiles deletes the downloads and the API answers that are older than retain
// says, and the downloads that no store path in used was made from.
func (g *gcRun) cacheFiles(used map[string]bool, retain ages) error {
	downloads, err := g.e.staleDownloads(used, retain.downloads)
	if err != nil {
		return err
	}

	answers, err := forge.StaleAnswers(filepath.Join(g.e.Cache, "api"), time.Now(), retain.answers)
	if err != nil {
		return err
	}

	// A cache holds hundreds of files, named after their digests, so one line
	// counts each kind.
	for _, part := range []struct {
		files  map[string]int64
		what   string
		noun   string
		report *gcFiles
	}{
		{downloads, "download cache", "file", &g.report.Downloads},
		{answers, "API cache", "answer", &g.report.Answers},
	} {
		var size int64

		for path, n := range part.files {
			if !g.dryRun {
				if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return fmt.Errorf("delete %s: %w", path, err)
				}
			}

			size += n
		}

		*part.report = gcFiles{Files: len(part.files), Bytes: size}

		if len(part.files) > 0 {
			g.report.Bytes += size
			fmt.Fprintln(g.out, g.gone(fmt.Sprintf(
				"%s %s from the %s (%s)",
				g.verb, count(len(part.files), part.noun), part.what, status.Size(size),
			)))
		}
	}

	return nil
}

// summary is the closing line. cache reports that gc looked at the cache.
func (g *gcRun) summary(cache bool) string {
	var counts []string

	for _, c := range []struct {
		n            int
		one, several string
	}{
		{len(g.report.Projects), "project", "projects"},
		{len(g.report.StorePaths), "store path", "store paths"},
		{len(g.report.Temporary), "temporary file", "temporary files"},
		{g.report.Downloads.Files, "cached file", "cached files"},
		{g.report.Answers.Files, "kept answer", "kept answers"},
	} {
		switch {
		case c.n == 1:
			counts = append(counts, "1 "+c.one)
		case c.n > 1:
			counts = append(counts, fmt.Sprintf("%d %s", c.n, c.several))
		}
	}

	if g.saved > 0 {
		counts = append(counts, "identical files")
	}

	if len(counts) == 0 {
		text := "nothing to delete, every store path is in use"

		// After deleted generations, "nothing to delete" would contradict the
		// lines above it.
		if len(g.report.Generations) > 0 {
			text = "every store path is still in use"
		}

		if cache {
			text += ", and every cached download belongs to one"
		}

		return text
	}

	noun := strings.Join(counts, ", ")
	if i := strings.LastIndex(noun, ", "); i >= 0 {
		noun = noun[:i] + " and " + noun[i+2:]
	}

	verb := "freed"
	if g.dryRun {
		verb = "would free"
	}

	return fmt.Sprintf("%s %s from %s", verb, status.Size(g.report.Bytes), noun)
}

// gcReport is what `oku gc --dry-run --json` prints: what gc would remove, and
// the bytes that frees.
type gcReport struct {
	Projects    []string       `json:"projects"`
	Generations []gcGeneration `json:"generations"`
	StorePaths  []gcPath       `json:"store_paths"`
	Temporary   []gcPath       `json:"temporary"`
	Downloads   gcFiles        `json:"downloads"`
	Answers     gcFiles        `json:"answers"`
	// Shared counts the store paths whose identical files gc would share.
	Shared int   `json:"shared"`
	Bytes  int64 `json:"bytes"`
}

type gcGeneration struct {
	Profile string `json:"profile"`
	Number  int    `json:"number"`
}

type gcPath struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}

type gcFiles struct {
	Files int   `json:"files"`
	Bytes int64 `json:"bytes"`
}

// staleDownloads returns the files of the download cache that no store path in
// used was made from, and those older than keepFor, with their sizes. A store
// path's meta holds the digest of its download, or of a build's source archive.
func (e env) staleDownloads(used map[string]bool, keepFor time.Duration) (map[string]int64, error) {
	keep := map[string]bool{}

	for path := range used {
		if meta, err := store.ReadMeta(path); err == nil && meta.SHA256 != "" {
			keep[meta.SHA256] = true
		}
	}

	return e.Store().StaleDownloads(keep, keepFor)
}
