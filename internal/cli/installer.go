package cli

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

// InstallOptions is the part of Options that an install reads. Tests set it to
// replace the hosts that oku asks, the clock and the checks of this machine.
type InstallOptions struct {
	// Now replaces time.Now where oku measures how old a release is.
	Now func() time.Time
	// Host replaces how oku checks the requirements of [host] on this machine.
	// Tests set it.
	Host *host.System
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

// hostSystem returns the package manager of this machine and how to query it, or
// opts.Host when a test set that.
func (opts InstallOptions) hostSystem() host.System {
	if opts.Host != nil {
		return *opts.Host
	}

	return host.Detect()
}

// hostHere keeps the requirements whose when matches this machine.
func hostHere(reqs []host.Requirement) []host.Requirement {
	return slices.DeleteFunc(slices.Clone(reqs), func(r host.Requirement) bool {
		return !r.When.Here()
	})
}

// installer has what an install needs. That is where oku keeps its files, which
// list is in use, and the connections to the hosts.
type installer struct {
	config string
	cache  string
	// root is the directory that contains the store. It is the data directory, or
	// the shared root from "oku setup --system".
	root string
	// project is the directory of the project list in use, or empty for the
	// global list.
	project string
	// runtimes holds the [runtimes] of the list in use and its includes, after a
	// command loaded it. config.toml's [runtimes] is the fallback.
	runtimes map[string]manifest.Dep
	// hosts opens forges, with the addresses that tests give.
	hosts forge.Hosts
	// net is where oku may connect, from config.toml.
	net netpolicy.Policy
	// transport carries lookups, and storeTransport carries store downloads.
	// loadEnv makes each once, so the requests of a command reuse connections.
	transport, storeTransport http.RoundTripper
	// forgeHosts are the [forge] hosts of config.toml.
	forgeHosts map[string]string
	// sigstore checks Sigstore bundles. It loads its trust root once.
	sigstore *sigstore.Verifier
	// osvClient asks OSV whether a package is malicious.
	osvClient osv.Client
}

func (e installer) listDir() string {
	if e.project != "" {
		return e.project
	}

	return e.config
}

func (e installer) listPath() string {
	return filepath.Join(e.listDir(), list.FileName)
}

func (e installer) lockPath() string {
	return filepath.Join(e.listDir(), lock.FileName)
}

func (e installer) store() *store.Store {
	s := store.New(e.root, e.cache, e.net, e.storeTransport)
	s.Private = e.hosts.GitHubAsset

	// The revalidating client answers from what the command already read, so the
	// install does not ask again for the attestations that inference read.
	api := e.hosts
	api.Answers = filepath.Join(e.cache, "api")
	api.HTTP = forge.Revalidating(api.Answers, e.transport)
	s.Sigstore, s.Attestations = e.sigstore, api.GitHubAttestations
	s.OSV = &e.osvClient

	return s
}

func (e installer) fetcher(opts InstallOptions) *ref.Fetcher {
	f := ref.NewFetcher(e.cache, e.net, e.transport)
	f.Hosts.GitHubAPI, f.Hosts.GitHubRaw = opts.GitHubAPI, opts.GitHubRaw
	// The resolver takes these hosts. It reads a git URL on github.com through
	// the API, so a test's github.com belongs here too.
	f.Hosts.GitHubWeb = opts.GitHubWeb
	f.Hosts.Trusted = e.forgeHosts

	return f
}

func (e installer) resolver(opts InstallOptions) *resolve.Resolver {
	return e.resolverAged(opts, 0)
}

// resolverAged is a resolver that passes over versions released less than age
// ago.
func (e installer) resolverAged(opts InstallOptions, age time.Duration) *resolve.Resolver {
	return &resolve.Resolver{
		Hosts: e.fetcher(opts).Hosts, NPM: opts.NPMRegistry, PyPI: opts.PyPIIndex,
		GoProxy: opts.GoProxy, Crates: opts.CratesAPI, CrateDownloads: opts.CrateDownloads,
		MinAge: age, Now: opts.Now,
	}
}

func (e installer) osv(opts InstallOptions) osv.Client {
	return osv.Client{Base: cmp.Or(opts.OSVAPI, e.osvClient.Base, osv.API), HTTP: e.hosts.HTTP}
}

func (e installer) inferrer(opts InstallOptions) *infer.Inferrer {
	return &infer.Inferrer{
		Hosts: e.fetcher(opts).Hosts,
		Inspect: func(ctx context.Context, url string, auth forge.Auth) ([]infer.File, error) {
			return e.store().As(auth).Inspect(ctx, url)
		},
		Checksum: func(ctx context.Context, url, fileName string, auth forge.Auth) (string, error) {
			return e.store().As(auth).PublishedSHA256(ctx, url, fileName)
		},
		Download: func(ctx context.Context, url string, auth forge.Auth) ([]byte, error) {
			return e.store().As(auth).ReadSmall(ctx, url)
		},
	}
}

func (e installer) configPath() string {
	return filepath.Join(e.config, source.FileName)
}

// substitute fills the store path prefix from the user's caches. It reports
// whether the path is now in the store, and the entries it ignored.
func (e installer) substitute(ctx context.Context, prefix string) (bool, []string, error) {
	config, err := source.Read(e.configPath())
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
			return false, nil, fmt.Errorf("trusted key %s in %s: %w", text, e.configPath(), err)
		}

		keys = append(keys, key)
	}

	return e.store().Substitute(ctx, prefix, config.Caches, keys)
}
