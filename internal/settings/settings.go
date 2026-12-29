// Package settings reads and writes per-user settings of the OS. Between the
// list, the ledger and a store a value is a fragment: a string in the store's
// own form that holds the type too, such as <integer>48</integer> for macOS or
// REG_DWORD:48 for the registry. So a value that oku read comes back as it was.
package settings

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

// CurrentHost starts the domain of a macOS preference that belongs to this one
// Mac and not to the user on every Mac, which `defaults -currentHost` writes.
// The list names such a domain in its own table, and the store reads the prefix
// to tell the two apart.
const CurrentHost = "currentHost:"

// Store is one mechanism of the OS that holds settings, such as the preference
// domains of macOS.
type Store interface {
	Values
	// Unavailable says why this machine cannot use the store, or is empty. oku
	// then skips the store's table and says so, because one list also serves a
	// machine without a desktop.
	Unavailable() string
	// Encode turns a value of the list into a fragment, or says why this store
	// cannot hold it.
	Encode(value any) (string, error)
	// Applied tells the OS that settings in these domains changed. It runs once
	// after a change.
	Applied(domains []string)
}

// Values reads and writes the settings of a domain.
type Values interface {
	// Read returns the fragment of each of keys that is set in domain. It asks
	// the OS once, however many keys there are.
	Read(domain string, keys ...string) (map[string]string, error)
	// Same reports whether have, which Read returned, is the value that writing
	// want gives. The OS prints a value in another form than Encode does.
	Same(want, have string) bool
	Write(domain, key, fragment string) error
	Delete(domain, key string) error
}

// EncodePlist turns a value of the list into a fragment of an XML property
// list. A table keeps its keys in sorted order, so the same value always gives
// the same fragment.
func EncodePlist(value any) (string, error) {
	switch v := value.(type) {
	case bool:
		if v {
			return "<true/>", nil
		}

		return "<false/>", nil
	case int64:
		return "<integer>" + strconv.FormatInt(v, 10) + "</integer>", nil
	case float64:
		return "<real>" + strconv.FormatFloat(v, 'g', -1, 64) + "</real>", nil
	case string:
		return "<string>" + escape(v) + "</string>", nil
	case []any:
		var out strings.Builder

		for _, element := range v {
			fragment, err := EncodePlist(element)
			if err != nil {
				return "", err
			}

			out.WriteString(fragment)
		}

		return "<array>" + out.String() + "</array>", nil
	case map[string]any:
		var out strings.Builder

		for _, key := range slices.Sorted(maps.Keys(v)) {
			fragment, err := EncodePlist(v[key])
			if err != nil {
				return "", fmt.Errorf("%s: %w", key, err)
			}

			out.WriteString("<key>" + escape(key) + "</key>" + fragment)
		}

		return "<dict>" + out.String() + "</dict>", nil
	default:
		return "", fmt.Errorf(
			"a setting is a boolean, an integer, a float, a string, an array or a table, not %T",
			value,
		)
	}
}

func escape(s string) string {
	var out bytes.Buffer

	// EscapeText fails only when the writer does.
	_ = xml.EscapeText(&out, []byte(s))

	return out.String()
}

// Find returns the fragment of each of keys that an exported property list
// holds. The top level of the list is a dict.
func Find(exported []byte, keys []string) (map[string]string, error) {
	d := xml.NewDecoder(bytes.NewReader(exported))
	found := map[string]string{}
	name, named := "", false

	for depth := 0; ; {
		start := d.InputOffset()

		token, err := d.Token()
		if errors.Is(err, io.EOF) {
			return found, nil
		}

		if err != nil {
			return nil, fmt.Errorf("read the exported settings: %w", err)
		}

		switch t := token.(type) {
		case xml.EndElement:
			depth--
		case xml.StartElement:
			// The keys and values of the top dict are under plist and dict.
			if depth < 2 {
				depth++

				continue
			}

			if !named {
				name = ""
				err = d.DecodeElement(&name, &t)
			} else if err = d.Skip(); err == nil && slices.Contains(keys, name) {
				found[name] = string(exported[start:d.InputOffset()])
			}

			if err != nil {
				return nil, fmt.Errorf("read the exported settings: %w", err)
			}

			named = !named
		}
	}
}

// SamePlist reports whether two fragments of a property list hold the same
// value. macOS prints a value in another form than EncodePlist, such as
// 0.10000000000000001 for 0.1.
func SamePlist(want, have string) bool {
	a, errWant := decodePlist(xml.NewDecoder(strings.NewReader(want)))
	b, errHave := decodePlist(xml.NewDecoder(strings.NewReader(have)))

	return errWant == nil && errHave == nil && same(a, b)
}

// plistOther is a plist value of a type that the list cannot write, such as a
// date.
type plistOther struct{ tag, text string }

// decodePlist reads the next element of d, and returns io.EOF at the end of the
// element that holds it.
func decodePlist(d *xml.Decoder) (any, error) {
	for {
		token, err := d.Token()
		if err != nil {
			return nil, err
		}

		switch t := token.(type) {
		case xml.EndElement:
			return nil, io.EOF
		case xml.StartElement:
			return plistValue(d, t)
		}
	}
}

func plistValue(d *xml.Decoder, start xml.StartElement) (any, error) {
	switch start.Name.Local {
	case "true", "false":
		return start.Name.Local == "true", d.Skip()
	case "array", "dict":
		var elements []any

		for {
			element, err := decodePlist(d)
			if errors.Is(err, io.EOF) {
				break
			}

			if err != nil {
				return nil, err
			}

			elements = append(elements, element)
		}

		if start.Name.Local == "array" {
			return elements, nil
		}

		dict := map[string]any{}

		for pair := range slices.Chunk(elements, 2) {
			key, ok := pair[0].(plistOther)
			if !ok || key.tag != "key" || len(pair) != 2 {
				return nil, errors.New("a dict has a value without a key")
			}

			dict[key.text] = pair[1]
		}

		return dict, nil
	}

	var text string
	if err := d.DecodeElement(&text, &start); err != nil {
		return nil, err
	}

	switch start.Name.Local {
	case "integer":
		if n, err := strconv.ParseInt(text, 10, 64); err == nil {
			return n, nil
		}
	case "real":
		return strconv.ParseFloat(text, 64)
	case "string":
		// macOS prints a carriage return as it is, and XML reads that as a newline.
		return strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text), nil
	}

	return plistOther{start.Name.Local, text}, nil
}

// same reports whether two decoded values have the same type and value.
func same(want, have any) bool {
	switch w := want.(type) {
	case float64:
		h, ok := have.(float64)

		// Many apps store a float in 32 bits, so 0.1 comes back as
		// 0.10000000149011612.
		return ok && (w == h || float64(float32(w)) == h || math.IsNaN(w) && math.IsNaN(h))
	case []any:
		h, ok := have.([]any)

		return ok && slices.EqualFunc(w, h, same)
	case map[string]any:
		h, ok := have.(map[string]any)

		return ok && maps.EqualFunc(w, h, same)
	}

	return want == have
}
