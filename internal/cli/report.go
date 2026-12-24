package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/y3owk1n/oku/internal/install"
	"github.com/y3owk1n/oku/internal/platform"
	"github.com/y3owk1n/oku/internal/ui"
)

// warn prints a note the user should read but need not act on. On a terminal
// it starts with a glyph, and the lines after the first are indented under it.
func warn(w io.Writer, format string, args ...any) {
	s := ui.For(w)
	text := ui.Clean(fmt.Sprintf(format, args...))

	if s.On() {
		text = s.Wrap(s.Note()+" "+strings.ReplaceAll(s.Code(s.Homes(text)), "\n", "\n  "), 2)
	}

	fmt.Fprintln(w, text)
}

// printf prints plain text with ui.Clean. Print the text of a package or a list
// with printf, warn, finished, removed, hint or a ui.Table.
func printf(w io.Writer, format string, args ...any) {
	fmt.Fprint(w, ui.Clean(fmt.Sprintf(format, args...)))
}

// finished prints a line for something a command did, with a check in front
// on a terminal.
func finished(w io.Writer, format string, args ...any) {
	s := ui.For(w)
	fmt.Fprintln(w, s.Done(s.Homes(ui.Line(fmt.Sprintf(format, args...)))))
}

// removed prints a line for something a command took away, with a minus in
// front on a terminal.
func removed(w io.Writer, format string, args ...any) {
	s := ui.For(w)
	fmt.Fprintln(w, s.Gone(s.Homes(ui.Line(fmt.Sprintf(format, args...)))))
}

// reportNarrowed says which platforms the package has no artifact or build
// for, and the when that list now says for it.
func reportNarrowed(w io.Writer, got install.Result, listPath string) {
	if len(got.Unsupported) == 0 {
		return
	}

	warn(
		w, "%s has no artifact or build for %s, so its entry in %s says when = %s",
		got.Lock.Name, install.PlatformNames(got.Unsupported), listPath, got.When.TOML(),
	)
}

// reportUnsandboxed warns that a build's commands ran without the sandbox.
func reportUnsandboxed(w io.Writer, got install.Result) {
	if got.Unsandboxed != "" {
		warn(
			w, "%s was built without the sandbox, because %s\n"+
				"its build commands could use the network and read your files",
			got.Lock.Name, got.Unsandboxed,
		)
	}
}

// reportNotes prints the warnings about the manifests of a package and its
// deps.
func reportNotes(w io.Writer, got install.Result) {
	for _, note := range got.Notes {
		warn(w, "%s", note)
	}
}

// reportCache says which packages came from a cache and which entries oku ignored.
func reportCache(w io.Writer, got install.Result) {
	for _, note := range got.CacheNotes {
		warn(w, "%s", note)
	}

	for _, name := range got.Substituted {
		printf(w, "%s came from a cache, nothing was built\n", name)
	}
}

// reportInferred says that oku just inferred a manifest, and prints the
// manifest itself when verbose.
func reportInferred(w io.Writer, got install.Result, verbose bool) {
	if got.Inferred == "" {
		return
	}

	why, _ := inferredWhy(got)

	if verbose {
		printf(w, "%s %s:\n\n%s\n", got.Lock.Ref, why, got.Inferred)
	} else {
		warn(w, "%s %s, --verbose prints it", got.Lock.Ref, why)
	}

	reportNodeRuntime(w, got)
	reportFound(w, got)
}

// reportFound names the programs beside an inferred package's own that its
// manifest leaves out, and the command that adds them.
func reportFound(w io.Writer, got install.Result) {
	if len(got.Found) > 0 {
		warn(w, "%s also holds %s, which oku left out\nadd them with: %s",
			got.Lock.Name, strings.Join(got.Found, ", "), addBins(got.Lock.Ref, got.Bins, got.Found))
	}
}

// addBins is the oku add command that exposes bins and found.
func addBins(ref string, bins, found []string) string {
	cmd := "oku add " + ref
	for _, bin := range append(slices.Clone(bins), found...) {
		cmd += " --bin " + bin
	}

	return cmd
}

