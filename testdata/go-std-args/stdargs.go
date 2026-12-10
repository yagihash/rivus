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

// JoinSeparator: the separator is a guess (line 37: with a caveat); the elements are sure (line 42).
func JoinSeparator() {
	s := SourceString()
	SinkString(strings.Join([]string{"a"}, s))
}

func JoinElement() {
	s := SourceString()
	SinkString(strings.Join([]string{s}, ","))
}
