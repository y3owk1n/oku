package install

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"time"

	"aead.dev/minisign"

	"github.com/y3owk1n/oku/internal/forge"
	"github.com/y3owk1n/oku/internal/host"
	"github.com/y3owk1n/oku/internal/infer"
	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/lock"
	"github.com/y3owk1n/oku/internal/manifest"
	"github.com/y3owk1n/oku/internal/netpolicy"
	"github.com/y3owk1n/oku/internal/osv"
	"github.com/y3owk1n/oku/internal/ref"
	"github.com/y3owk1n/oku/internal/resolve"
	"github.com/y3owk1n/oku/internal/sigstore"
	"github.com/y3owk1n/oku/internal/source"
	"github.com/y3owk1n/oku/internal/store"
)

// Options changes how an install works. Tests set it to replace the hosts that
// oku asks, the clock and the checks of this machine.
type Options struct {
	// Now replaces time.Now where oku measures how old a release is.
	Now func() time.Time
	// Host replaces how oku checks the requirements of [host] on this machine.
	// Tests set it.
	Host *host.System
	// StallAfter replaces how long a server may send nothing in the middle of a
	// download when set.
	StallAfter time.Duration
	// OSVAPI replaces the address of the OSV database when set.
	OSVAPI string
	// GitHubAPI, GitHubRaw and GitHubWeb replace the github.com URLs when set.
	GitHubAPI string
	GitHubRaw string
	GitHubWeb string
	// FileDownloads lets a manifest from any ref download from a file:// URL. The
	// tests serve their downloads that way.
	FileDownloads bool
	// NPMRegistry replaces the URL of the npm registry when set.
	NPMRegistry string
	// PyPIIndex replaces the URL of the Python Package Index when set.
	PyPIIndex string
	// GoProxy replaces the URL of the Go module proxy when set.
	GoProxy string
	// CratesAPI and CrateDownloads replace the URLs of the crates.io API and of
	// its downloads when set.
	CratesAPI, CrateDownloads string
	// CaskAPI replaces the URL of the Homebrew API when set.
	CaskAPI string
}

// HostSystem returns the package manager of this machine and how to query it, or
// opts.Host when a test set that.
func (opts Options) HostSystem() host.System {
	if opts.Host != nil {
		return *opts.Host
	}

	return host.Detect()
}

// HostHere keeps the requirements whose when matches this machine.
func HostHere(reqs []host.Requirement) []host.Requirement {
	return slices.DeleteFunc(slices.Clone(reqs), func(r host.Requirement) bool {
		return !r.When.Here()
	})
}

// Installer has what an install needs. That is where oku keeps its files, which
// list is in use, and the connections to the hosts.
type Installer struct {
	Config string
	Cache  string
	// Root is the directory that contains the store. It is the data directory, or
	// the shared root from "oku setup --system".
	Root string
	// Project is the directory of the project list in use, or empty for the
	// global list.
	Project string
	// Runtimes holds the [runtimes] of the list in use and its includes, after a
	// command loaded it. config.toml's [runtimes] is the fallback.
	Runtimes map[string]manifest.Dep
	// Hosts opens forges, with the addresses that tests give.
	Hosts forge.Hosts
	// Net is where oku may connect, from config.toml.
	Net netpolicy.Policy
	// Transport carries lookups, and StoreTransport carries store downloads.
	// loadEnv makes each once, so the requests of a command reuse connections.
	Transport, StoreTransport http.RoundTripper
	// StallAfter replaces how long a download waits for more bytes when set.
	StallAfter time.Duration
	// ForgeHosts are the [forge] hosts of config.toml.
	ForgeHosts map[string]string
	// Sigstore checks Sigstore bundles. It loads its trust root once.
	Sigstore *sigstore.Verifier
	// OSVClient asks OSV whether a package is malicious.
	OSVClient osv.Client
}

// ListDir is the directory of the list in use.
func (e Installer) ListDir() string {
	if e.Project != "" {
		return e.Project
	}

	return e.Config
}

// ListPath is the oku.toml in use.
func (e Installer) ListPath() string {
	return filepath.Join(e.ListDir(), list.FileName)
}