// inferredWhy says where oku took an inferred manifest from, for one package
// and for several.
func inferredWhy(got install.Result) (one, many string) {
	switch {
	case strings.HasPrefix(got.Lock.Ref, "npm:"):
		return "is an npm package, so oku inferred a manifest from the registry",
			"are npm packages, so oku inferred their manifests from the registry"
	case strings.HasPrefix(got.Lock.Ref, "cask:"), strings.HasPrefix(got.Lock.Ref, "scoop:"),
		strings.HasPrefix(got.Lock.Ref, "aqua:"), strings.HasPrefix(got.Lock.Ref, "winget:"):
		return "is a recipe of another package manager, so oku translated it into a manifest",
			"are recipes of other package managers, so oku translated each into a manifest"
	case strings.HasPrefix(got.Lock.Ref, "http"):
		return "is a download and no manifest, so oku inferred one from it",
			"are downloads and no manifests, so oku inferred one from each"
	}

	return "has no manifest, so oku inferred one from its newest release",
		"have no manifest, so oku inferred one for each from its newest release"
}

// reportInferredTogether is reportInferred for the packages of one sync on a
// terminal: one note for each source of manifests, which names the packages.
func reportInferredTogether(w io.Writer, all []install.Result) {
	var (
		order  []string
		groups = map[string][]install.Result{}
	)

	for _, got := range all {
		if got.Inferred == "" {
			continue
		}

		one, _ := inferredWhy(got)
		if _, ok := groups[one]; !ok {
			order = append(order, one)
		}

		groups[one] = append(groups[one], got)
	}

	for _, one := range order {
		group := groups[one]
		if len(group) == 1 {
			reportInferred(w, group[0], false)

			continue
		}

		names := make([]string, len(group))
		for i, got := range group {
			names[i] = got.Lock.Name
		}

		_, many := inferredWhy(group[0])
		warn(w, "%d packages %s: %s, --verbose prints them", len(group), many, strings.Join(names, ", "))

		for _, got := range group {
			reportNodeRuntime(w, got)
			reportFound(w, got)
		}
	}
}

// reportNodeRuntime warns that an npm package runs the node on PATH.
func reportNodeRuntime(w io.Writer, got install.Result) {
	if strings.HasPrefix(got.Lock.Ref, "npm:") && !strings.Contains(got.Inferred, "[runtime]") {
		warn(w, "its programs run the node on PATH. To pin one, %s",
			install.RuntimeHint("node", "node", "config.toml"))
	}
}

// reportAge warns that oku could not check the release time of a version it
// picked, or that it kept the locked version since it did not take the new one
// or its build was not approved.
func reportAge(w io.Writer, got install.Result) {
	if got.NotApproved != "" {
		warn(w, "%s stays at %s: %s", got.Lock.Name, got.Lock.Version, got.NotApproved)
	}

	if got.NotTaken != "" {
		warn(w, "%s stays at %s: %s was not taken, since its source gives no release time",
			got.Lock.Name, got.Lock.Version, got.NotTaken)
	}

	if got.MalwareUnchecked != "" {
		warn(w, "%s %s, so oku could not check whether OSV lists it as malicious",
			got.Lock.Name, got.MalwareUnchecked)
	}

	for _, version := range got.AgeUnknown {
		warn(w, "%s %s: its source gives no release time, so the minimum release age did not check it",
			got.Lock.Name, version)
	}
}

// reportFirstUse tells the user that oku trusted a download unverified.
func (e env) reportFirstUse(w io.Writer, got install.Result) {
	if len(got.FirstUseOthers) > 0 {
		warn(
			w,
			"%s publishes no checksum for %s, so oku trusted those downloads and pinned them in %s",
			got.Lock.Name,
			strings.Join(got.FirstUseOthers, ", "),
			e.LockPath(),
		)
	}

	if !got.FirstUse {
		return
	}

	// A terminal gets the start of the checksum, which is enough to compare.
	sum := got.Lock.Platforms[platform.Host().String()].SHA256
	if ui.For(w).On() && len(sum) > 12 {
		sum = sum[:12]
	}

	warn(
		w,
		"%s publishes no checksum, so oku trusted this download and pinned sha256 %s in %s",
		got.Lock.Name, sum, e.LockPath(),
	)
}
