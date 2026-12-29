// Package expose puts a package's apps and fonts where the OS looks for them,
// and records every file it writes in a ledger so it can remove them again.
package expose

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/y3owk1n/oku/internal/clone"
	"github.com/y3owk1n/oku/internal/dirs"
	"github.com/y3owk1n/oku/internal/list"
)

// Item is one thing oku placed outside its own directories.
type Item struct {
	// Kind is "app", "font", "service", "file", "secret" or "setting".
	Kind string `toml:"kind"`
	// Package is the package that ships it.
	Package string `toml:"package"`
	// Source is the file or directory in the store.
	Source string `toml:"source"`
	// Target is where oku put it.
	Target string `toml:"target"`
	// Name and Enabled describe a service.
	Name    string `toml:"name,omitempty"`
	Enabled bool   `toml:"enabled,omitempty"`
	// System reports that Target is in system scope, so writing and removing it
	// needs administrator rights.
	System bool `toml:"system,omitempty"`
	// User is the account a system service runs as, empty for root.
	User string `toml:"user,omitempty"`
	// Hash is the sha256 of a file that oku copied to Target, which is how
	// Windows gets a file of the list. It is empty for a link.
	Hash string `toml:"hash,omitempty"`
	// Domain and Key name a setting, and Source is the value oku writes. Target is
	// the two joined, which keeps a setting unique in the ledger.
	Domain string `toml:"domain,omitempty"`
	Key    string `toml:"key,omitempty"`
	// Prior is the value the setting had before oku first wrote it, and HadPrior
	// tells a setting that was not set from an empty value. Removing the item
	// puts that back.
	Prior    string `toml:"prior,omitempty"`
	HadPrior bool   `toml:"had_prior,omitempty"`
	// Dir is the mode of a directory that placing a file or a secret has to
	// create. It follows from the entry, so the ledger does not hold it.
	Dir fs.FileMode `toml:"-"`
}

// Holds reports whether items holds item, apart from the value a setting had
// before oku wrote it.
func Holds(items []Item, item Item) bool { return wants(items, item) }

// Minus returns the items that others does not hold.
func Minus(items, others []Item) []Item {
	return slices.DeleteFunc(slices.Clone(items), func(item Item) bool { return wants(others, item) })
}

// wants reports whether items holds item, apart from what a Handler's Before
// added to the one in the ledger and the mode of a directory to create.
func wants(items []Item, item Item) bool {
	item.Prior, item.HadPrior, item.Dir = "", false, 0

	return slices.ContainsFunc(items, func(have Item) bool {
		have.Prior, have.HadPrior, have.Dir = "", false, 0

		return have == item
	})
}

// settingAt returns the index in items of the setting with the target of item,
// or -1. The two may hold different values.
func settingAt(items []Item, item Item) int {
	return slices.IndexFunc(items, func(other Item) bool {
		return item.Kind == "setting" && other.Kind == "setting" && other.Target == item.Target
	})
}

// Handler places and removes items of one kind. Apps and fonts are files, and
// oku copies them itself. A service goes through the OS's service manager.
type Handler struct {
	Place  func(Item) error
	Remove func(Item) error
	// Before returns the item to record in the ledger, and runs before Place. A
	// setting uses it to keep the value it is about to replace.
	Before func(Item) (Item, error)
	// Clears reports whether removing the items in leaving also removes the file
	// at target. A setting uses it, since it may be a key in that file.
	Clears func(leaving []Item, target string) (bool, error)
}

// Ledger is the record of everything oku exposed. "oku self uninstall" replays it.
type Ledger struct {
	path  string
	Items []Item `toml:"item"`
}

// Launcher is a desktop entry on Linux and a Start Menu shortcut on Windows,
// which oku makes of an artifact's app. Exec and Icon are paths in the package.
type Launcher struct {
	Name string `toml:"name"`
	Exec string `toml:"exec"`
	Icon string `toml:"icon"`
}

