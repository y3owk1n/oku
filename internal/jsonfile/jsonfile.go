// Package jsonfile reads and writes single keys of a JSON file that an app
// also writes. It leaves every other byte of the file alone, comments too.
package jsonfile

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/tailscale/hujson"

	"github.com/y3owk1n/oku/internal/list"
)

// Prefix starts the domain of a setting that is a key of a JSON file. The path
// of the file follows it, and the key of the setting is a JSON pointer.
const Prefix = "json:"

// Key is one value of a merge source. Pointer is its JSON pointer, and Fragment
// its value as compact JSON.
type Key struct {
	Pointer  string
	Fragment string
}

// NotObjectError says that a key cannot exist in a file, because the value at
// Pointer above it is not an object.
type NotObjectError struct{ File, Pointer string }

func (e *NotObjectError) Error() string {
	return fmt.Sprintf("%s: %s is not an object, so oku cannot set a key in it", e.File, e.Pointer)
}

// Keys returns the keys that the merge source text sets, in the order of the
// text. An object adds the keys in it, and any other value is one key. fill
// expands the variables in a string.
func Keys(text []byte, fill func(string) (string, error)) ([]Key, error) {
	v, err := hujson.Parse(bytes.TrimPrefix(text, byteOrderMark))
	if err != nil {
		return nil, err
	}

	root, isObject := v.Value.(*hujson.Object)
	if !isObject {
		return nil, errors.New("a merge source is a JSON object")
	}

	v.Minimize()

	for part := range v.All() {
		literal, isLiteral := part.Value.(hujson.Literal)
		if !isLiteral || literal.Kind() != '"' || !strings.Contains(literal.String(), "{{") {
			continue
		}

		filled, err := fill(literal.String())
		if err != nil {
			return nil, err
		}

		part.Value = hujson.String(filled)
	}

	return keysIn(root, "")
}

func keysIn(object *hujson.Object, above string) ([]Key, error) {
	if len(object.Members) == 0 {
		return nil, fmt.Errorf("%s is an empty object, which sets no key", cmp.Or(above, "the file"))
	}

	var keys []Key

	seen := map[string]bool{}

	for _, member := range object.Members {
		pointer := above + "/" + escape(nameOf(member))
		if seen[pointer] {
			return nil, fmt.Errorf("%s is there twice", pointer)
		}

		seen[pointer] = true

		inner, isObject := member.Value.Value.(*hujson.Object)
		if !isObject {
			keys = append(keys, Key{pointer, member.Value.String()})

			continue
		}

		below, err := keysIn(inner, pointer)
		if err != nil {
			return nil, err
		}

		keys = append(keys, below...)
	}

	return keys, nil
}

func nameOf(member hujson.ObjectMember) string { return member.Name.Value.(hujson.Literal).String() }

func escape(name string) string { return strings.NewReplacer("~", "~0", "/", "~1").Replace(name) }

func names(pointer string) []string {
	parts := strings.Split(strings.TrimPrefix(pointer, "/"), "/")
	for i, part := range parts {
		parts[i] = strings.NewReplacer("~1", "/", "~0", "~").Replace(part)
	}

	return parts
}

// Store reads and writes the keys. The domain of each method is Prefix and the
// path of the file.
type Store struct{}

// file is a parsed JSON file.
type file struct {
	path string
	root hujson.Value
	// eol ends a line of the file, and unit indents it by one level.
	eol, unit string
	// mark is the byte order mark that some Windows programs start a file with.
	mark []byte
}

var byteOrderMark = []byte("\xef\xbb\xbf")

// open parses the file of domain. A file that is missing or empty has no keys.
func open(domain string) (*file, error) {
	f := &file{path: strings.TrimPrefix(domain, Prefix), eol: "\n", unit: "  "}

	text, err := os.ReadFile(f.path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	if rest, marked := bytes.CutPrefix(text, byteOrderMark); marked {
		text, f.mark = rest, byteOrderMark
	}

	if len(bytes.TrimSpace(text)) == 0 {
		text = []byte("{}\n")
	}

	if f.root, err = hujson.Parse(text); err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %w", f.path, err)
	}

	root, isObject := f.root.Value.(*hujson.Object)
	if !isObject {
		return nil, fmt.Errorf("%s holds no JSON object, so oku cannot set a key in it", f.path)
	}

	if bytes.Contains(text, []byte("\r\n")) {
		f.eol = "\r\n"
	}

	if len(root.Members) > 0 {
		if indent, ownLine := lineIndent(root.Members[0].Name.BeforeExtra); ownLine && indent != "" {
			f.unit = indent
		}
	}

	return f, nil
}

