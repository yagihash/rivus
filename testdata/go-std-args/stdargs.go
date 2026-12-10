// Package stdargs: the calls of the standard library whose arguments do not all go into the result.
package stdargs

import (
	"fmt"
	"strings"
)

func SourceString() string { return "1" }
func SinkInt(n int)        {}
func SinkString(s string)  {}

// TypeVerb: %T prints the type of the operand, not what it holds (line 17 does not flow).
func TypeVerb() {
	s := SourceString()
	r := fmt.Sprintf("%T", s)
	SinkString(r)
}

// ValueVerb: %v prints the value (line 24 flows).
func ValueVerb() {
	s := SourceString()
	r := fmt.Sprintf("%T %v", s, s)
	SinkString(r)
}

// ExtraOperand: an operand with no verb is printed in %!(EXTRA ...) with its value (line 31 flows).
func ExtraOperand() {
	s := SourceString()
	r := fmt.Sprintf("%T", 1, s)
	SinkString(r)
}

// NilExtraOperand: a nil operand is an operand too, so the one after it is extra and printed with its value (line 38 flows).
func NilExtraOperand() {
	s := SourceString()
	r := fmt.Sprintf("%T", nil, s)
	SinkString(r)
}

// JoinSeparator: the separator is a guess (line 44: with a caveat); the elements are sure (line 49).
func JoinSeparator() {
	s := SourceString()
	SinkString(strings.Join([]string{"a"}, s))
}

func JoinElement() {
	s := SourceString()
	SinkString(strings.Join([]string{s}, ","))
}
