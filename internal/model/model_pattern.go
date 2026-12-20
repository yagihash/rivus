package model

import (
	"strings"

	"go.yaml.in/yaml/v4"
)

// SymbolPattern is a pattern for the symbol of a function, where `*` is any run of characters (a `/` included) and the rest is
// literal. It is split once, when the model is read; the zero value is the empty pattern, which matches every symbol.
type SymbolPattern struct {
	raw   string
	parts []string
}

// NewSymbolPattern splits pattern at its `*`.
func NewSymbolPattern(pattern string) SymbolPattern {
	return SymbolPattern{raw: pattern, parts: strings.Split(pattern, "*")}
}

// IsZero reports whether the pattern is empty.
func (p SymbolPattern) IsZero() bool { return p.raw == "" }

// String is the pattern as it was written.
func (p SymbolPattern) String() string { return p.raw }

// UnmarshalYAML reads the pattern from a string.
func (p *SymbolPattern) UnmarshalYAML(n *yaml.Node) error {
	var s string
	if err := n.Decode(&s); err != nil {
		return err
	}
	*p = NewSymbolPattern(s)
	return nil
}

// MarshalYAML writes the pattern as a string.
func (p SymbolPattern) MarshalYAML() (any, error) { return p.raw, nil }

// Match reports whether sym matches the pattern; the empty pattern matches every symbol.
func (p SymbolPattern) Match(sym string) bool {
	if p.raw == "" {
		return true
	}
	parts := p.parts
	if len(parts) == 1 {
		return p.raw == sym
	}
	if !strings.HasPrefix(sym, parts[0]) {
		return false
	}
	sym = sym[len(parts[0]):]
	last := parts[len(parts)-1]
	for _, q := range parts[1 : len(parts)-1] {
		i := strings.Index(sym, q)
		if i < 0 {
			return false
		}
		sym = sym[i+len(q):]
	}
	return strings.HasSuffix(sym, last)
}
