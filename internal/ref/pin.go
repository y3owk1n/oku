package ref

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/y3owk1n/oku/internal/forge"
)

// checkPin fails when commit is not on the default branch of the repo of r. A
// lock that came with a project could otherwise name a commit of a fork, and
// oku would read a manifest that the owner of the repo never published.
func (f *Fetcher) checkPin(ctx context.Context, r Ref, commit string) error {
	if !f.CheckPins {
		return nil
	}

	record := f.pinRecord(r, commit)
	if _, err := os.Stat(record); err == nil {
		// gc goes by the time on the record, as it does for an answer.
		now := time.Now()
		_ = os.Chtimes(record, now, now)

		return nil
	}

	on, err := f.onDefault(ctx, r, commit)
	if err != nil && !errors.Is(err, forge.ErrNotFound) {
		return fmt.Errorf("check that commit %s is on the default branch of %s: %w", commit, r.Location, err)
	}

	if !on {
		return fmt.Errorf(
			"oku.lock pins commit %s of %s, which is not on its default branch\n"+
				"it may come from a fork, or the repo rewrote its history\n"+
				"run `oku update` to pin the newest commit of the branch",
			commit, r.Location,
		)
	}

	f.pinned(r, commit)

	return nil
}

// pinned records that commit is on the default branch of the repo of r. A
// record only saves requests, so a failed write is not an error.
func (f *Fetcher) pinned(r Ref, commit string) {
	if f.CheckPins && forge.FullSHA(commit) && os.MkdirAll(f.Found, 0o755) == nil {
		_ = os.WriteFile(f.pinRecord(r, commit), nil, 0o644)
	}
}

func (f *Fetcher) pinRecord(r Ref, commit string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{r.Scheme, r.Location, commit}, "\n")))

	return filepath.Join(f.Found, "pin-"+hex.EncodeToString(sum[:]))
}

// onDefault reports whether commit is on the default branch of the repo of r. It
// asks the API of the host. For a host whose API oku does not know, it fetches
// the commits of that branch with git, without their files.
func (f *Fetcher) onDefault(ctx context.Context, r Ref, commit string) (bool, error) {
	if r.Kind == Forge {
		host, repo, err := f.Hosts.Open(r.Scheme, r.Location)
		if err != nil {
			return false, err
		}

		return host.OnDefault(ctx, repo, commit)
	}

	if host, repo, ok := f.Hosts.OpenURL(r.Location); ok {
		return host.OnDefault(ctx, repo, commit)
	}

	if err := f.Hosts.Net.CheckURL(ctx, r.Location); err != nil {
		return false, err
	}

	dir, err := os.MkdirTemp("", "oku-history-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(dir)

	if err := git(ctx, dir, "init", "--quiet"); err != nil {
		return false, err
	}

	if err := git(ctx, dir, "fetch", "--quiet", "--no-tags", "--filter=tree:0", "--", r.Location, "HEAD"); err != nil {
		return false, err
	}

	// Git fails for a commit that the branch does not have, and for one that it
	// does not know at all.
	return git(ctx, dir, "merge-base", "--is-ancestor", commit, "FETCH_HEAD") == nil, nil
}
