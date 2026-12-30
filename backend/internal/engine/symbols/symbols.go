// Package symbols provides small, honest helpers for C++ symbol names:
// a partial Itanium-ABI demangler (nested names + function name, enough to
// recover Class::Method) and class/method splitting heuristics. Anything
// it cannot decode is returned unchanged rather than guessed.
package symbols

import (
	"strconv"
	"strings"
)

// Demangle performs a best-effort demangle of an Itanium C++ symbol
// (_Z...). It recovers the qualified name (Namespace::Class::method)
// and drops argument types. Non-mangled names are returned as-is.
func Demangle(name string) string {
	s := name
	if strings.HasPrefix(s, "_Z") {
		s = s[2:]
	} else if strings.HasPrefix(s, "__Z") { // Mach-O style extra underscore
		s = s[3:]
	} else {
		return name
	}
	parts, rest, ok := parseQualified(s)
	if !ok || len(parts) == 0 {
		return name
	}
	_ = rest
	return strings.Join(parts, "::")
}

// parseQualified parses [N] <len><name>... [E] at the start of s.
func parseQualified(s string) ([]string, string, bool) {
	nested := false
	if strings.HasPrefix(s, "N") {
		nested = true
		s = s[1:]
		// CV / ref qualifiers after N: K, V, r, R, O
		for len(s) > 0 && strings.ContainsRune("KVrRO", rune(s[0])) {
			s = s[1:]
		}
	}
	var parts []string
	for len(s) > 0 {
		if nested && s[0] == 'E' {
			return parts, s[1:], len(parts) > 0
		}
		// Constructor/destructor: C1/C2/C3, D0/D1/D2/D5 -> name of class.
		if len(s) >= 2 && (s[0] == 'C' || s[0] == 'D') && s[1] >= '0' && s[1] <= '9' {
			if len(parts) == 0 {
				return nil, s, false
			}
			label := parts[len(parts)-1]
			if s[0] == 'D' {
				label = "~" + label
			}
			parts = append(parts, label)
			s = s[2:]
			if !nested {
				return parts, s, true
			}
			continue
		}
		// Template argument list after a name: I...E - skip it, keep name.
		if s[0] == 'I' {
			end := skipTemplate(s)
			if end < 0 {
				break
			}
			s = s[end:]
			continue
		}
		n, digits := leadingNumber(s)
		if digits == 0 || n <= 0 || digits+n > len(s) {
			break
		}
		parts = append(parts, s[digits:digits+n])
		s = s[digits+n:]
		if !nested {
			// A single unqualified name: done (arguments follow).
			return parts, s, true
		}
	}
	if nested {
		return parts, s, len(parts) > 0
	}
	return parts, s, len(parts) > 0
}

func leadingNumber(s string) (int, int) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 {
		return 0, 0
	}
	n, err := strconv.Atoi(s[:i])
	if err != nil {
		return 0, 0
	}
	return n, i
}

// skipTemplate returns the index just past a balanced I...E block.
func skipTemplate(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case 'I':
			depth++
		case 'E':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

// SplitClassMethod splits a (demangled) symbol into namespace, class and
// method. It understands "Ns::Class::Method" and the common C-style
// "Class_Method" convention (both parts capitalised). inferred is true
// when the underscore convention was used.
func SplitClassMethod(name string) (namespace, class, method string, inferred bool) {
	if strings.Contains(name, "::") {
		parts := strings.Split(name, "::")
		method = parts[len(parts)-1]
		if len(parts) >= 2 {
			class = parts[len(parts)-2]
		}
		if len(parts) >= 3 {
			namespace = strings.Join(parts[:len(parts)-2], "::")
		}
		return namespace, class, method, false
	}
	if i := strings.Index(name, "_"); i > 0 && i < len(name)-1 {
		prefix, suffix := name[:i], name[i+1:]
		if isUpper(prefix[0]) && isUpper(suffix[0]) && isIdent(prefix) {
			return "", prefix, suffix, true
		}
	}
	return "", "", name, false
}

func isUpper(b byte) bool { return b >= 'A' && b <= 'Z' }

func isIdent(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return len(s) > 0
}
