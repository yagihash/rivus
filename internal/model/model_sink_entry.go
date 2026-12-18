package model

import "strings"

// ArgEntryCond is a condition on a map that a call is given, read from the constants that write it: the sink does
// not apply when the map has an entry whose key is Key and whose value is one of Values. It is for a rule of the
// kind "a response whose Content-Type is JSON is not a place where HTML is injected": `unless_arg_entry` on a sink.
//
// The argument is Named (a named parameter, Dart) or Arg (a position, the receiver not counted). The map is read
// only where it is written as constants: a literal in the call's own argument, or a top-level variable that is never
// assigned again and whose value is a literal. A map from anywhere else (a parameter, a call's result), a key that
// is not a constant, or a value that is not one never satisfies the condition, so the sink stays (a condition on a
// value can only take a sink away when the value is known).
type ArgEntryCond struct {
	Arg   *int   `yaml:"arg"`
	Named string `yaml:"named"`
	Key   string `yaml:"key"`
	// IgnoreCase compares the key without regard to case (HTTP header names).
	IgnoreCase bool `yaml:"ignore_case"`
	// Values are the values that satisfy the condition. One that starts with `*` is a suffix (`*+json`).
	Values []string `yaml:"values"`
	// MediaType reads the value as a media type: what follows the first `;` (the parameters, `charset=...`) is
	// dropped, and the rest is compared without regard to case and to the spaces around it.
	MediaType bool `yaml:"media_type"`
}

// KeyMatches reports whether a key of the map is the one the condition is about.
func (c *ArgEntryCond) KeyMatches(k string) bool {
	if c.IgnoreCase {
		return strings.EqualFold(k, c.Key)
	}
	return k == c.Key
}

// ValueMatches reports whether a constant value is one of Values.
func (c *ArgEntryCond) ValueMatches(v string) bool {
	if c.MediaType {
		if i := strings.IndexByte(v, ';'); i >= 0 {
			v = v[:i]
		}
		v = strings.ToLower(strings.TrimSpace(v))
	}
	for _, x := range c.Values {
		if suffix, ok := strings.CutPrefix(x, "*"); ok {
			if len(v) > len(suffix) && strings.HasSuffix(v, suffix) {
				return true
			}
			continue
		}
		if v == x {
			return true
		}
	}
	return false
}