// ReadLedger loads the ledger under dataDir. A missing file is an empty ledger.
func ReadLedger(dataDir string) (*Ledger, error) {
	l := &Ledger{path: filepath.Join(dataDir, "exposed.toml")}

	data, err := os.ReadFile(l.path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read %s: %w", l.path, err)
	}

	if err := toml.Unmarshal(data, l); err != nil {
		return nil, fmt.Errorf("parse %s: %w", l.path, err)
	}

	return l, nil
}

func (l *Ledger) write() error {
	data, err := toml.Marshal(l)
	if err != nil {
		return fmt.Errorf("write %s: %w", l.path, err)
	}

	// The value a setting had before oku may come from a file that only the user
	// can read.
	if err := list.WritePrivate(l.path, data); err != nil {
		return fmt.Errorf("write %s: %w", l.path, err)
	}

	return nil
}

// Dirs are the per-user places the OS reads apps and fonts from.
type Dirs struct {
	Apps  string
	Fonts string
}

// UserDirs returns the per-user directories for this OS, under home. dataHome is
// the XDG data directory, which Linux uses.
func UserDirs(home, dataHome string) Dirs {
	if runtime.GOOS == "darwin" {
		return Dirs{
			Apps:  filepath.Join(home, "Applications"),
			Fonts: filepath.Join(home, "Library", "Fonts"),
		}
	}

	if runtime.GOOS == "windows" {
		return Dirs{
			Apps: filepath.Join(
				os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs",
			),
			Fonts: filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts"),
		}
	}

	return Dirs{
		Apps:  filepath.Join(dataHome, "applications"),
		Fonts: filepath.Join(dataHome, "fonts", "oku"),
	}
}

// SystemDirs returns the directories this OS reads apps and fonts from for
// every user. Only root can write to them.
func SystemDirs() Dirs {
	switch runtime.GOOS {
	case "darwin":
		return Dirs{Apps: "/Applications", Fonts: "/Library/Fonts"}
	case "windows":
		return Dirs{
			Apps: filepath.Join(
				dirs.ProgramData(), "Microsoft", "Windows", "Start Menu", "Programs",
			),
			Fonts: filepath.Join(os.Getenv("SystemRoot"), "Fonts"),
		}
	}

	return Dirs{Apps: "/usr/local/share/applications", Fonts: "/usr/local/share/fonts/oku"}
}

// Wanted lists what the package at storePath exposes. On macOS an app is a
// bundle under apps/. On Linux it is a launcher from the package's meta file,
// written as a desktop entry.
func Wanted(name, storePath string, launchers []Launcher, dirs Dirs, system bool) []Item {
	var items []Item

	switch runtime.GOOS {
	case "darwin":
		for _, bundle := range children(filepath.Join(storePath, "apps")) {
			items = append(items, Item{
				Kind: "app", Package: name, Source: bundle, System: system,
				Target: filepath.Join(dirs.Apps, filepath.Base(bundle)),
			})
		}
	case "windows":
		// A shortcut shows the icon of its program, so the launcher's icon is unused.
		for _, launcher := range launchers {
			items = append(items, Item{
				Kind: "app", Package: name, System: system,
				Source: filepath.Join(storePath, filepath.FromSlash(launcher.Exec)),
				Target: filepath.Join(dirs.Apps, "oku-"+slug(launcher.Name)+shortcutExt),
			})
		}
	default:
		for _, launcher := range launchers {
			items = append(items, Item{
				Kind: "app", Package: name, System: system,
				Source: desktopEntry(launcher, storePath),
				Target: filepath.Join(dirs.Apps, "oku-"+slug(launcher.Name)+".desktop"),
			})
		}
	}

	for _, font := range children(filepath.Join(storePath, "fonts")) {
		items = append(items, Item{
			Kind: "font", Package: name, Source: font, System: system,
			Target: filepath.Join(dirs.Fonts, filepath.Base(font)),
		})
	}

	return items
}

