package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/y3owk1n/oku/internal/platform"
	"github.com/y3owk1n/oku/internal/ui"
)

// warn prints a note the user should read but need not act on. On a terminal
// it starts with a glyph, and the lines after the first are indented under it.
func warn(w io.Writer, format string, args ...any) {
	s := ui.For(w)
	text := fmt.Sprintf(format, args...)

	if s.On() {
		text = s.Wrap(s.Note()+" "+strings.ReplaceAll(s.Code(s.Homes(text)), "\n", "\n  "), 2)
	}

	fmt.Fprintln(w, text)
}

// finished prints a line for something a command did, with a check in front
// on a terminal.
func finished(w io.Writer, format string, args ...any) {
	s := ui.For(w)
	fmt.Fprintln(w, s.Done(s.Homes(fmt.Sprintf(format, args...))))
}

// removed prints a line for something a command took away, with a minus in
// front on a terminal.
func removed(w io.Writer, format string, args ...any) {
	s := ui.For(w)
	fmt.Fprintln(w, s.Gone(s.Homes(fmt.Sprintf(format, args...))))
}

// reportNarrowed says which platforms the package has no artifact or build
// for, and the when that list now says for it.
func reportNarrowed(w io.Writer, got installed, listPath string) {
	if len(got.unsupported) == 0 {
		return
	}

	warn(
		w, "%s has no artifact or build for %s, so its entry in %s says when = %s",
		got.lock.Name, platformNames(got.unsupported), listPath, got.when.TOML(),
	)
}

// reportUnsandboxed warns that a build's commands ran without the sandbox.
func reportUnsandboxed(w io.Writer, got installed) {
	if got.unsandboxed != "" {
		warn(
			w, "%s was built without the sandbox, because %s\n"+
				"its build commands could use the network and read your files",
			got.lock.Name, got.unsandboxed,
		)
	}
}

// reportNotes prints the warnings about the manifests of a package and its
// deps.
func reportNotes(w io.Writer, got installed) {
	for _, note := range got.notes {
		warn(w, "%s", note)
	}
}

// reportCache says which packages came from a cache and which entries oku ignored.
func reportCache(w io.Writer, got installed) {
	for _, note := range got.cacheNotes {
		warn(w, "%s", note)
	}

	for _, name := range got.substituted {
		fmt.Fprintf(w, "%s came from a cache, nothing was built\n", name)
	}
}

// reportInferred says that oku just inferred a manifest, and prints the
// manifest itself when verbose.
func reportInferred(w io.Writer, got installed, verbose bool) {
	if got.inferred == "" {
		return
	}

	why, _ := inferredWhy(got)

	if verbose {
		fmt.Fprintf(w, "%s %s:\n\n%s\n", got.lock.Ref, why, got.inferred)
	} else {
		warn(w, "%s %s, --verbose prints it", got.lock.Ref, why)
	}

	reportNodeRuntime(w, got)
	reportFound(w, got)
}

// reportFound names the programs beside an inferred package's own that its
// manifest leaves out, and the command that adds them.
func reportFound(w io.Writer, got installed) {
	if len(got.found) > 0 {
		warn(w, "%s also holds %s, which oku left out\nadd them with: %s",
			got.lock.Name, strings.Join(got.found, ", "), addBins(got.lock.Ref, got.bins, got.found))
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
func inferredWhy(got installed) (one, many string) {
	switch {
	case strings.HasPrefix(got.lock.Ref, "npm:"):
		return "is an npm package, so oku inferred a manifest from the registry",
			"are npm packages, so oku inferred their manifests from the registry"
	case strings.HasPrefix(got.lock.Ref, "cask:"), strings.HasPrefix(got.lock.Ref, "scoop:"),
		strings.HasPrefix(got.lock.Ref, "aqua:"), strings.HasPrefix(got.lock.Ref, "winget:"):
		return "is a recipe of another package manager, so oku translated it into a manifest",
			"are recipes of other package managers, so oku translated each into a manifest"
	case strings.HasPrefix(got.lock.Ref, "http"):
		return "is a download and no manifest, so oku inferred one from it",
			"are downloads and no manifests, so oku inferred one from each"
	}

	return "has no manifest, so oku inferred one from its newest release",
		"have no manifest, so oku inferred one for each from its newest release"
}

// reportInferredTogether is reportInferred for the packages of one sync on a
// terminal: one note for each source of manifests, which names the packages.
func reportInferredTogether(w io.Writer, all []installed) {
	var (
		order  []string
		groups = map[string][]installed{}
	)

	for _, got := range all {
		if got.inferred == "" {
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
			names[i] = got.lock.Name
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
func reportNodeRuntime(w io.Writer, got installed) {
	if strings.HasPrefix(got.lock.Ref, "npm:") && !strings.Contains(got.inferred, "[runtime]") {
		warn(w, "its programs run the node on PATH. To pin one, %s",
			runtimeHint("node", "node", "config.toml"))
	}
}

// reportAge warns that oku could not check the release time of a version it
// picked, or that it kept the locked version since it did not take the new one
// or its build was not approved.
func reportAge(w io.Writer, got installed) {
	if got.notApproved != "" {
		warn(w, "%s stays at %s: %s", got.lock.Name, got.lock.Version, got.notApproved)
	}

	if got.notTaken != "" {
		warn(w, "%s stays at %s: %s was not taken, since its source gives no release time",
			got.lock.Name, got.lock.Version, got.notTaken)
	}

	if got.malwareUnchecked != "" {
		warn(w, "%s %s, so oku could not check whether OSV lists it as malicious",
			got.lock.Name, got.malwareUnchecked)
	}

	for _, version := range got.ageUnknown {
		warn(w, "%s %s: its source gives no release time, so the minimum release age did not check it",
			got.lock.Name, version)
	}
}

// reportFirstUse tells the user that oku trusted a download unverified.
func (e env) reportFirstUse(w io.Writer, got installed) {
	if len(got.firstUseOthers) > 0 {
		warn(
			w,
			"%s publishes no checksum for %s, so oku trusted those downloads and pinned them in %s",
			got.lock.Name,
			strings.Join(got.firstUseOthers, ", "),
			e.lockPath(),
		)
	}

	if !got.firstUse {
		return
	}

	// A terminal gets the start of the checksum, which is enough to compare.
	sum := got.lock.Platforms[platform.Host().String()].SHA256
	if ui.For(w).On() && len(sum) > 12 {
		sum = sum[:12]
	}

	warn(
		w,
		"%s publishes no checksum, so oku trusted this download and pinned sha256 %s in %s",
		got.lock.Name, sum, e.lockPath(),
	)
}
