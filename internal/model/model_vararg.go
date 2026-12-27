package model

import (
	"strconv"
	"strings"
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

// VarargSet is the variadic elements that a sink names (Sink.Varargs): every one, or those at the places of Index. A model
// file says them as the positions `varargs` and `varargN`.
type VarargSet struct {
	All   bool
	Index []int
}

// Empty reports whether the set names no element.
func (v VarargSet) Empty() bool { return !v.All && len(v.Index) == 0 }
