// Package resolve discovers the versions a manifest can install and picks one.
package resolve

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/y3owk1n/oku/internal/forge"
	"github.com/y3owk1n/oku/internal/gitcmd"
	"github.com/y3owk1n/oku/internal/manifest"
	"github.com/y3owk1n/oku/internal/npm"
	"github.com/y3owk1n/oku/internal/status"
	"github.com/y3owk1n/oku/internal/tempdir"
)

// Resolver lists versions.
type Resolver struct {
	Hosts forge.Hosts
	// NPM replaces the URL of the npm registry when set, which tests do.
	NPM string
	// PyPI replaces the URL of the Python Package Index when set.
	PyPI string
	// GoProxy replaces the URL of the Go module proxy when set.
	GoProxy string
	// Crates and CrateDownloads replace the URLs of the crates.io API and of
	// its downloads when set.
	Crates, CrateDownloads string
	// MinAge makes Pick and PickWaiting pass over a release published less than
	// MinAge ago, unless the caller names its exact version. Zero turns it off.
	MinAge time.Duration
	// Now is the time MinAge counts back from. Nil means time.Now.
	Now func() time.Time
}

// ErrTooNew reports that every version that fits was published less than the
// minimum release age ago.
var ErrTooNew = errors.New("newer than the minimum release age")

// Release is one installable version and the upstream tag it came from.
type Release struct {
	Version string
	Tag     string
	// Commit is the commit a moving tag points at. It is empty for every other
	// release.
	Commit string
	// Digests maps a download URL of the release to the sha256 that the host
	// reports for it.
	Digests map[string]string
	// Integrity maps the download URL of an npm version to the digest the
	// registry publishes for it, such as "sha512-...".
	Integrity map[string]string
	// Published is when upstream published the release, or a time no earlier
	// than that. It is zero when the source does not say.
	Published time.Time
	// Named says that the caller of Pick named exactly this version, so its age
	// does not matter.
	Named bool
}

// cutoff is the latest time a release may be published at to pass MinAge.
func (r *Resolver) cutoff() time.Time {
	now := time.Now
	if r.Now != nil {
		now = r.Now
	}

	return now().Add(-r.MinAge)
}

// tooNew reports whether MinAge passes over release of v. A moving tag and a
// branch are new by design, and a release of unknown age passes.
func (r *Resolver) tooNew(v manifest.Version, release Release) bool {
	return r.MinAge > 0 && v.Tag == "" && v.From != manifest.FromGitBranch &&
		release.Published.After(r.cutoff())
}

// tooNewError explains why no release of v passed MinAge. soonest is the
// release that fit and passes MinAge first.
func (r *Resolver) tooNewError(v manifest.Version, soonest Release) error {
	return fmt.Errorf(
		"%w: every version of %s that fits came out less than %s ago, "+
			"and the first to pass is %s, from %s\n"+
			"run the command with --min-release-age 0 to take the newest now",
		ErrTooNew, v.Repo, FormatAge(r.MinAge), soonest.Version,
		soonest.Published.Add(r.MinAge).Local().Format("2006-01-02 15:04"),
	)
}

// FormatAge writes age in the largest of weeks, days or hours that divides it,
// as oku.toml takes it.
func FormatAge(age time.Duration) string {
	day := 24 * time.Hour

	switch {
	case age%(7*day) == 0:
		return fmt.Sprintf("%dw", age/(7*day))
	case age%day == 0:
		return fmt.Sprintf("%dd", age/day)
	default:
		return fmt.Sprintf("%dh", age/time.Hour)
	}
}

// Pick returns the release of v to install. An empty want selects the newest.
// Otherwise want is an exact version, a prefix such as "22" for the newest 22.x,
// or a range such as "^1.4", as Matches reads it. A manifest with a fixed
// version has one release, whose tag equals its version. MinAge passes over a
// release that is too new, unless want names it. "22" does not name the version
// 22 when there is a 22.1.0 too, since it may mean the newest 22.x.
func (r *Resolver) Pick(ctx context.Context, v manifest.Version, want string) (Release, error) {
	release, _, err := r.PickWaiting(ctx, v, want)

	return release, err
}