// lineIndent returns the whitespace that starts the last line of extra, and
// whether extra has a line break.
func lineIndent(extra hujson.Extra) (string, bool) {
	at := bytes.LastIndexByte(extra, '\n')
	if at < 0 {
		return "", false
	}

	line := string(extra[at+1:])

	return line[:len(line)-len(strings.TrimLeft(line, " \t"))], true
}

// member returns the member name of object, or nil when it has none. Programs
// disagree on which one of two members with the same name counts.
func (f *file) member(object *hujson.Object, name, pointer string) (*hujson.ObjectMember, error) {
	var found *hujson.ObjectMember

	for i := range object.Members {
		if nameOf(object.Members[i]) != name {
			continue
		}

		if found != nil {
			return nil, fmt.Errorf("%s has %s twice, and programs disagree on which one counts", f.path, pointer)
		}

		found = &object.Members[i]
	}

	return found, nil
}

// find returns the member at pointer, or nil, and the objects that lead to it,
// from the root to the last one that exists.
func (f *file) find(pointer string) (*hujson.ObjectMember, []*hujson.Object, error) {
	object := f.root.Value.(*hujson.Object)
	path := []*hujson.Object{object}
	parts := names(pointer)
	at := ""

	for i, name := range parts {
		at += "/" + escape(name)

		member, err := f.member(object, name, at)
		if err != nil || member == nil || i == len(parts)-1 {
			return member, path, err
		}

		inner, isObject := member.Value.Value.(*hujson.Object)
		if !isObject {
			return nil, nil, &NotObjectError{f.path, at}
		}

		object = inner
		path = append(path, object)
	}

	return nil, path, nil
}

// add puts a member name in object, whose braces are depth levels deep. It gets
// a line of its own unless the members of object share one, or oneLine says that
// object itself is new inside such an object.
func (f *file) add(
	object *hujson.Object, name string, depth int, value hujson.ValueTrimmed, oneLine bool,
) (*hujson.ObjectMember, error) {
	indent, ownLine := strings.Repeat(f.unit, depth+1), !oneLine

	var between hujson.Extra
	if ownLine {
		between = hujson.Extra(" ")
	}

	if n := len(object.Members); n > 0 {
		last := object.Members[n-1]
		between = slices.Clone(last.Value.BeforeExtra)

		var its string
		if its, ownLine = lineIndent(last.Name.BeforeExtra); ownLine {
			indent = its
		}
	} else if ownLine && !bytes.Contains(object.AfterExtra, []byte("\n")) {
		object.AfterExtra = slices.Concat(object.AfterExtra, []byte(f.eol+strings.Repeat(f.unit, depth)))
	}

	if err := f.patch(object, "add", name); err != nil {
		return nil, err
	}

	member := &object.Members[len(object.Members)-1]
	member.Value.Value, member.Value.BeforeExtra = value, between

	if ownLine {
		before := bytes.TrimRight(member.Name.BeforeExtra, " \t\r\n")
		member.Name.BeforeExtra = slices.Concat(before, []byte(f.eol+indent))
	} else if len(member.Name.BeforeExtra) == 0 {
		member.Name.BeforeExtra = between
	}

	return member, nil
}

// patch adds a member name to object, or removes it. The library moves the
// comments beside it, and patch keeps the trailing comma and the indent of the
// closing brace, which the library does not.
func (f *file) patch(object *hujson.Object, action, name string) error {
	closing, ownLine := lineIndent(object.AfterExtra)
	comma := hasTrailingComma(object)

	op, err := json.Marshal([]map[string]any{{"op": action, "path": "/" + escape(name), "value": nil}})
	if err != nil {
		return err
	}

	holder := hujson.Value{Value: object}
	if err := holder.Patch(op); err != nil {
		return err
	}

	if ownLine && !bytes.HasSuffix(object.AfterExtra, []byte(f.eol+closing)) {
		object.AfterExtra = slices.Concat(bytes.TrimRight(object.AfterExtra, " \t\r\n"), []byte(f.eol+closing))
	}

	if n := len(object.Members); n > 0 && comma != hasTrailingComma(object) {
		last := &object.Members[n-1].Value

		if comma {
			last.AfterExtra = hujson.Extra{}
		} else {
			object.AfterExtra = slices.Concat(last.AfterExtra, object.AfterExtra)
			last.AfterExtra = nil
		}
	}

	return nil
}

func hasTrailingComma(object *hujson.Object) bool {
	n := len(object.Members)

	return n > 0 && object.Members[n-1].Value.AfterExtra != nil
}

// value parses fragment for the member, which it lays out over several lines
// like the member's object. A fragment that Read returned keeps its own layout.
func (f *file) value(fragment string, member *hujson.ObjectMember) (hujson.ValueTrimmed, error) {
	compact, err := hujson.Minimize([]byte(fragment))
	if err != nil {
		return nil, err
	}

	if indent, ownLine := lineIndent(member.Name.BeforeExtra); ownLine && string(compact) == fragment {
		var out bytes.Buffer
		if err := json.Indent(&out, compact, indent, f.unit); err != nil {
			return nil, err
		}

		fragment = strings.ReplaceAll(out.String(), "\n", f.eol)
	}

	v, err := hujson.Parse([]byte(fragment))

	return v.Value, err
}