// LockPath is the oku.lock beside the list in use.
func (e Installer) LockPath() string {
	return filepath.Join(e.ListDir(), lock.FileName)
}

// Store returns the store that packages go to.
func (e Installer) Store() *store.Store {
	s := store.New(e.Root, e.Cache, e.Net, e.StoreTransport)
	s.Private = e.Hosts.GitHubAsset

	if e.StallAfter != 0 {
		s.StallAfter = e.StallAfter
	}

	// The revalidating client answers from what the command already read, so the
	// install does not ask again for the attestations that inference read.
	api := e.Hosts
	api.Answers = filepath.Join(e.Cache, "api")
	api.HTTP = forge.Revalidating(api.Answers, e.Transport)
	s.Sigstore, s.Attestations = e.Sigstore, api.GitHubAttestations
	s.OSV = &e.OSVClient

	return s
}

// Fetcher returns what reads manifests and other files from refs.
func (e Installer) Fetcher(opts Options) *ref.Fetcher {
	f := ref.NewFetcher(e.Cache, e.Net, e.Transport)
	f.Hosts.GitHubAPI, f.Hosts.GitHubRaw = opts.GitHubAPI, opts.GitHubRaw
	// The resolver takes these hosts. It reads a git URL on github.com through
	// the API, so a test's github.com belongs here too.
	f.Hosts.GitHubWeb = opts.GitHubWeb
	f.Hosts.Trusted = e.ForgeHosts
	// The lock of a project came with it. The global lock is the user's own.
	f.CheckPins = e.Project != ""

	return f
}

// Resolver returns what lists the versions of a package. It has no minimum age.
func (e Installer) Resolver(opts Options) *resolve.Resolver {
	return e.ResolverAged(opts, 0)
}

// ResolverAged is a resolver that passes over versions released less than age
// ago.
func (e Installer) ResolverAged(opts Options, age time.Duration) *resolve.Resolver {
	return &resolve.Resolver{
		Hosts: e.Fetcher(opts).Hosts, NPM: opts.NPMRegistry, PyPI: opts.PyPIIndex,
		GoProxy: opts.GoProxy, Crates: opts.CratesAPI, CrateDownloads: opts.CrateDownloads,
		MinAge: age, Now: opts.Now,
	}
}

// OSV returns the client that asks OSV whether a version is malicious.
func (e Installer) OSV(opts Options) osv.Client {
	return osv.Client{Base: cmp.Or(opts.OSVAPI, e.OSVClient.Base, osv.API), HTTP: e.Hosts.HTTP}
}

// Inferrer returns what writes a manifest from the files of a release.
func (e Installer) Inferrer(opts Options) *infer.Inferrer {
	return &infer.Inferrer{
		Hosts: e.Fetcher(opts).Hosts,
		Inspect: func(ctx context.Context, url string, auth forge.Auth) ([]infer.File, error) {
			return e.Store().As(auth).Inspect(ctx, url)
		},
		Checksum: func(ctx context.Context, url, fileName string, auth forge.Auth) (string, error) {
			return e.Store().As(auth).PublishedSHA256(ctx, url, fileName)
		},
		Download: func(ctx context.Context, url string, auth forge.Auth) ([]byte, error) {
			return e.Store().As(auth).ReadSmall(ctx, url)
		},
	}
}

// ConfigPath is the path of config.toml.
func (e Installer) ConfigPath() string {
	return filepath.Join(e.Config, source.FileName)
}

// substitute fills the store path prefix from the user's caches. It reports
// whether the path is now in the store, and the entries it ignored.
func (e Installer) substitute(ctx context.Context, prefix string) (bool, []string, error) {
	config, err := source.Read(e.ConfigPath())
	if err != nil {
		return false, nil, err
	}

	if len(config.Caches) == 0 {
		return false, nil, nil
	}

	keys := make([]minisign.PublicKey, 0, len(config.TrustedKeys))

	for _, text := range config.TrustedKeys {
		var key minisign.PublicKey
		if err := key.UnmarshalText([]byte(text)); err != nil {
			return false, nil, fmt.Errorf("trusted key %s in %s: %w", text, e.ConfigPath(), err)
		}

		keys = append(keys, key)
	}

	return e.Store().Substitute(ctx, prefix, config.Caches, keys)
}