// PickWaiting is Pick, and also returns the newest release that MinAge passed
// over, or the zero Release when it passed over none.
func (r *Resolver) PickWaiting(
	ctx context.Context,
	v manifest.Version,
	want string,
) (Release, Release, error) {
	if v.From == "" {
		ok, err := Matches(v.Value, want)
		if err != nil {
			return Release{}, Release{}, err
		}

		if !ok {
			return Release{}, Release{}, fmt.Errorf(
				"the manifest provides version %s, not %s", v.Value, want,
			)
		}

		return Release{Version: v.Value, Tag: v.Value}, Release{}, nil
	}

	// npm installs the version its latest tag names, which may be below a newer
	// version on another tag, and a pin or a range picks from every version.
	if v.From == manifest.FromNPM && want == "" {
		pkg, err := npm.Read(ctx, r.Hosts.HTTP, r.NPM, v.Repo)
		if err != nil {
			return Release{}, Release{}, fmt.Errorf("list versions of the npm package %s: %w", v.Repo, err)
		}

		want = "<=" + pkg.Latest
	}

	// With latest, the release the forge marks as latest bounds the newest, and
	// a pin or a range picks from every release as usual.
	if v.Latest && want == "" {
		latest, err := r.latest(ctx, v)
		if err != nil {
			return Release{}, Release{}, err
		}

		want = "<=" + latest
	}

	// The newest page of releases holds the version to install for nearly every
	// package.
	releases, more, err := r.listing(ctx, v, false)
	if err != nil {
		return Release{}, Release{}, err
	}

	if v.From == manifest.FromGo {
		if releases, err = r.goTimes(ctx, v, releases, want); err != nil {
			return Release{}, Release{}, err
		}
	}

	release, waiting, err := r.pickFrom(v, releases, want)

	// Another page may hold a 22.1.0, and then "22" does not name this release.
	unsure := release.Named && r.MinAge > 0 && (release.Published.IsZero() || r.tooNew(v, release))
	if err == nil && !unsure || !more {
		return release, waiting, err
	}

	// The newest releases of a repo may also all be of another stream, and then
	// none on this page fits. oku reads the other pages in both cases.
	releases, _, err = r.listing(ctx, v, true)
	if err != nil {
		return Release{}, Release{}, err
	}

	return r.pickFrom(v, releases, want)
}

// latest returns the version of the release that the forge marks as latest.
func (r *Resolver) latest(ctx context.Context, v manifest.Version) (string, error) {
	host, repo, err := r.open(v)
	if err != nil {
		return "", err
	}

	marked, err := host.Release(ctx, repo, "")
	if err != nil {
		return "", explain(err, "read the latest release of "+v.Repo, "the repository has no latest release")
	}

	for _, all := range []bool{false, true} {
		releases, _, err := r.listing(ctx, v, all)
		if err != nil {
			return "", err
		}

		for _, release := range releases {
			if release.Tag == marked.Tag {
				return release.Version, nil
			}
		}
	}

	return "", fmt.Errorf("the latest release of %s is %s, which gives no version", v.Repo, marked.Tag)
}

// pickFrom picks the release of v to install out of releases, newest first.
func (r *Resolver) pickFrom(
	v manifest.Version,
	releases []Release,
	want string,
) (Release, Release, error) {
	if len(releases) == 0 {
		return Release{}, Release{}, fmt.Errorf("%s %s has no versions", v.From, v.Repo)
	}

	if IsRange(want) {
		return r.newest(v, releases, func(release Release) (bool, error) {
			return fits(release, want)
		}, func(seen []string) error {
			return fmt.Errorf(
				"no version satisfies %q, the versions found are %s", want, strings.Join(seen, ", "),
			)
		})
	}

	at := slices.IndexFunc(releases, func(release Release) bool {
		return want != "" && release.Version == want
	})
	if at >= 0 {
		release := releases[at]
		release.Named = !slices.ContainsFunc(releases, func(release Release) bool {
			return strings.HasPrefix(release.Version, want+".")
		})

		if release.Named || !r.tooNew(v, release) {
			return release, Release{}, nil
		}
	}

	// The releases are newest first, with every prerelease behind them.
	return r.newest(v, releases, func(release Release) (bool, error) {
		ok, err := fits(release, want)

		return ok || release.Version == want, err
	}, func(seen []string) error {
		return fmt.Errorf(
			"%s %s has no version %s, the newest are %s",
			v.From, v.Repo, want, strings.Join(seen, ", "),
		)
	})
}

