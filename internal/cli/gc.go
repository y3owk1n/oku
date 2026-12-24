package cli

import (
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
	config, err := source.Read(e.configPath())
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

	out := cmd.OutOrStdout()
	s := ui.For(out)
	verb := "removed"

	// --json prints the report at the end in place of a line per item.
	report := gcReport{
		Projects: []string{}, Generations: []gcGeneration{}, StorePaths: []gcPath{}, Temporary: []gcPath{},
	}
	if wantJSON(cmd) {
		out = io.Discard
	}

	// A removal gets a minus and the closing line a check. A dry run changes
	// nothing, so each of its lines gets a tilde.
	gone, done := s.Gone, s.Done
	if dryRun {
		verb, gone, done = "would remove", s.Would, s.Would
	}

	// A project that is gone takes its profile with it, and gc then frees the
	// store paths that only it used.
	goneProjects, err := e.removeGoneProjects(out, profiles, verb, gone, dryRun)
	if err != nil {
		return err
	}

	profiles = slices.DeleteFunc(profiles, func(prof *profile.Profile) bool {
		return slices.ContainsFunc(goneProjects, func(s projectState) bool { return s.prof == prof })
	})

	pruned := map[*profile.Profile][]int{}

	if !dryRun {
		for _, prof := range profiles {
			if err := prof.DropUnfinished(); err != nil {
				return err
			}
		}
	}

	if r.Keep > 0 || !r.Since.IsZero() {
		for _, prof := range profiles {
			if pruned[prof], err = prof.Prune(r, dryRun); err != nil {
				return err
			}

			if len(pruned[prof]) > 0 && rule != "" {
				fmt.Fprintln(out, rule)

				rule = ""
			}

			for _, n := range pruned[prof] {
				report.Generations = append(report.Generations, gcGeneration{Profile: prof.Name(), Number: n})
				fmt.Fprintln(out, gone(fmt.Sprintf("%s generation %d", verb, n)))
			}
		}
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

	unused := map[string]int64{}

	var freed int64

	for _, st := range e.stores() {
		done := status.Start(cmd.Context(), "scanning the store for unused packages")
		found, err := st.Unreferenced(used)

		done()

		if err != nil {
			return err
		}

		for _, path := range slices.Sorted(maps.Keys(found)) {
			if !dryRun {
				if err := st.Remove(path); err != nil {
					return fmt.Errorf("delete %s: %w", path, err)
				}
			}

			unused[path] = found[path]
			freed += found[path]
			report.StorePaths = append(report.StorePaths, gcPath{Path: path, Bytes: found[path]})
			fmt.Fprintln(out, gone(fmt.Sprintf(
				"%s %s (%s)", verb, filepath.Base(path), status.Size(found[path]),
			)))
		}

		if !dryRun {
			if err := st.DropLinks(); err != nil {
				return err
			}
		}
	}

	// gc shares the identical files of store paths from before oku shared files.
	var (
		sharedPaths int
		saved       int64
	)

	for _, st := range e.stores() {
		paths, err := st.Unshared()
		if err != nil {
			return err
		}

		// A dry run deleted nothing, so skip the store paths it would have deleted.
		paths = slices.DeleteFunc(paths, func(path string) bool {
			_, gone := unused[path]

			return gone
		})

		sharedPaths += len(paths)

		if dryRun || len(paths) == 0 {
			continue
		}

		done := status.Start(
			cmd.Context(), "sharing the identical files of %s", count(len(paths), "store path"),
		)

		for _, path := range paths {
			n, err := st.Share(path)
			saved += n

			if err != nil {
				done()

				return err
			}
		}

		done()
	}

	switch {
	case dryRun && sharedPaths > 0:
		fmt.Fprintln(out, done("would share the identical files of "+count(sharedPaths, "store path")))
	case saved > 0:
		freed += saved
		fmt.Fprintln(out, done(fmt.Sprintf(
			"shared the identical files of %s (%s)", count(sharedPaths, "store path"), status.Size(saved),
		)))
	}

	// gc holds the lock of the busy package, so an oku process that changes the
	// machine does not use these.
	leftovers, err := tempdir.Stale()
	if err != nil {
		return err
	}

	for _, path := range leftovers {
		size := tempdir.Size(path)

		if !dryRun {
			if err := tempdir.Remove(path); err != nil {
				return fmt.Errorf("delete %s: %w", path, err)
			}
		}

		freed += size
		report.Temporary = append(report.Temporary, gcPath{Path: path, Bytes: size})
		fmt.Fprintln(out, gone(fmt.Sprintf(
			"%s %s, left by an oku process that ended (%s)", verb, path, status.Size(size),
		)))
	}

	var downloads, answers map[string]int64

	if cache {
		if downloads, err = e.staleDownloads(used, retain.downloads); err != nil {
			return err
		}

		answers, err = forge.StaleAnswers(filepath.Join(e.cache, "api"), time.Now(), retain.answers)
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
			{downloads, "download cache", "file", &report.Downloads},
			{answers, "API cache", "answer", &report.Answers},
		} {
			var size int64

			for path, n := range part.files {
				if !dryRun {
					if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
						return fmt.Errorf("delete %s: %w", path, err)
					}
				}

				size += n
			}

			*part.report = gcFiles{Files: len(part.files), Bytes: size}

			if len(part.files) > 0 {
				freed += size
				fmt.Fprintln(out, gone(fmt.Sprintf(
					"%s %s from the %s (%s)",
					verb, count(len(part.files), part.noun), part.what, status.Size(size),
				)))
			}
		}
	}

	for _, project := range goneProjects {
		report.Projects = append(report.Projects, project.dir)
	}

	report.Shared, report.Bytes = sharedPaths, freed

	if wantJSON(cmd) {
		return printJSON(cmd, report)
	}

	if len(unused) == 0 && len(leftovers) == 0 && len(downloads) == 0 && len(answers) == 0 &&
		saved == 0 && len(goneProjects) == 0 {
		// After deleted generations, "nothing to delete" would contradict the
		// lines above it.
		text := "nothing to delete, every store path is in use"
		for _, gone := range pruned {
			if len(gone) > 0 {
				text = "every store path is still in use"
			}
		}

		if cache {
			text += ", and every cached download belongs to one"
		}

		fmt.Fprintln(out, done(text))

		return nil
	}

	var counts []string

	for _, c := range []struct {
		n            int
		one, several string
	}{
		{len(goneProjects), "project", "projects"},
		{len(unused), "store path", "store paths"},
		{len(leftovers), "temporary file", "temporary files"},
		{len(downloads), "cached file", "cached files"},
		{len(answers), "kept answer", "kept answers"},
	} {
		switch {
		case c.n == 1:
			counts = append(counts, "1 "+c.one)
		case c.n > 1:
			counts = append(counts, fmt.Sprintf("%d %s", c.n, c.several))
		}
	}

	if saved > 0 {
		counts = append(counts, "identical files")
	}

	noun := strings.Join(counts, ", ")
	if i := strings.LastIndex(noun, ", "); i >= 0 {
		noun = noun[:i] + " and " + noun[i+2:]
	}

	summary := "freed"
	if dryRun {
		summary = "would free"
	}

	fmt.Fprintln(out, done(fmt.Sprintf("%s %s from %s", summary, status.Size(freed), noun)))

	return nil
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

	return e.store().StaleDownloads(keep, keepFor)
}
