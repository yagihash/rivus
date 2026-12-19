package model

import "strings"

// MatchSymbolPattern reports whether sym matches pattern, where `*` is any run of characters (a `/` included) and the rest is literal.
func MatchSymbolPattern(pattern, sym string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == sym
	}
	if !strings.HasPrefix(sym, parts[0]) {
		return false
	}
	sym = sym[len(parts[0]):]
	last := parts[len(parts)-1]
	for _, p := range parts[1 : len(parts)-1] {
		i := strings.Index(sym, p)
		if i < 0 {
			return false
		}
		sym = sym[i+len(p):]
	}
	return strings.HasSuffix(sym, last)
}
