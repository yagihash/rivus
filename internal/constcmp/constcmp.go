// Package constcmp holds the one rule that says what a comparison of two constants is: ir (constant branches) and taint
// (guards) both fold comparisons through Fold, so they cannot decide a pair differently. What depends on the language (a bool
// against an int) is decided there too.
package constcmp

import (
	"go/constant"
	"go/token"

	"github.com/yagihash/rivus/internal/lang"
)

// Operators maps the comparison operators of the IR to their tokens.
var Operators = map[string]token.Token{
	"==": token.EQL, "!=": token.NEQ, "<": token.LSS, "<=": token.LEQ, ">": token.GTR, ">=": token.GEQ,
}

// Fold decides the comparison l op r of two constants in a function of the language lg. The second result is false when
// it stays undecided. A bool against an int is the only pair that depends on the language: Rust's switchInt on a bool
// is written as `c == 0` with an int, so the bool is aligned to 0/1; in Dart a bool never equals an int (`==` is always
// false, `!=` always true); in Go it does not compile, so it stays undecided.
func Fold(lg lang.Lang, l constant.Value, op token.Token, r constant.Value) (bool, bool) {
	switch lg {
	case lang.Rust:
		l, r = align(l, r)
	case lang.Dart:
		if (op == token.EQL || op == token.NEQ) && (l.Kind() == constant.Bool && r.Kind() == constant.Int || l.Kind() == constant.Int && r.Kind() == constant.Bool) {
			return op == token.NEQ, true
		}
	case lang.Go:
	default:
		panic("constcmp: unknown language " + string(lg))
	}
	if canCompare(l, op, r) {
		return constant.Compare(l, op, r), true
	}
	return false, false
}

// canCompare reports whether go/constant can compare the two values: it takes no mixed kinds (an int against a string)
// and no order on bools. Anything else is left undecided.
func canCompare(l constant.Value, op token.Token, r constant.Value) bool {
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

// align turns a bool and an int that is 0 or 1 into two ints (false is 0, true is 1), so that they can be compared. Rust's MIR
// switches on a bool as `switchInt(c)` with the value 0 for `false`, which the extractor writes as `c == 0` with an int constant;
// a bool constant that a caller passes then meets an int 0. A bool against another int, or any other pair, is returned as it is.
func align(l, r constant.Value) (constant.Value, constant.Value) {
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
