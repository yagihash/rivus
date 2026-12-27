// Package capwide holds a closure that captured a closure that captured more closures than a summary keeps apart, each
// that captured a value: what they captured is below more than one step of a captured value, which a read of the first
// step does not read, so a summary must keep it when it widens. The closure that is returned calls itself by way of
// build, so its next summary depends on the widened one.
package capwide

import "example.com/cases/lib"

func build(v string, n int) func() string {
	l0 := func() string { return v }
	l1 := func() string { return v }
	l2 := func() string { return v }
	l3 := func() string { return v }
	l4 := func() string { return v }
	l5 := func() string { return v }
	l6 := func() string { return v }
	l7 := func() string { return v }
	l8 := func() string { return v }
	l9 := func() string { return v }
	l10 := func() string { return v }
	l11 := func() string { return v }
	l12 := func() string { return v }
	l13 := func() string { return v }
	l14 := func() string { return v }
	l15 := func() string { return v }
	l16 := func() string { return v }
	l17 := func() string { return v }
	l18 := func() string { return v }
	l19 := func() string { return v }
	l20 := func() string { return v }
	l21 := func() string { return v }
	l22 := func() string { return v }
	l23 := func() string { return v }
	l24 := func() string { return v }
	l25 := func() string { return v }
	mid := func() string {
		return l0() + l1() + l2() + l3() + l4() + l5() + l6() + l7() + l8() + l9() + l10() + l11() + l12() + l13() + l14() + l15() + l16() + l17() + l18() + l19() + l20() + l21() + l22() + l23() + l24() + l25()
	}
	holder := func() string { return mid() }
	return func() string {
		if n > 0 {
			return build("", n-1)() + holder()
		}
		return holder()
	}
}

func ThroughTwoCaptures() {
	x := lib.Source()       // @source(deep)
	lib.Sink(build(x, 1)()) // @sink(deep)
}

type fields struct {
	F0  string
	F1  string
	F2  string
	F3  string
	F4  string
	F5  string
	F6  string
	F7  string
	F8  string
	F9  string
	F10 string
	F11 string
	F12 string
	F13 string
	F14 string
	F15 string
	F16 string
	F17 string
	F18 string
	F19 string
	F20 string
	F21 string
	F22 string
	F23 string
	F24 string
	F25 string
}

// buildFields has more fields of one captured object in a closure that calls itself than a summary keeps apart: they are
// merged into the step of the object, and the next summary of that closure is made from the merged one.
func buildFields(s *fields) func() string {
	var mid func(int) string
	mid = func(n int) string {
		if n > 0 {
			return mid(n-1) + s.F0 + s.F1 + s.F2 + s.F3 + s.F4 + s.F5 + s.F6 + s.F7 + s.F8 + s.F9 + s.F10 + s.F11 + s.F12 + s.F13 + s.F14 + s.F15 + s.F16 + s.F17 + s.F18 + s.F19 + s.F20 + s.F21 + s.F22 + s.F23 + s.F24 + s.F25
		}
		return ""
	}
	holder := func() string { return mid(2) }
	return func() string { return holder() }
}

func MergedBelowTwoCaptures() {
	s := &fields{F7: lib.Source()} // @source(merged)
	lib.Sink(buildFields(s)())     // @sink(merged)
}
