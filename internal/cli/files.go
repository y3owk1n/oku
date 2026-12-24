package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/y3owk1n/oku/internal/expose"
	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/profile"
	"github.com/y3owk1n/oku/internal/render"
)

// listedFile is one [files] entry of the merged list.
type listedFile struct {
	file list.File
	// dir is the directory of the list that declares the entry, where a relative
	// link source starts.
	dir string
	// remote is where a list from a repo was read, and repoDir its directory in
	// the repo. dir is empty for it until placeTrees puts the repo in the store.
	remote  *remoteList
	repoDir string
}

// pkgPrefix starts a link source inside a package of the list.
const pkgPrefix = "{{pkg."

// locations returns the variables a target may start with on this OS.
func (e env) locations() (map[string]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	// e.config is "<config home>/oku", and e.data likewise.
	vars := map[string]string{
		"home": home, "config": filepath.Dir(e.config), "data": filepath.Dir(e.data),
	}

	if runtime.GOOS == "windows" {
		vars["appdata"] = os.Getenv("APPDATA")
		vars["localappdata"] = os.Getenv("LOCALAPPDATA")
	}

	return vars, nil
}

// target expands the location variable that written starts with, and the
// variables of the list in the rest of it.
func target(written string, locations, vars map[string]string) (string, error) {
	variable, isVariable := strings.CutPrefix(written, "{{")

	name, rest, closed := strings.Cut(variable, "}}")
	if !isVariable || !closed {
		return "", errors.New("a target starts with a location such as {{home}}")
	}

	base, known := locations[name]

	switch {
	case !known && (name == "appdata" || name == "localappdata"):
		return "", fmt.Errorf(
			"{{%s}} exists on Windows only, add when = { os = \"windows\" } to the entry", name,
		)
	case !known:
		return "", fmt.Errorf(
			"{{%s}} is not a location, use {{home}}, {{config}}, {{data}}, {{appdata}} or {{localappdata}}",
			name,
		)
	case strings.Trim(rest, `/\`) == "":
		return "", fmt.Errorf("the target is {{%s}} itself, name a path inside it", name)
	}

	rest, err := render.Text(rest, vars, "the target")
	if err != nil {
		return "", err
	}

	// A list's variables fill in the rest, so ".." there, typed or from a
	// variable, could name a file outside the location.
	rel := strings.TrimLeft(filepath.FromSlash(rest), `/\`)
	if !filepath.IsLocal(rel) {
		return "", fmt.Errorf("the target %s leads outside {{%s}}", written, name)
	}

	return filepath.Join(base, rel), nil
}

// linkSource returns the absolute path a link entry points at.
func linkSource(f listedFile, pkgs []profile.Package) (string, error) {
	source := f.file.Link

	variable, inPackage := strings.CutPrefix(source, pkgPrefix)

	if name, rest, closed := strings.Cut(variable, "}}"); inPackage && closed {
		files, err := packageFiles(name, pkgs)
		if err != nil {
			return "", err
		}

		rel := strings.TrimLeft(filepath.FromSlash(rest), `/\`)
		if !filepath.IsLocal(rel) {
			return "", fmt.Errorf("%s leads outside the package %s", source, name)
		}

		return filepath.Join(files, rel), nil
	}

	if !filepath.IsAbs(source) {
		source = filepath.Join(f.dir, filepath.FromSlash(source))
	}

	return source, nil
}

// reservedVar reports whether a name of [vars] starts the way a package or a
// secret does in a template, which would hide it.
func reservedVar(name string) bool {
	return strings.HasPrefix(name, "pkg.") || strings.HasPrefix(name, secretPrefix)
}

// packageFiles returns the directory that holds the files of the package name,
// which {{pkg.<name>}} stands for.
func packageFiles(name string, pkgs []profile.Package) (string, error) {
	for _, pkg := range pkgs {
		if pkg.Name != name {
			continue
		}

		// An artifact's download is unpacked under "pkg". A build puts its files
		// at the top of the store path.
		files := filepath.Join(pkg.StorePath, "pkg")
		if _, err := os.Stat(files); err != nil {
			files = pkg.StorePath
		}

		return files, nil
	}

	return "", fmt.Errorf("%s is not a package of the list on this machine", name)
}

// content returns what a generation holds for a text, a render or a secret
// entry: the bytes with the variables filled in, and the secrets they use. A
// secret stays a placeholder, because a generation never holds its value.
func content(
	f listedFile,
	vars map[string]string,
	secrets map[string]listedSecret,
	pkgs []profile.Package,
) (string, []profile.SecretRef, error) {
	if f.file.Secret != "" {
		ref, err := secretRef(inline, listedSecret{
			secret: list.Secret{File: f.file.Secret, Key: f.file.Key}, dir: f.dir,
		})
		if err != nil {
			return "", nil, fmt.Errorf("files.%q: %w", f.file.Target, err)
		}

		return placeholder(inline), []profile.SecretRef{ref}, nil
	}

	text, origin := f.file.Text, fmt.Sprintf("files.%q", f.file.Target)

	if !f.file.HasText {
		origin = f.file.Render
		if !filepath.IsAbs(origin) {
			origin = filepath.Join(f.dir, filepath.FromSlash(origin))
		}

		template, err := os.ReadFile(origin)
		if err != nil {
			return "", nil, fmt.Errorf("files.%q: %w", f.file.Target, err)
		}

		text = string(template)
	}

	var refs []profile.SecretRef

	text, err := render.Fill(text, origin, func(name string) (string, error) {
		if pkgName, isPackage := strings.CutPrefix(name, "pkg."); isPackage {
			return packageFiles(pkgName, pkgs)
		}

		secretName, isSecret := strings.CutPrefix(name, secretPrefix)
		if !isSecret {
			value, set := vars[name]
			if !set {
				return "", fmt.Errorf("%s is not set in [vars]", name)
			}

			return value, nil
		}

		listed, set := secrets[secretName]
		if !set {
			return "", fmt.Errorf("%s is not in [secrets]", secretName)
		}

		if !slices.ContainsFunc(
			refs,
			func(r profile.SecretRef) bool { return r.Name == secretName },
		) {
			ref, err := secretRef(secretName, listed)
			if err != nil {
				return "", err
			}

			refs = append(refs, ref)
		}

		return placeholder(secretName), nil
	})

	return text, refs, err
}

// parentMode is the mode of a directory that placing f has to create. A file
// that only the user may read, or that holds a secret, gets a directory that
// only the user may open, because ssh and other programs refuse a key in a directory
// that others can read.
func parentMode(f profile.File) fs.FileMode {
	if len(f.Secrets) > 0 || (f.Mode != 0 && f.Mode&0o077 == 0) {
		return 0o700
	}

	return 0o755
}

// templateVars returns the locations of this OS, and the names that a target,
// a template or a setting may fill in, which are the locations and the list's
// [vars].
func (e env) templateVars(listVars map[string]string) (locations, vars map[string]string, err error) {
	locations, err = e.locations()
	if err != nil {
		return nil, nil, err
	}

	// A template may name a location too, such as {{data}} for a path into oku's
	// profile.
	vars = maps.Clone(locations)

	for name, value := range listVars {
		if _, taken := locations[name]; taken {
			return nil, nil, fmt.Errorf("vars.%s has the name of a location, pick another name", name)
		}

		if reservedVar(name) {
			return nil, nil, fmt.Errorf("vars.%s starts like {{pkg.<name>}} or {{secret.<name>}}, pick another name", name)
		}

		vars[name] = value
	}

	return locations, vars, nil
}

// resolveFiles turns the [files] of the merged list into the files of a
// generation that holds pkgs. It changes nothing.
func (e env) resolveFiles(
	listed []listedFile,
	locations, vars map[string]string,
	secrets map[string]listedSecret,
	pkgs []profile.Package,
) ([]profile.File, error) {
	owners := map[string]string{}

	var files []profile.File

	for _, f := range listed {
		if !f.file.When.Here() {
			continue
		}

		path, err := target(f.file.Target, locations, vars)
		if err != nil {
			return nil, fmt.Errorf("files.%q: %w", f.file.Target, err)
		}

		if other, taken := owners[path]; taken {
			return nil, fmt.Errorf("files.%q and files.%q are both %s", other, f.file.Target, path)
		}

		owners[path] = f.file.Target

		if f.file.Link == "" {
			entryVars := vars

			if len(f.file.Vars) > 0 {
				entryVars = maps.Clone(vars)

				for name, value := range f.file.Vars {
					if _, taken := locations[name]; taken {
						return nil, fmt.Errorf(
							"files.%q: vars.%s has the name of a location, pick another name",
							f.file.Target, name,
						)
					}

					if reservedVar(name) {
						return nil, fmt.Errorf(
							"files.%q: vars.%s starts like {{pkg.<name>}} or {{secret.<name>}}, pick another name",
							f.file.Target, name,
						)
					}

					entryVars[name] = value
				}
			}

			text, refs, err := content(f, entryVars, secrets, pkgs)
			if err != nil {
				return nil, err
			}

			// A file that holds a secret is for the user alone unless the list says
			// otherwise.
			mode := f.file.Mode
			if len(refs) > 0 && mode == 0 {
				mode = 0o600
			}

			sum := sha256.Sum256([]byte(path))

			files = append(files, profile.File{
				Target:  path,
				Content: hex.EncodeToString(sum[:])[:12] + "-" + filepath.Base(path),
				Mode:    mode,
				Hash:    sealedHash(text, refs, mode),
				Text:    []byte(text),
				Secrets: refs,
			})

			continue
		}

		source, err := linkSource(f, pkgs)
		if err != nil {
			return nil, fmt.Errorf("files.%q: %w", f.file.Target, err)
		}

		info, err := os.Stat(source)
		if err != nil {
			return nil, fmt.Errorf(
				"files.%q: the link source %s does not exist",
				f.file.Target,
				source,
			)
		}

		linked := profile.File{Target: path, Link: source}

		// Windows copies a linked file, so the generation records which bytes.
		if runtime.GOOS == "windows" && !info.IsDir() {
			if linked.Hash, err = expose.FileHash(source); err != nil {
				return nil, fmt.Errorf("files.%q: %w", f.file.Target, err)
			}
		}

		files = append(files, linked)
	}

	return files, nil
}

// placeTrees puts the files of each repo whose list holds [files] or [secrets]
// in the store, at the commit oku read the list at, and points the entries at
// them. A link then leads into the store, which gc keeps while a generation
// holds it.
func (e env) placeTrees(
	ctx context.Context,
	opts Options,
	files []listedFile,
	secrets map[string]listedSecret,
) error {
	trees := map[string]string{}

	tree := func(remote *remoteList) (string, error) {
		key := remote.ref.String() + "@" + remote.got.Commit
		if dir, done := trees[key]; done {
			return dir, nil
		}

		repo := remote.ref
		repo.Fragment = ""

		sum := sha256.Sum256([]byte(repo.String() + "@" + remote.got.Commit))
		name := path.Base(repo.Location) + "-" + remote.got.Commit[:min(12, len(remote.got.Commit))] +
			"-" + hex.EncodeToString(sum[:])[:16]

		dir, err := e.store().Tree(name, func() ([]byte, int, error) {
			return e.fetcher(opts.InstallOptions).Archive(ctx, remote.ref, remote.got.Commit)
		})
		if err != nil {
			return "", err
		}

		trees[key] = dir

		return dir, nil
	}

	for i, f := range files {
		if f.remote == nil {
			continue
		}

		dir, err := tree(f.remote)
		if err != nil {
			return fmt.Errorf("files.%q: %w", f.file.Target, err)
		}

		files[i].dir = filepath.Join(dir, filepath.FromSlash(f.repoDir))
	}

	for name, s := range secrets {
		if s.remote == nil {
			continue
		}

		dir, err := tree(s.remote)
		if err != nil {
			return fmt.Errorf("secrets.%s: %w", name, err)
		}

		s.dir = filepath.Join(dir, filepath.FromSlash(s.repoDir))
		secrets[name] = s
	}

	return nil
}
