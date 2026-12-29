package cli

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"runtime"
	"slices"
	"strings"

	"github.com/y3owk1n/oku/internal/expose"
	"github.com/y3owk1n/oku/internal/jsonfile"
	"github.com/y3owk1n/oku/internal/list"
	"github.com/y3owk1n/oku/internal/profile"
	"github.com/y3owk1n/oku/internal/render"
	"github.com/y3owk1n/oku/internal/settings"
)

// settingsStore returns where settings go on this machine, and the name of the
// list's table that it serves.
func settingsStore(opts Options) (settings.Store, string) {
	if opts.Settings != nil {
		return opts.Settings, "defaults"
	}

	return settings.OS()
}

// stores finds where the setting of a domain lives. That is a JSON file, or os,
// which is nil on an OS whose settings oku cannot write.
type stores struct{ os settings.Store }

func settingStores(opts Options) stores {
	store, _ := settingsStore(opts)

	return stores{store}
}

// of returns the store of domain, or nil when this OS has none.
func (s stores) of(domain string) settings.Values {
	if strings.HasPrefix(domain, jsonfile.Prefix) {
		return jsonfile.Store{}
	}

	if s.os == nil {
		return nil
	}

	return s.os
}

// readable reports whether this machine can read the settings of domain.
func (s stores) readable(domain string) bool {
	return strings.HasPrefix(domain, jsonfile.Prefix) || s.os != nil && s.os.Unavailable() == ""
}

// settingDomain is how oku names domain to the user.
func settingDomain(domain string) string { return strings.TrimPrefix(domain, jsonfile.Prefix) }

// settingName is how oku names s to the user, and in the ledger.
func settingName(s profile.Setting) string { return settingDomain(s.Domain) + " " + s.Key }

// checkMerges returns an error when oku cannot edit the JSON file of a merged key
// that the change is about to write, in set, or to remove, in leaving. It runs
// before the change starts.
func checkMerges(set, leaving []expose.Item) error {
	check := func(items []expose.Item, passes func(expose.Item, string) bool) error {
		for _, item := range items {
			if !strings.HasPrefix(item.Domain, jsonfile.Prefix) {
				continue
			}

			err := jsonfile.Check(item.Domain, item.Key)

			var blocked *jsonfile.NotObjectError
			if err != nil && (!errors.As(err, &blocked) || !passes(item, blocked.Pointer)) {
				return err
			}
		}

		return nil
	}

	// The change may remove the value that is in the way.
	if err := check(set, func(item expose.Item, pointer string) bool {
		return slices.ContainsFunc(leaving, func(old expose.Item) bool {
			return old.Domain == item.Domain && old.Key == pointer
		})
	}); err != nil {
		return err
	}

	// A key is gone when the value above it is no longer an object.
	return check(leaving, func(expose.Item, string) bool { return true })
}

// mergeClears reports whether the file at target goes when the change removes
// the merged keys in leaving. That is a file that oku created and that the app
// added nothing to.
func mergeClears(leaving []expose.Item, target string) (bool, error) {
	var keys []string

	for _, item := range leaving {
		if item.Domain == jsonfile.Prefix+target && !item.HadPrior {
			keys = append(keys, item.Key)
		}
	}

	if len(keys) == 0 {
		return false, nil
	}

	return jsonfile.Goes(jsonfile.Prefix+target, keys)
}

// resolveSettings turns the settings tables of the merged list into the settings
// of a generation. A table for another OS is skipped, like a package whose when
// does not match.
func resolveSettings(
	opts Options,
	listed []list.Setting,
	vars map[string]string,
	notice io.Writer,
) ([]profile.Setting, error) {
	store, backend := settingsStore(opts)

	mine := slices.ContainsFunc(listed, func(s list.Setting) bool { return s.Backend == backend })
	if mine && store.Unavailable() != "" {
		warn(notice, "[%s] is skipped, because %s", backend, store.Unavailable())

		return nil, nil
	}

	var wanted []profile.Setting

	for _, s := range listed {
		if s.Backend != backend {
			if opts.Settings == nil && list.Backends[s.Backend] == runtime.GOOS {
				return nil, fmt.Errorf("[%s] is not built yet, so oku cannot apply it", s.Backend)
			}

			continue
		}

		origin := fmt.Sprintf("%s.%q.%s", s.Backend, s.Domain, s.Key)

		filled, err := fillSetting(s.Value, vars, origin)
		if err != nil {
			return nil, err
		}

		value, err := store.Encode(filled)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", origin, err)
		}

		wanted = append(wanted, profile.Setting{Domain: s.Domain, Key: s.Key, Value: value})
	}

	return wanted, nil
}