// Check reports the first wanted target that exists and that oku did not put
// there. clears is the Clears of the settings. It changes nothing.
func (l *Ledger) Check(wanted []Item, clears func([]Item, string) (bool, error)) error {
	leaving := Minus(l.Items, wanted)

	for _, want := range wanted {
		// A setting is no path, so nothing of the user's can be in its way.
		if wants(l.Items, want) || want.Target == "" || want.Kind == "setting" {
			continue
		}

		owned := slices.ContainsFunc(l.Items, func(have Item) bool {
			return have.Target == want.Target
		})
		if owned {
			continue
		}

		if _, err := os.Lstat(want.Target); err != nil {
			continue
		}

		if clears != nil {
			if cleared, err := clears(leaving, want.Target); err != nil {
				return err
			} else if cleared {
				continue
			}
		}

		if want.Kind == "file" || want.Kind == "secret" {
			return fmt.Errorf(
				"%s already exists and oku did not put it there\n"+
					"move it away, or take it out of [files]", want.Target,
			)
		}

		return fmt.Errorf(
			"%s already exists and oku did not put it there, so %s cannot expose its %s",
			want.Target, want.Package, want.Kind,
		)
	}

	return nil
}

// Leaving lists the items that a sync to wanted removes, not counting those
// that a wanted item replaces at the same target.
func (l *Ledger) Leaving(wanted []Item) []Item {
	var leaving []Item

	for _, have := range l.Items {
		if !slices.ContainsFunc(wanted, func(want Item) bool { return want.Target == have.Target }) {
			leaving = append(leaving, have)
		}
	}

	return leaving
}

// SystemExtensions returns the bundle identifiers of the macOS system
// extensions and drivers that the app at path carries.
func SystemExtensions(path string) []string {
	dir := filepath.Join(path, "Contents", "Library", "SystemExtensions")
	entries, _ := os.ReadDir(dir)

	var ids []string

	for _, entry := range entries {
		var plist string

		switch filepath.Ext(entry.Name()) {
		case ".systemextension":
			plist = filepath.Join(dir, entry.Name(), "Contents", "Info.plist")
		case ".dext":
			plist = filepath.Join(dir, entry.Name(), "Info.plist")
		default:
			continue
		}

		out, err := exec.Command("/usr/bin/plutil", "-extract", "CFBundleIdentifier", "raw", "-o", "-", plist).Output()
		if id := strings.TrimSpace(string(out)); err == nil && id != "" {
			ids = append(ids, id)
		}
	}

	return ids
}

// ActiveExtensions returns the bundle identifiers of the system extensions that
// macOS has activated. It returns none on other systems.
func ActiveExtensions() ([]string, error) {
	if runtime.GOOS != "darwin" {
		return nil, nil
	}

	out, err := exec.Command("/usr/bin/systemextensionsctl", "list").Output()
	if err != nil {
		return nil, fmt.Errorf("list the system extensions: %w", err)
	}

	var ids []string

	// A row is: enabled, active, team, "id (version)", name, "[state]".
	for line := range strings.Lines(string(out)) {
		fields := strings.Split(strings.TrimRight(line, "\r\n"), "\t")
		if len(fields) < 6 || !strings.HasPrefix(fields[len(fields)-1], "[activated") {
			continue
		}

		id, _, _ := strings.Cut(fields[3], " (")
		ids = append(ids, id)
	}

	return ids, nil
}

// Replaced lists the targets where the user put a file or a folder of their own
// in place of a link that oku made.
func (l *Ledger) Replaced() []string {
	var replaced []string

	for _, item := range l.Items {
		if item.Kind != "file" || item.Hash != "" {
			continue
		}

		if info, err := os.Lstat(item.Target); err == nil && !isLink(info) {
			replaced = append(replaced, item.Target)
		}
	}

	return replaced
}

// Edited lists the targets that oku copied and that no longer hold the bytes it
// wrote. It adds the replaced links that wanted still has. When a replaced link
// leaves the list, oku keeps the user's file, so it is no reason to stop.
func (l *Ledger) Edited(wanted []Item) []string {
	edited := slices.DeleteFunc(l.Replaced(), func(target string) bool {
		return !slices.ContainsFunc(wanted, func(want Item) bool { return want.Target == target })
	})

	for _, item := range l.Items {
		switch {
		case item.Kind == "secret" && secretEdited(item):
			edited = append(edited, item.Target)
		case item.Hash == "" || item.Kind != "file":
		default:
			if sum, err := FileHash(item.Target); err == nil && sum != item.Hash {
				edited = append(edited, item.Target)
			}
		}
	}

	return edited
}

