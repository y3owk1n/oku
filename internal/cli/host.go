package cli

import (
	"io"
	"maps"
	"slices"

	"github.com/y3owk1n/oku/internal/host"
	"github.com/y3owk1n/oku/internal/install"
)

// hostOf returns the [host] requirements of the package name and its deps.
// Each one is named after the package and listed once.
func hostOf(name string, got install.Result) []host.Requirement {
	var reqs []host.Requirement

	for _, r := range got.Host {
		r.Package = name
		if !slices.ContainsFunc(reqs, func(have host.Requirement) bool { return sameChecks(have, r) }) {
			reqs = append(reqs, r)
		}
	}

	return reqs
}

// jobsHost returns the [host] requirements of the packages that jobs installed.
func jobsHost(jobs []*job) []host.Requirement {
	var reqs []host.Requirement

	for _, j := range jobs {
		if j.err == nil && !j.got.LockOnly {
			reqs = append(reqs, hostOf(j.name, j.got)...)
		}
	}

	return reqs
}

// missingHost checks reqs once for each set of checks that several packages
// share. It returns a line for each requirement the machine lacks, and one for
// each that oku cannot check here.
func missingHost(opts Options, reqs []host.Requirement) (lacking, unchecked []string, err error) {
	type group struct {
		req host.Requirement
		by  []string
	}

	var groups []group

	for _, r := range reqs {
		i := slices.IndexFunc(groups, func(g group) bool { return sameChecks(g.req, r) })
		if i < 0 {
			groups = append(groups, group{req: r})
			i = len(groups) - 1
		}

		if r.Package != "" && !slices.Contains(groups[i].by, r.Package) {
			groups[i].by = append(groups[i].by, r.Package)
		}
	}

	system := opts.HostSystem()

	for _, g := range groups {
		missing, err := system.Check([]host.Requirement{g.req})
		if err != nil {
			return nil, nil, err
		}

		slices.Sort(g.by)

		for _, m := range missing {
			if m.Unchecked {
				unchecked = append(unchecked, m.Line(g.by))
			} else {
				lacking = append(lacking, m.Line(g.by))
			}
		}
	}

	return lacking, unchecked, nil
}

// sameChecks reports whether a and b check the same things, whoever names them.
func sameChecks(a, b host.Requirement) bool {
	return a.Name == b.Name && a.Command == b.Command && a.Path == b.Path &&
		a.Install == b.Install && maps.Equal(a.Packages, b.Packages)
}

// tellMissing warns about each requirement of reqs that the machine lacks.
// oku never installs one, so a sync goes on without it.
func tellMissing(w io.Writer, opts Options, reqs []host.Requirement) error {
	lacking, unchecked, err := missingHost(opts, reqs)
	if err != nil {
		return err
	}

	for _, line := range append(lacking, unchecked...) {
		warn(w, "%s", line)
	}

	return nil
}