// fits reports whether pickFrom may take release for want when no version
// matches want exactly. A range takes any version within it, and a prefix takes
// a version that starts with it and a dot.
func fits(release Release, want string) (bool, error) {
	if IsRange(want) {
		return Satisfies(release.Version, want)
	}

	return want == "" || strings.HasPrefix(release.Version, want+"."), nil
}

// newest returns the first of releases that fits and passes MinAge, and the
// newest one that fits and MinAge passed over. none makes the error for when
// nothing fits, from the first few versions.
func (r *Resolver) newest(
	v manifest.Version,
	releases []Release,
	fits func(Release) (bool, error),
	none func(seen []string) error,
) (Release, Release, error) {
	var (
		waiting, soonest Release
		seen             []string
	)

	for _, release := range releases {
		if len(seen) < 5 {
			seen = append(seen, release.Version)
		}

		ok, err := fits(release)
		if err != nil {
			return Release{}, Release{}, err
		}

		if !ok {
			continue
		}

		if !r.tooNew(v, release) {
			return release, waiting, nil
		}

		if waiting.Version == "" {
			waiting = release
		}

		soonest = release
	}

	if waiting.Version != "" {
		return Release{}, waiting, r.tooNewError(v, soonest)
	}

	return Release{}, Release{}, none(seen)
}

// IsRange reports whether want is a range for Satisfies, which starts with an
// operator or holds several parts, and not a version or a prefix of one.
func IsRange(want string) bool {
	return want != "" && (strings.ContainsAny(want[:1], "^~<>=") || strings.Contains(want, ","))
}

// Matches reports whether version is one that want selects. An empty want
// selects every version, a range those that satisfy it, and a version itself
// and every version it is a prefix of, so "22" selects 22.1.0. A manifest may fix
// a version that starts with v, and want never does.
func Matches(version, want string) (bool, error) {
	version = manifest.WantedVersion(version)

	switch {
	case want == "":
		return true, nil
	case IsRange(want):
		return Satisfies(version, want)
	default:
		return version == want || strings.HasPrefix(version, want+"."), nil
	}
}

// Satisfies reports whether version meets every comma-separated part of
// constraint. A part is an operator (>=, >, <=, <, =, ^, ~) and a version, and a
// bare version means "=". As in npm, ^1.4 allows versions below 2 and ^0.4
// those below 0.5, and ~1.4 allows versions below 1.5.
func Satisfies(version, constraint string) (bool, error) {
	for _, part := range strings.Split(constraint, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		op := "="

		for _, candidate := range []string{">=", "<=", ">", "<", "=", "^", "~"} {
			if rest, ok := strings.CutPrefix(part, candidate); ok {
				op, part = candidate, strings.TrimSpace(rest)

				break
			}
		}

		if part == "" || !unicode.IsDigit(rune(part[0])) {
			return false, fmt.Errorf(
				"version constraint %q: want an operator and a version, such as >=1.2",
				constraint,
			)
		}

		order := Compare(version, part)

		if op == "^" || op == "~" {
			below, err := ceiling(part, op)
			if err != nil {
				return false, fmt.Errorf("version constraint %q: %w", constraint, err)
			}

			if order < 0 || Compare(version, below) >= 0 {
				return false, nil
			}

			continue
		}

		met := map[string]bool{
			">=": order >= 0, ">": order > 0, "<=": order <= 0, "<": order < 0, "=": order == 0,
		}[op]
		if !met {
			return false, nil
		}
	}

	return true, nil
}

// ceiling returns the first version that ^part or ~part excludes. ~ raises
// the second number, or the first when part has one. ^ raises the first number
// that is not 0, or the last when all are 0.
func ceiling(part, op string) (string, error) {
	fields := strings.Split(part, ".")
	nums := make([]int, len(fields))

	for i, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil {
			return "", fmt.Errorf("%s%s: want numbers, such as %s1.4", op, part, op)
		}

		nums[i] = n
	}

	raise := min(1, len(nums)-1)
	if op == "^" {
		raise = len(nums) - 1

		for i, n := range nums {
			if n != 0 {
				raise = i

				break
			}
		}
	}

	out := make([]string, raise+1)
	for i := range raise {
		out[i] = strconv.Itoa(nums[i])
	}

	out[raise] = strconv.Itoa(nums[raise] + 1)

	return strings.Join(out, "."), nil
}

type memoKey struct{}