// isLink reports whether info describes a symlink or a Windows junction. Go
// reports a junction as irregular.
func isLink(info fs.FileInfo) bool {
	return info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0
}

// secretEdited reports whether the user replaced the target of a secret, which
// is a link to the decrypted copy oku keeps, or on Windows a copy of it. The
// hash of a secret is that of its encrypted file, so the copy oku keeps is what
// the target must match.
func secretEdited(item Item) bool {
	info, err := os.Lstat(item.Target)
	if err != nil || info.Mode()&fs.ModeSymlink != 0 {
		return false
	}

	if runtime.GOOS != "windows" {
		return true
	}

	ours, err := os.ReadFile(item.Source)
	if err != nil {
		return false
	}

	theirs, err := os.ReadFile(item.Target)

	return err != nil || !bytes.Equal(ours, theirs)
}

// FileHash returns the sha256 of the file at path.
func FileHash(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(data)

	return hex.EncodeToString(sum[:]), nil
}

// Sync makes what is exposed match wanted. It removes ledger items that are no
// longer wanted, adds new ones, and saves the ledger after each change, so a
// crash never leaves a file the ledger does not know.
func (l *Ledger) Sync(wanted []Item, handlers map[string]Handler) error {
	// A file or a secret of the list that someone deleted is placed again. The
	// decrypted copy of a secret goes too, since the list may no longer have it.
	l.Items = slices.DeleteFunc(l.Items, func(item Item) bool {
		_, err := os.Lstat(item.Target)
		gone := (item.Kind == "file" || item.Kind == "secret") && errors.Is(err, fs.ErrNotExist)

		if gone && item.Kind == "secret" {
			_ = os.Remove(item.Source)
		}

		return gone
	})

	if err := l.Check(wanted, handlers["setting"].Clears); err != nil {
		return err
	}

	for _, have := range slices.Clone(l.Items) {
		if wants(wanted, have) || settingAt(wanted, have) >= 0 {
			continue
		}

		if err := l.remove(have, handlers[have.Kind]); err != nil {
			return err
		}
	}

	for _, want := range wanted {
		if wants(l.Items, want) {
			continue
		}

		// The ledger keeps the value from before oku when a setting changes. oku does
		// not restore that value first, because an app may read it.
		if i := settingAt(l.Items, want); i >= 0 {
			want.Prior, want.HadPrior = l.Items[i].Prior, l.Items[i].HadPrior
			l.Items = slices.Delete(l.Items, i, i+1)
		} else if before := handlers[want.Kind].Before; before != nil {
			var err error
			if want, err = before(want); err != nil {
				return fmt.Errorf("read %s %s: %w", want.Kind, want.Target, err)
			}
		}

		// oku records the target in the ledger before it creates it.
		l.Items = append(l.Items, want)
		if err := l.write(); err != nil {
			return err
		}

		placeItem := Place
		if custom := handlers[want.Kind].Place; custom != nil {
			placeItem = custom
		}

		if err := placeItem(want); err != nil {
			return fmt.Errorf("expose %s %s: %w", want.Kind, want.Target, err)
		}
	}

	return nil
}

// RemoveAll removes everything in the ledger.
func (l *Ledger) RemoveAll(handlers map[string]Handler) error {
	return l.Sync(nil, handlers)
}

func (l *Ledger) remove(item Item, handler Handler) error {
	removeItem := Remove
	if handler.Remove != nil {
		removeItem = handler.Remove
	}

	if err := removeItem(item); err != nil {
		return fmt.Errorf("remove %s %s: %w", item.Kind, item.Target, err)
	}

	l.Items = slices.DeleteFunc(l.Items, func(have Item) bool { return have == item })

	return l.write()
}

// MkdirParent creates the missing directories above item.Target with item.Dir,
// or 0755 when the item gives none. An existing directory keeps its mode.
func MkdirParent(item Item) error {
	mode := item.Dir
	if mode == 0 {
		mode = 0o755
	}

	return os.MkdirAll(filepath.Dir(item.Target), mode)
}

