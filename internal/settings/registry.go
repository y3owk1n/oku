package settings

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
)

// EncodeRegistry turns a value of the list into a registry fragment, which is
// the type, a colon and the data the way reg.exe writes and prints them.
func EncodeRegistry(value any) (string, error) {
	switch v := value.(type) {
	case string:
		return "REG_SZ:" + v, nil
	case bool:
		if v {
			return "REG_DWORD:1", nil
		}

		return "REG_DWORD:0", nil
	case int64:
		switch {
		case v < 0:
			return "", fmt.Errorf("%d is negative, and a registry number is not", v)
		case v <= math.MaxUint32:
			return "REG_DWORD:" + strconv.FormatInt(v, 10), nil
		default:
			return "REG_QWORD:" + strconv.FormatInt(v, 10), nil
		}
	case []any:
		parts := make([]string, 0, len(v))

		for _, element := range v {
			text, ok := element.(string)
			if !ok || text == "" {
				return "", fmt.Errorf(
					"a registry array holds strings that are not empty, not %v",
					element,
				)
			}

			parts = append(parts, text)
		}

		// reg.exe separates the strings of a REG_MULTI_SZ with a backslash and a zero.
		return "REG_MULTI_SZ:" + strings.Join(parts, `\0`), nil
	default:
		return "", fmt.Errorf(
			"the registry holds a string, a boolean, an integer or an array of strings, not %T",
			value,
		)
	}
}

// registryTypes are the names that reg.exe gives the types of a registry value,
// by number.
var registryTypes = []string{
	"REG_NONE", "REG_SZ", "REG_EXPAND_SZ", "REG_BINARY", "REG_DWORD", "REG_DWORD_BIG_ENDIAN",
	"REG_LINK", "REG_MULTI_SZ", "REG_RESOURCE_LIST", "REG_FULL_RESOURCE_DESCRIPTOR",
	"REG_RESOURCE_REQUIREMENTS_LIST", "REG_QWORD",
}

// RegistryFragment returns the fragment of a registry value from its type and
// its bytes, in the form that EncodeRegistry gives. Other bytes than text and
// numbers are in hex, as "reg add" takes them.
func RegistryFragment(kind uint32, data []byte) string {
	name := "REG_NONE"
	if int(kind) < len(registryTypes) {
		name = registryTypes[kind]
	}

	switch {
	case name == "REG_SZ", name == "REG_EXPAND_SZ", name == "REG_MULTI_SZ":
		units := make([]uint16, len(data)/2)
		for i := range units {
			units[i] = binary.LittleEndian.Uint16(data[2*i:])
		}

		text := strings.TrimRight(string(utf16.Decode(units)), "\x00")

		return name + ":" + strings.ReplaceAll(text, "\x00", `\0`)
	case name == "REG_DWORD" && len(data) == 4:
		return name + ":" + strconv.FormatUint(uint64(binary.LittleEndian.Uint32(data)), 10)
	case name == "REG_QWORD" && len(data) == 8:
		return name + ":" + strconv.FormatUint(binary.LittleEndian.Uint64(data), 10)
	}

	return name + ":" + hex.EncodeToString(data)
}