// memo holds the releases of each version source during one command.
type memo struct {
	mu    sync.Mutex
	lists map[string]*listing
}

// listing holds the releases of one source. read is set once the first page is
// in, and complete once every page is. The mutex serializes the lookups of one
// source, so packages that share a source still cost one lookup.
type listing struct {
	mu             sync.Mutex
	read, complete bool
	releases       []Release
	more           bool
	err            error
}

// WithMemo returns a context in which a Resolver asks each version source once.
// Packages of one command that share a source, and a second lookup of one
// package, cost no more requests. It covers git tags and branches, which
// forge.WithAnswers does not see.
func WithMemo(ctx context.Context) context.Context {
	return context.WithValue(ctx, memoKey{}, &memo{lists: map[string]*listing{}})
}

// listing returns the releases of v, newest first, and whether the host has more
// pages that oku has not read. With all false it reads the newest page of a
// release list.
func (r *Resolver) listing(
	ctx context.Context,
	v manifest.Version,
	all bool,
) ([]Release, bool, error) {
	m, _ := ctx.Value(memoKey{}).(*memo)
	if m == nil {
		return r.list(ctx, v, all)
	}

	key := fmt.Sprintf("%#v", v)
	// npmVersions reads the publish times only when MinAge needs them.
	if v.From == manifest.FromNPM {
		key += " " + r.MinAge.String()
	}

	m.mu.Lock()

	l := m.lists[key]
	if l == nil {
		l = &listing{}
		m.lists[key] = l
	}

	m.mu.Unlock()

	l.mu.Lock()
	defer l.mu.Unlock()

	// The pages oku has are enough when it has them all, or when the caller asked
	// for one page and got it.
	if l.complete || (l.read && !all) {
		return l.releases, l.more, l.err
	}

	l.releases, l.more, l.err = r.list(ctx, v, all)
	l.read = true
	l.complete = l.err == nil && !l.more

	return l.releases, l.more, l.err
}

// list reads the versions of v. With all false it reads the newest page of a
// release list and reports whether the host has more pages. Every other source
// gives its whole list in one answer.
func (r *Resolver) list(
	ctx context.Context,
	v manifest.Version,
	all bool,
) ([]Release, bool, error) {
	defer status.Start(ctx, "looking up the versions of %s", v.Repo)()

	if v.Tag != "" {
		release, err := r.movingTag(ctx, v)
		if err != nil {
			return nil, false, err
		}

		return []Release{release}, false, nil
	}

	if v.From == manifest.FromNPM {
		releases, err := r.npmVersions(ctx, v.Repo)

		return releases, false, err
	}

	if v.From == manifest.FromPyPI {
		releases, err := r.pypiVersions(ctx, v.Repo)

		return releases, false, err
	}

	if v.From == manifest.FromGo {
		releases, err := r.goVersions(ctx, v.Repo)

		return releases, false, err
	}

	if v.From == manifest.FromCrates {
		releases, err := r.crateVersions(ctx, v.Repo)

		return releases, false, err
	}

	if v.From == manifest.FromSparkle {
		release, err := r.sparkle(ctx, v)
		if err != nil {
			return nil, false, err
		}

		return []Release{release}, false, nil
	}

	if v.From == manifest.FromRedirect || v.From == manifest.FromPage {
		release, err := r.scrape(ctx, v)
		if err != nil {
			return nil, false, err
		}

		return []Release{release}, false, nil
	}

	if v.From == manifest.FromGitBranch {
		release, err := r.branchHead(ctx, v)
		if err != nil {
			return nil, false, err
		}

		return []Release{release}, false, nil
	}

	var (
		tags    []string
		digests map[string]map[string]string
		times   map[string]time.Time
		more    bool
		err     error
	)

	switch v.From {
	case manifest.FromGitHubReleases, manifest.FromGiteaReleases, manifest.FromGitLabReleases:
		tags, digests, times, more, err = r.published(ctx, v, all)
	case manifest.FromGitTags:
		tags, err = r.tags(ctx, v.Repo)
	default:
		return nil, false, fmt.Errorf("version.from %q is not supported", v.From)
	}

	if err != nil {
		return nil, false, err
	}

	var releases []Release

	// Many repos switched once between tags such as 1.2.0 and v1.2.0, so a "v"
	// is optional either way. When a version has both tags, oku keeps the one in
	// the declared form.
	at := map[string]int{}

	for _, tag := range tags {
		version, ok := strings.CutPrefix(tag, v.StripPrefix)

		declared := ok
		if !ok && v.StripPrefix == "v" {
			version, ok = tag, true
		} else if ok && v.StripPrefix == "" && strings.HasPrefix(tag, "v") {
			version, declared = tag[1:], false
		}

		if !ok || version == "" || !unicode.IsDigit(rune(version[0])) {
			continue
		}

		if i, seen := at[version]; seen {
			if declared {
				releases[i].Tag, releases[i].Digests = tag, digests[tag]
				releases[i].Published = times[tag]
			}

			continue
		}

		at[version] = len(releases)
		releases = append(releases, Release{
			Version: version, Tag: tag, Digests: digests[tag], Published: times[tag],
		})
	}

	// A prerelease sorts behind every release, so the newest is never one, and
	// `add <ref>@x` still finds it.
	slices.SortFunc(releases, func(a, b Release) int {
		preA, preB := prerelease.MatchString(a.Version), prerelease.MatchString(b.Version)

		switch {
		case preA && !preB:
			return 1
		case preB && !preA:
			return -1
		default:
			return Compare(b.Version, a.Version)
		}
	})

	return releases, more, nil
}

