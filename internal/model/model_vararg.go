package model

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
)

// The variadic arguments of a call are one operand, the last one: the slice they are packed in (Go; Dart and Rust have
// no variadic functions, and a rule of theirs does not write these). `argN` names that slice as a whole. `varargs`
// names its elements and `varargK` the element k (from 0): a flow from either reads what was put into the slice, and a
// flow to either writes through the pointers that are its elements (`fmt.Sscanf(s, f, &a, &b)`), not into the slice.
// Where the elements cannot be told apart (`f(x...)` of a slice made elsewhere), `varargK` is every element and the
// flow says so.
const (
	SelVararg = "vararg"

	varargsAll   = "varargs"
	varargPrefix = "vararg"
)

// parseVararg parses `varargs` and `varargK`. ok is false for every other text.
func parseVararg(s string) (sel Selector, ok bool) {
	if s == varargsAll {
		return Selector{Kind: SelVararg, All: true}, true
	}
	rest, found := strings.CutPrefix(s, varargPrefix)
	// the digits of a number and nothing else, as for argN
	if !found || rest == "" || (len(rest) > 1 && rest[0] == '0') || strings.Trim(rest, "0123456789") != "" {
		return Selector{}, false
	}
	n, err := strconv.Atoi(rest)
	if err != nil {
		return Selector{}, false
	}
	return Selector{Kind: SelVararg, Index: n}, true
}

// VarargSet is the `varargs` key of a sink: `varargs: all` (every variadic element is dangerous) or `varargs: [0, 2]`
// (the elements at those places are).
type VarargSet struct {
	All   bool
	Index []int
}

// Empty reports whether the set names no element.
func (v VarargSet) Empty() bool { return !v.All && len(v.Index) == 0 }

// UnmarshalYAML reads `all` or a list of places.
func (v *VarargSet) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode && n.Value == "all" {
		*v = VarargSet{All: true}
		return nil
	}
	var index []int
	if n.Kind != yaml.SequenceNode || n.Decode(&index) != nil || len(index) == 0 || slices.ContainsFunc(index, func(k int) bool { return k < 0 }) {
		return fmt.Errorf("line %d: varargs is all, or a list of places from 0 such as [0]", n.Line)
	}
	*v = VarargSet{Index: index}
	return nil
}
