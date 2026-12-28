package settings

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// EncodeDconf turns a value of the list into GVariant text, which is what the
// dconf tool writes and prints. That text holds the type, so a value that oku
// read goes back as it was.
func EncodeDconf(value any) (string, error) {
	switch v := value.(type) {
	case string:
		escaped := strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\n", `\n`).Replace(v)

		return "'" + escaped + "'", nil
	case bool:
		return strconv.FormatBool(v), nil
	case int64:
		// A bare number is an int32 in GVariant text.
		if v < math.MinInt32 || v > math.MaxInt32 {
			return "int64 " + strconv.FormatInt(v, 10), nil
		}

		return strconv.FormatInt(v, 10), nil
	case float64:
		text := strconv.FormatFloat(v, 'g', -1, 64)
		if !strings.ContainsAny(text, ".e") {
			text += ".0"
		}

		return text, nil
	case []any:
		// An empty array has no type that oku could infer.
		if len(v) == 0 {
			return "", errors.New("an empty array has no type, so dconf cannot hold it")
		}

		parts := make([]string, 0, len(v))

		for _, element := range v {
			if reflect.TypeOf(element) != reflect.TypeOf(v[0]) {
				return "", fmt.Errorf(
					"a dconf array holds values of one type, not %v and %v",
					v[0],
					element,
				)
			}

			part, err := EncodeDconf(element)
			if err != nil {
				return "", err
			}

			parts = append(parts, part)
		}

		return "[" + strings.Join(parts, ", ") + "]", nil
	default:
		return "", fmt.Errorf(
			"dconf holds a string, a boolean, an integer, a float or an array of one of them, not %T",
			value,
		)
	}
}

// DconfPath is the key that the dconf tool takes for key in the directory dir of
// the list, such as "org/gnome/desktop/interface".
func DconfPath(dir, key string) string {
	return "/" + strings.Trim(dir, "/") + "/" + key
}

// FindDconf returns the value of each of keys in the output of "dconf dump",
// which starts with the group of the directory itself, [/]. The groups of the
// directories in it follow.
func FindDconf(dump string, keys []string) map[string]string {
	found := map[string]string{}

	own, ok := strings.CutPrefix(dump, "[/]\n")
	if !ok {
		return found
	}

	for line := range strings.SplitSeq(own, "\n") {
		if strings.HasPrefix(line, "[") {
			break
		}

		if key, value, _ := strings.Cut(line, "="); slices.Contains(keys, key) {
			found[key] = value
		}
	}

	return found
}

// SameDconf reports whether two GVariant texts hold the same value. dconf prints
// a value in another form than EncodeDconf, such as "it's" for 'it\'s'.
func SameDconf(want, have string) bool {
	a, b := gvariant{rest: want}, gvariant{rest: have}
	w, errWant := a.value()
	h, errHave := b.value()

	return errWant == nil && errHave == nil && a.rest == "" && b.rest == "" &&
		a.long == b.long && same(w, h)
}

// gvariant reads the GVariant texts that EncodeDconf can write. Another type,
// such as uint32, is an error.
type gvariant struct {
	rest string
	// long reports an int64. GVariant text names the type at one integer of an
	// array, and it holds for all of them.
	long bool
}

func (g *gvariant) value() (any, error) {
	if rest, ok := strings.CutPrefix(g.rest, "int64 "); ok {
		g.rest, g.long = rest, true
	}

	switch {
	case strings.HasPrefix(g.rest, "["):
		return g.array()
	case strings.HasPrefix(g.rest, "'"), strings.HasPrefix(g.rest, `"`):
		return g.text()
	}

	end := strings.IndexAny(g.rest, ",]")
	if end < 0 {
		end = len(g.rest)
	}

	word := g.rest[:end]
	g.rest = g.rest[end:]

	if word == "true" || word == "false" {
		return word == "true", nil
	}

	if n, err := strconv.ParseInt(word, 10, 64); err == nil {
		return n, nil
	}

	return strconv.ParseFloat(word, 64)
}

func (g *gvariant) array() (any, error) {
	g.rest = g.rest[1:]

	var elements []any

	for {
		element, err := g.value()
		if err != nil {
			return nil, err
		}

		elements = append(elements, element)

		if rest, ok := strings.CutPrefix(g.rest, ", "); ok {
			g.rest = rest

			continue
		}

		rest, ok := strings.CutPrefix(g.rest, "]")
		if !ok {
			return nil, errors.New("an array has no end")
		}

		g.rest = rest

		return elements, nil
	}
}

func (g *gvariant) text() (any, error) {
	quote := g.rest[0]
	g.rest = g.rest[1:]

	var out strings.Builder

	for g.rest != "" {
		if g.rest[0] == quote {
			g.rest = g.rest[1:]

			return out.String(), nil
		}

		// GVariant escapes a character the way Go does.
		char, _, rest, err := strconv.UnquoteChar(g.rest, quote)
		if err != nil {
			return nil, err
		}

		out.WriteRune(char)
		g.rest = rest
	}

	return nil, errors.New("a string has no end")
}