// movingTag returns the one release of a tag that upstream moves, such as
// "nightly". Its version is the day of the commit the tag points at and that
// commit, such as 2026.09.20-a73243f, so one commit always has one version. A
// prerelease counts, a draft does not.
func (r *Resolver) movingTag(ctx context.Context, v manifest.Version) (Release, error) {
	tag := v.Tag
	what := "read the release " + tag + " of " + v.Repo

	host, repo, err := r.open(v)
	if err != nil {
		return Release{}, err
	}

	found, err := host.Release(ctx, repo, tag)
	if err != nil {
		return Release{}, explain(err, what, "the repository has no such release")
	}

	if found.Draft {
		return Release{}, fmt.Errorf("%s: the release is a draft", what)
	}

	commit, err := host.TagCommit(ctx, repo, tag)
	if err != nil {
		return Release{}, explain(err, what, "the repository has no such tag")
	}

	if !forge.FullSHA(commit.SHA) {
		return Release{}, fmt.Errorf("%s: the host named no full commit for the tag", what)
	}

	return Release{
		Version: commit.Date.UTC().Format("2006.01.02") + "-" + commit.SHA[:7],
		Tag:     tag,
		Commit:  commit.SHA,
		Digests: assetDigests(found),
	}, nil
}

// open returns the forge that v reads releases from.
func (r *Resolver) open(v manifest.Version) (forge.Forge, string, error) {
	return r.Hosts.Open(strings.TrimSuffix(v.From, "-releases"), v.Repo)
}

// published returns the tags of published releases, and the digests of each
// one's files and its publish time by tag. It skips drafts and prereleases. With
// all false it reads the newest page of releases and reports whether the host
// has more.
func (r *Resolver) published(
	ctx context.Context,
	v manifest.Version,
	all bool,
) ([]string, map[string]map[string]string, map[string]time.Time, bool, error) {
	host, repo, err := r.open(v)
	if err != nil {
		return nil, nil, nil, false, err
	}

	found, more, err := host.Releases(ctx, repo, all)
	if err != nil {
		return nil, nil, nil, false, explain(
			err, "list releases of "+v.Repo, "the repository was not found",
		)
	}

	var tags []string

	digests := map[string]map[string]string{}
	times := map[string]time.Time{}

	for _, release := range found {
		if !release.Draft && !release.Prerelease {
			tags = append(tags, release.Tag)
			digests[release.Tag] = assetDigests(release)
			times[release.Tag] = release.Published
		}
	}

	return tags, digests, times, more, nil
}

// assetDigests maps the download URL of each file of release to the sha256
// that the host reports for it. GitHub reports one for most files uploaded
// since mid 2025, and other hosts report none.
func assetDigests(release forge.Release) map[string]string {
	digests := map[string]string{}

	for _, asset := range release.Assets {
		if asset.Digest != "" {
			digests[asset.URL] = asset.Digest
		}
	}

	return digests
}

// explain names the request in a forge's error. missing says what a missing
// page means for it.
func explain(err error, what, missing string) error {
	if errors.Is(err, forge.ErrNotFound) {
		return fmt.Errorf("%s: %s", what, missing)
	}

	return fmt.Errorf("%s: %w", what, err)
}