// PlaceFile puts a file of the list at its target. An item with a hash is a
// copy, and any other is a link.
func PlaceFile(item Item) error {
	if err := MkdirParent(item); err != nil {
		return err
	}

	if item.Hash == "" {
		return link(item.Source, item.Target)
	}

	info, err := os.Stat(item.Source)
	if err != nil {
		return err
	}

	data, err := os.ReadFile(item.Source)
	if err != nil {
		return err
	}

	return os.WriteFile(item.Target, data, info.Mode().Perm())
}

// RemoveFile deletes what PlaceFile made. A target that is no link any more, or
// a copy that no longer holds the bytes oku wrote, is the user's, and stays.
func RemoveFile(item Item) error {
	info, err := os.Lstat(item.Target)
	if err != nil {
		return nil
	}

	if item.Hash == "" {
		if !isLink(info) {
			return nil
		}

		return os.Remove(item.Target)
	}

	if sum, err := FileHash(item.Target); err != nil || sum != item.Hash {
		return nil
	}

	return os.Remove(item.Target)
}

// shortcutExt ends a Windows Start Menu shortcut.
const shortcutExt = ".lnk"

// Remove deletes an app or a font. A Windows font also leaves the registry.
func Remove(item Item) error {
	if item.Kind == "font" {
		if err := unregisterFont(item); err != nil {
			return err
		}
	}

	return os.RemoveAll(item.Target)
}

// Place copies an app or a font to its target.
func Place(item Item) error {
	if err := os.MkdirAll(filepath.Dir(item.Target), 0o755); err != nil {
		return err
	}

	if strings.HasSuffix(item.Target, shortcutExt) {
		return placeShortcut(item.Source, item.Target)
	}

	// A Linux launcher's source is the text of the desktop entry.
	if strings.HasPrefix(item.Source, "[Desktop Entry]") {
		return os.WriteFile(item.Target, []byte(item.Source), 0o644)
	}

	source, err := filepath.EvalSymlinks(item.Source)
	if err != nil {
		return err
	}

	// oku copies, because Finder, Spotlight and font services do not treat a
	// symlinked bundle or font as installed. The copy is a clone where the
	// filesystem clones, so it costs no disk and no reading of the content.
	if err := clone.Tree(source, item.Target); err != nil {
		return err
	}

	if item.Kind == "font" {
		return registerFont(item)
	}

	return nil
}

func desktopEntry(l Launcher, storePath string) string {
	entry := "[Desktop Entry]\nType=Application\nName=" + oneLine(l.Name) + "\nExec=" +
		desktopArg(filepath.Join(storePath, filepath.FromSlash(l.Exec))) + "\n"

	if l.Icon != "" {
		entry += "Icon=" + oneLine(filepath.Join(storePath, filepath.FromSlash(l.Icon))) + "\n"
	}

	return entry
}

// oneLine keeps a value of a desktop entry on its line, so a name from a
// manifest cannot add a key such as Exec.
func oneLine(s string) string {
	return strings.NewReplacer("\n", " ", "\r", " ").Replace(s)
}

// desktopArg quotes path for the Exec key of a desktop entry. The Desktop
// Entry spec quotes an argument that holds a space or a reserved character,
// escapes ", `, $ and \ inside the quotes, and then escapes each \ again as a
// string value, so a literal \ takes four. A literal % is %%.
func desktopArg(path string) string {
	path = strings.ReplaceAll(oneLine(path), "%", "%%")
	if !strings.ContainsAny(path, " \t\"'\\><~|&;$*?#()`") {
		return path
	}

	quoted := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", "$", `\$`).Replace(path)

	return `"` + strings.ReplaceAll(quoted, `\`, `\\`) + `"`
}

func slug(name string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			return r
		case r >= 'A' && r <= 'Z':
			return r + ('a' - 'A')
		default:
			return '-'
		}
	}, name)
}

func children(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		paths = append(paths, filepath.Join(dir, entry.Name()))
	}

	return paths
}