// fillSetting fills the locations and [vars] in vars into every string of a
// setting's value, in its arrays and tables too. A generation stores a
// setting's value in plain text, so the value may not name a secret or a
// package.
func fillSetting(value any, vars map[string]string, origin string) (any, error) {
	switch v := value.(type) {
	case string:
		return render.Fill(v, origin, func(name string) (string, error) {
			if reservedVar(name) {
				return "", fmt.Errorf("a setting takes locations and [vars], and %s is neither", name)
			}

			value, set := vars[name]
			if !set {
				return "", fmt.Errorf("%s is not set in [vars]", name)
			}

			return value, nil
		})
	case []any:
		filled := make([]any, len(v))

		for i, item := range v {
			one, err := fillSetting(item, vars, origin)
			if err != nil {
				return nil, err
			}

			filled[i] = one
		}

		return filled, nil
	case map[string]any:
		filled := make(map[string]any, len(v))

		for key, item := range v {
			one, err := fillSetting(item, vars, origin)
			if err != nil {
				return nil, err
			}

			filled[key] = one
		}

		return filled, nil
	}

	return value, nil
}

// settingHandler writes a setting and puts back the value it had before.
func settingHandler(from stores) expose.Handler {
	errMissing := errors.New("this OS has no settings that oku can write")

	return expose.Handler{
		Clears: mergeClears,
		Before: func(item expose.Item) (expose.Item, error) {
			store := from.of(item.Domain)
			if store == nil {
				return item, errMissing
			}

			have, err := store.Read(item.Domain, item.Key)
			item.Prior, item.HadPrior = have[item.Key]

			return item, err
		},
		Place: func(item expose.Item) error {
			store := from.of(item.Domain)
			if store == nil {
				return errMissing
			}

			return store.Write(item.Domain, item.Key, item.Source)
		},
		Remove: func(item expose.Item) error {
			store := from.of(item.Domain)
			if store == nil {
				return errMissing
			}

			if !item.HadPrior {
				return store.Delete(item.Domain, item.Key)
			}

			err := store.Write(item.Domain, item.Key, item.Prior)

			// The key went with the object that held it.
			var blocked *jsonfile.NotObjectError
			if errors.As(err, &blocked) {
				return nil
			}

			return err
		},
	}
}

// liveSettings returns the settings in items, with the value that each one has
// now as its Prior. It reads a domain once.
func liveSettings(from stores, items []expose.Item) ([]expose.Item, error) {
	keys := map[string][]string{}

	for _, item := range items {
		if item.Kind == "setting" && from.readable(item.Domain) {
			keys[item.Domain] = append(keys[item.Domain], item.Key)
		}
	}

	values := map[string]map[string]string{}

	for _, domain := range slices.Sorted(maps.Keys(keys)) {
		have, err := from.of(domain).Read(domain, keys[domain]...)
		if err != nil && strings.HasPrefix(domain, jsonfile.Prefix) {
			return nil, err
		}

		if err != nil {
			return nil, fmt.Errorf("read the settings of %s: %w", domain, err)
		}

		values[domain] = have
	}

	var live []expose.Item

	for _, item := range items {
		if item.Kind == "setting" && from.readable(item.Domain) {
			item.Prior, item.HadPrior = values[item.Domain][item.Key]
			live = append(live, item)
		}
	}

	return live, nil
}

// driftedSettings returns the settings of the ledger that no longer have the
// value oku wrote, each with its value now as its Prior.
func driftedSettings(from stores, ledger []expose.Item) ([]expose.Item, error) {
	live, err := liveSettings(from, ledger)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(live, func(item expose.Item) bool {
		return item.HadPrior && from.of(item.Domain).Same(item.Source, item.Prior)
	}), nil
}

// repairSettings writes the value of the list again to each of items. It leaves
// the ledger alone, which holds the value from before oku first wrote the key.
func repairSettings(from stores, items []expose.Item) error {
	for _, item := range items {
		if err := from.of(item.Domain).Write(item.Domain, item.Key, item.Source); err != nil {
			return fmt.Errorf("set %s again: %w", item.Target, err)
		}
	}

	return nil
}

// undoRepairs gives each of drifted the value that driftedSettings found, and
// returns the ones it wrote. It skips one that has the value, since the OS may
// have refused the write to it.
func undoRepairs(from stores, drifted []expose.Item) ([]expose.Item, error) {
	live, err := liveSettings(from, drifted)
	if err != nil {
		return nil, err
	}

	var undone []expose.Item

	for i, now := range live {
		if now == drifted[i] {
			continue
		}

		if err := settingHandler(from).Remove(drifted[i]); err != nil {
			return undone, fmt.Errorf("restore %s: %w", now.Target, err)
		}

		undone = append(undone, now)
	}

	return undone, nil
}

// tellSettings runs the store's Applied with the domains in which before and
// after differ in a setting, and those of repaired.
func tellSettings(opts Options, before, after, repaired []expose.Item) {
	var domains []string

	for _, item := range repaired {
		if !slices.Contains(domains, item.Domain) {
			domains = append(domains, item.Domain)
		}
	}

	for _, pair := range [][2][]expose.Item{{before, after}, {after, before}} {
		for _, item := range pair[0] {
			if item.Kind == "setting" && !slices.Contains(pair[1], item) &&
				!slices.Contains(domains, item.Domain) {
				domains = append(domains, item.Domain)
			}
		}
	}

	// A program that watches a JSON file sees the change itself.
	domains = slices.DeleteFunc(domains, func(domain string) bool {
		return strings.HasPrefix(domain, jsonfile.Prefix)
	})

	if store, _ := settingsStore(opts); store != nil && len(domains) > 0 {
		slices.Sort(domains)
		store.Applied(domains)
	}
}