// branchHead returns the one release of a branch, which is its newest commit.
// Its version has the form of a moving tag's, such as 2026.09.20-a73243f, and
// its tag is the branch. On a host oku knows it reads the commit from the API,
// which answers in one request and revalidates with an ETag. Elsewhere it
// clones the branch without files.
func (r *Resolver) branchHead(ctx context.Context, v manifest.Version) (Release, error) {
	var refused error

	if server, repo, ok := r.Hosts.OpenURL(v.Repo); ok {
		commit, err := server.TagCommit(ctx, repo, v.Branch)
		if err == nil {
			return branchRelease(v.Branch, commit.SHA, commit.Date)
		}

		refused = err
	}

	release, err := r.cloneHead(ctx, v)
	if err != nil && refused != nil {
		return Release{}, fmt.Errorf("%w, and the host's API said: %w", err, refused)
	}

	return release, err
}

// branchRelease names the release of the commit sha, made at date, on branch.
func branchRelease(branch, sha string, date time.Time) (Release, error) {
	if !forge.FullSHA(sha) || date.IsZero() {
		return Release{}, fmt.Errorf("the newest commit of the branch %s is %q", branch, sha)
	}

	return Release{
		Version: date.UTC().Format("2006.01.02") + "-" + sha[:7],
		Tag:     branch,
		Commit:  sha,
	}, nil
}

// cloneHead reads the newest commit of a branch with git, for a host that
// serves no API oku knows.
func (r *Resolver) cloneHead(ctx context.Context, v manifest.Version) (Release, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return Release{}, errors.New(
			"oku reads a branch of this host with git, so it needs git on PATH",
		)
	}

	what := "read the branch " + v.Branch + " of " + v.Repo

	if err := r.Hosts.Net.CheckURL(ctx, v.Repo); err != nil {
		return Release{}, fmt.Errorf("%s: %w", what, err)
	}

	dir, err := tempdir.Dir("branch")
	if err != nil {
		return Release{}, err
	}
	defer os.RemoveAll(dir)

	clone := gitcmd.Command(
		ctx, "clone", "--quiet", "--bare", "--depth", "1", "--filter=tree:0",
		"--single-branch", "--branch", v.Branch, "--", v.Repo, dir,
	)

	if out, err := clone.CombinedOutput(); err != nil {
		return Release{}, fmt.Errorf("%s: %w: %s", what, err, strings.TrimSpace(string(out)))
	}

	// git log would fetch the commit's tree, which the clone left out, and so
	// ask the host a second time. for-each-ref reads only the commit.
	out, err := exec.CommandContext(
		ctx, "git", "-C", dir, "for-each-ref", "--format=%(objectname) %(committerdate:unix)",
		"refs/heads/"+v.Branch,
	).Output()
	if err != nil {
		return Release{}, fmt.Errorf("%s: %w", what, err)
	}

	sha, seconds, _ := strings.Cut(strings.TrimSpace(string(out)), " ")

	unix, err := strconv.ParseInt(seconds, 10, 64)
	if err != nil {
		return Release{}, fmt.Errorf("%s: git printed %q for its newest commit", what, out)
	}

	release, err := branchRelease(v.Branch, sha, time.Unix(unix, 0))
	if err != nil {
		return Release{}, fmt.Errorf("%s: %w", what, err)
	}

	return release, nil
}

// tags lists the tags of the repository at url. On a host oku knows it reads
// them from the API, which revalidates with an ETag. On any other host, when
// that host gives an error, and when it lists no tag at all, it asks git.
func (r *Resolver) tags(ctx context.Context, url string) ([]string, error) {
	var refused error

	if server, repo, ok := r.Hosts.OpenURL(url); ok {
		tags, err := server.Tags(ctx, repo)
		if err == nil && len(tags) > 0 {
			return tags, nil
		}

		refused = err
	}

	if err := r.Hosts.Net.CheckURL(ctx, url); err != nil {
		return nil, fmt.Errorf("list tags of %s: %w", url, err)
	}

	tags, err := gitTags(ctx, url)
	if err != nil && refused != nil {
		return nil, fmt.Errorf("%w, and the host's API said: %w", err, refused)
	}

	return tags, err
}

