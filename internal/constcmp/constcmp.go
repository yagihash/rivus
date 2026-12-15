// Package constcmp holds the one rule that says when two constants may be compared: ir (constant branches) and taint
// (guards) both fold comparisons, and must not decide it differently. One difference is meant: a Dart bool against an int is
// decided by the guards (taint.foldCompare: never equal), while the pruning of constant branches leaves it undecided, which is the
// conservative side.
package constcmp

import (
	"go/constant"
	"go/token"
)

// Operators maps the comparison operators of the IR to their tokens.
var Operators = map[string]token.Token{
	"==": token.EQL, "!=": token.NEQ, "<": token.LSS, "<=": token.LEQ, ">": token.GTR, ">=": token.GEQ,
}

// Comparable reports whether go/constant can compare the two values: it takes no mixed kinds (an int against a string)
// and no order on bools. Anything else is left undecided.
func Comparable(l constant.Value, op token.Token, r constant.Value) bool {
	lk, rk := l.Kind(), r.Kind()
	numeric := func(k constant.Kind) bool { return k == constant.Int || k == constant.Float }
	switch {
	case numeric(lk) && numeric(rk):
		return true
	case lk != rk:
		return false
	case lk == constant.Bool:
		return op == token.EQL || op == token.NEQ
	case lk == constant.String:
		return true
	}
	return false
}

// Align turns a bool and an int that is 0 or 1 into two ints (false is 0, true is 1), so that they can be compared. Rust's MIR
// switches on a bool as `switchInt(c)` with the value 0 for `false`, which the extractor writes as `c == 0` with an int constant;
// a bool constant that a caller passes then meets an int 0. Only the guards of taint use it, and only for Rust: the pruning of constant branches (ir) is not on for Rust, and
// for Go a bool against an int stays undecided; for Dart the guards decide it (never equal, see taint.foldCompare) while PruneConstBranches leaves it undecided. A bool against another int, or any other pair, is returned as it is.
func Align(l, r constant.Value) (constant.Value, constant.Value) {
	toInt := func(b, i constant.Value) (constant.Value, bool) {
		if b.Kind() != constant.Bool || i.Kind() != constant.Int {
			return nil, false
		}
		if v, ok := constant.Int64Val(i); !ok || (v != 0 && v != 1) {
			return nil, false
		}
		if constant.BoolVal(b) {
			return constant.MakeInt64(1), true
		}
		return constant.MakeInt64(0), true
	}
	if n, ok := toInt(l, r); ok {
		return n, r
	}
	if n, ok := toInt(r, l); ok {
		return l, n
	}
	return l, r
}