// Check returns the error that a Write of key would give, and writes nothing.
func Check(domain, key string) error {
	f, err := open(domain)
	if err != nil {
		return err
	}

	_, _, err = f.find(key)

	return err
}

// Read returns the text of each of keys that the file has. A key below a value
// that is not an object is missing.
func (Store) Read(domain string, keys ...string) (map[string]string, error) {
	f, err := open(domain)
	if err != nil {
		return nil, err
	}

	found := map[string]string{}

	for _, key := range keys {
		member, _, err := f.find(key)

		var blocked *NotObjectError
		if err != nil && !errors.As(err, &blocked) {
			return nil, err
		}

		if member != nil {
			found[key] = hujson.Value{Value: member.Value.Value}.String()
		}
	}

	return found, nil
}

// Same reports whether two fragments hold the same value, whatever their layout,
// the order of their keys or the form of a number.
func (Store) Same(want, have string) bool {
	var a, b any

	for value, text := range map[*any]string{&a: want, &b: have} {
		standard, err := hujson.Standardize([]byte(text))
		if err != nil || json.Unmarshal(standard, value) != nil {
			return false
		}
	}

	return reflect.DeepEqual(a, b)
}

// Write sets key to fragment, and creates the file and the objects above key
// when they are missing.
func (Store) Write(domain, key, fragment string) error {
	f, err := open(domain)
	if err != nil {
		return err
	}

	member, path, err := f.find(key)
	if err != nil {
		return err
	}

	if member == nil {
		parts := names(key)
		object, oneLine := path[len(path)-1], false

		for depth := len(path) - 1; depth < len(parts); depth++ {
			inner := &hujson.Object{}

			if member, err = f.add(object, parts[depth], depth, inner, oneLine); err != nil {
				return err
			}

			_, ownLine := lineIndent(member.Name.BeforeExtra)
			object, oneLine = inner, !ownLine
		}
	}

	if member.Value.Value, err = f.value(fragment, member); err != nil {
		return err
	}

	return f.write()
}

// Delete removes key, and each object above it that this leaves empty. A file
// that then holds nothing goes too. A key that Read calls missing needs nothing.
func (Store) Delete(domain, key string) error {
	f, err := open(domain)
	if err != nil {
		return err
	}

	if removed, err := f.remove(key); err != nil || !removed {
		return err
	}

	if f.goes() {
		return os.Remove(f.path)
	}

	return f.write()
}

// Goes reports whether the file of domain goes when each of keys is deleted.
func Goes(domain string, keys []string) (bool, error) {
	f, err := open(domain)
	if err != nil {
		return false, err
	}

	for _, key := range keys {
		if _, err := f.remove(key); err != nil {
			return false, err
		}
	}

	return f.goes(), nil
}

// remove takes key out of f, and each object above it that this leaves empty,
// unless the user wrote a comment above the object. It reports whether f had the
// key.
func (f *file) remove(key string) (bool, error) {
	member, path, err := f.find(key)

	var blocked *NotObjectError
	if errors.As(err, &blocked) {
		return false, nil
	}

	if err != nil || member == nil {
		return false, err
	}

	parts := names(key)

	for depth := len(path) - 1; depth >= 0; depth-- {
		if err := f.patch(path[depth], "remove", parts[depth]); err != nil {
			return false, err
		}

		if len(path[depth].Members) > 0 || len(bytes.TrimSpace(path[depth].AfterExtra)) > 0 {
			break
		}

		path[depth].AfterExtra = nil

		if depth > 0 && commented(path[depth-1], parts[depth-1]) {
			break
		}
	}

	return true, nil
}

// commented reports whether a line above the member name of object has a comment.
// One on the line of the member before it belongs to that one.
func commented(object *hujson.Object, name string) bool {
	i := slices.IndexFunc(object.Members, func(m hujson.ObjectMember) bool { return nameOf(m) == name })
	_, above, _ := bytes.Cut(object.Members[i].Name.BeforeExtra, []byte("\n"))

	return len(bytes.TrimSpace(above)) > 0
}

// goes reports whether nothing is left in f, not even a comment. A link belongs
// to the user, so its file stays.
func (f *file) goes() bool {
	if !bytes.Equal(bytes.Join(bytes.Fields(f.root.Pack()), nil), []byte("{}")) {
		return false
	}

	info, err := os.Lstat(f.path)

	return err == nil && info.Mode().IsRegular()
}

func (f *file) write() error { return list.WriteFile(f.path, slices.Concat(f.mark, f.root.Pack())) }