func gitTags(ctx context.Context, url string) ([]string, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return nil, errors.New(
			"oku reads the tags of this host with git, so it needs git on PATH",
		)
	}

	cmd := gitcmd.Command(ctx, "ls-remote", "--tags", "--refs", "--", url)

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list tags of %s: %w", url, err)
	}

	var tags []string

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if _, name, ok := strings.Cut(line, "refs/tags/"); ok {
			tags = append(tags, name)
		}
	}

	return tags, nil
}

// Compare orders two versions by their dot-separated numbers, so 1.10.0 is newer
// than 1.9.0. A version with a "-" suffix, such as 2.0.0-rc1, is older than the
// same version without one. Two suffixes compare piece by piece, and a piece
// that is a number compares as one, so 7.1.2-31 is newer than 7.1.2-9 and rc10
// is newer than rc9. A number with letters behind it compares as the number
// first, so 1.9rc2 is older than 1.26. When the numbers are equal, 1.26rc1 is
// older than 1.26 because rc is a prerelease word, and 1.1.1w is newer than
// 1.1.1 because w is not. It returns -1, 0 or 1.
func Compare(a, b string) int {
	coreA, preA, _ := strings.Cut(a, "-")
	coreB, preB, _ := strings.Cut(b, "-")

	partsA, partsB := strings.Split(coreA, "."), strings.Split(coreB, ".")

	// A part that one version lacks is 0, so 1.2 is 1.2.0.
	for i := range max(len(partsA), len(partsB)) {
		x, y := "0", "0"
		if i < len(partsA) {
			x = partsA[i]
		}

		if i < len(partsB) {
			y = partsB[i]
		}

		if order := comparePart(x, y); order != 0 {
			return order
		}
	}

	switch {
	case preA == "" && preB != "":
		return 1
	case preA != "" && preB == "":
		return -1
	default:
		return compareSuffix(preA, preB)
	}
}

// comparePart orders two dot-separated parts of a version.
func comparePart(x, y string) int {
	numX, tailX := splitNumber(x)
	numY, tailY := splitNumber(y)

	nx, errX := strconv.Atoi(numX)
	ny, errY := strconv.Atoi(numY)

	switch {
	case errX != nil || errY != nil:
		return strings.Compare(x, y)
	case nx != ny:
		return cmp.Compare(nx, ny)
	case tailX == "" && tailY == "":
		return 0
	case tailX == "":
		return tailRank(tailY)
	case tailY == "":
		return -tailRank(tailX)
	default:
		return compareSuffix(tailX, tailY)
	}
}

// splitNumber cuts s behind its leading digits, so "9rc2" is "9", "rc2".
func splitNumber(s string) (number, tail string) {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}

	return s[:i], s[i:]
}

// tailRank compares a bare number to the same number with tail behind it. It
// returns 1 when tail is a prerelease word, and -1 for any other letters.
func tailRank(tail string) int {
	if prerelease.MatchString(tail) {
		return 1
	}

	return -1
}

// prerelease matches a word that marks a version as a prerelease, such as the
// rc in 1.26rc1 or 2.0.0-rc.1, the next or canary of npm, a Maven milestone as
// in 3.0.0-M1, and the a1 or b1 of Python as in 2.0.0b1.
var prerelease = regexp.MustCompile(
	`(?i)(^|[^a-z])(rc|alpha|beta|pre|preview|dev|snapshot|next|canary|nightly|insiders|m\d|a\d|b\d)([^a-z]|$)`,
)

// compareSuffix orders two "-" suffixes. It splits each into runs of digits and
// runs of anything else, and compares run by run.
func compareSuffix(a, b string) int {
	runsA, runsB := runs(a), runs(b)

	for i := range min(len(runsA), len(runsB)) {
		x, y := runsA[i], runsB[i]

		nx, errX := strconv.Atoi(x)
		ny, errY := strconv.Atoi(y)

		switch {
		case errX == nil && errY == nil && nx != ny:
			return cmp.Compare(nx, ny)
		case (errX != nil || errY != nil) && x != y:
			return strings.Compare(x, y)
		}
	}

	return cmp.Compare(len(runsA), len(runsB))
}

// runs splits s where a digit meets another character, so "rc10" is "rc", "10".
func runs(s string) []string {
	var out []string

	start := 0

	for i := 1; i <= len(s); i++ {
		if i == len(s) || isDigit(s[i]) != isDigit(s[i-1]) {
			out = append(out, s[start:i])
			start = i
		}
	}

	return out
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
