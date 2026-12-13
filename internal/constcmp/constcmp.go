// Package constcmp holds the one rule that says when two constants may be compared: ir (constant branches) and taint
// (guards) both fold comparisons, and must not decide it differently.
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
