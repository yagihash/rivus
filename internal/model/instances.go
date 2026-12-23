package model

import (
	"strings"
	"unicode"
)

// ExpandInstances makes the rows that name a method of a generic type or interface of Go without type arguments
// ((pkg.Iface).M, (*pkg.T).M, the param_type *pkg.T) rows of each instance that the program has (instances are the names
// with type arguments that the program uses: the symbols of methods, the types of parameters). A row written with its type
// arguments is for that one name, and adds to the rows of the bare one, as two rows of one name do.
func (r *Rules) ExpandInstances(instances []string) {
	byBare := map[string][]string{}
	seen := map[string]bool{}
	for _, name := range instances {
		bare := StripTypeArgs(name)
		if bare != name && !seen[name] {
			seen[name] = true
			byBare[bare] = append(byBare[bare], name)
		}
	}
	if len(byBare) == 0 {
		return
	}
	r.copyRows(func(key string) []string { return byBare[key] })
}

// StripTypeArgs removes the type arguments of Go from the name of a method or a type, however nested. The brackets of a
// slice, an array and a map are not type arguments and stay: []*p.T[int] is []*p.T.
func StripTypeArgs(s string) string {
	if !strings.Contains(s, "[") {
		return s
	}
	var b strings.Builder
	depth := 0
	for i := range len(s) {
		switch c := s[i]; {
		case c == '[' && (depth > 0 || typeArgsAt(s, i)):
			depth++
		case c == ']' && depth > 0:
			depth--
		case depth == 0:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// typeArgsAt reports whether the `[` at i opens type arguments: it follows a name, which is not the keyword map.
func typeArgsAt(s string, i int) bool {
	j := i
	for j > 0 && (s[j-1] == '_' || s[j-1] >= 0x80 || unicode.IsLetter(rune(s[j-1])) || unicode.IsDigit(rune(s[j-1]))) {
		j--
	}
	return j < i && s[j:i] != "map"
}
