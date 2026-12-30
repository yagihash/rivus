// Package assertsame: a pointer asserted out of an interface value that was converted in the same function is the pointer
// that was put in, so what is written through it is written to what the caller passed. A generic function read for a
// pointer type does that with any(x).
package assertsame

import "example.com/cases/lib"

type obj struct{ val, rest string }

type other struct{ val string }

func (o *obj) String() string { return o.rest }

type named interface{ String() string }

type same = obj

type ptr = *obj

func markAssert[E any](x E, v string) {
	if b, ok := any(x).(*obj); ok {
		b.val = v
	}
}

func markSingle[E any](x E, v string) {
	any(x).(*obj).val = v
}

func markSwitch[E any](x E, v string) {
	switch b := any(x).(type) {
	case *obj:
		b.val = v
	}
}

func markPointer[E any](x *E, v string) {
	if b, ok := any(x).(*obj); ok {
		b.val = v
	}
}

func markOther[E any](x E, v string) {
	switch b := any(x).(type) {
	case *other:
		b.val = v
	}
}

func markNamed(x named, v string) {
	if b, ok := any(x).(*obj); ok {
		b.val = v
	}
}

func Assert() {
	a, c := &obj{}, &obj{}
	markAssert(a, lib.Source()) // @source(assert)
	markAssert(c, "")
	lib.Sink(a.val)  // @sink(assert)
	lib.Sink(a.rest) // @sink(none)
	lib.Sink(c.val)  // @sink(none)
}

func Single() {
	a := &obj{}
	markSingle(a, lib.Source()) // @source(single)
	lib.Sink(a.val)             // @sink(single)
	lib.Sink(a.rest)            // @sink(none)
}

func Switch() {
	a := &obj{}
	markSwitch(a, lib.Source()) // @source(switch)
	lib.Sink(a.val)             // @sink(switch)
	lib.Sink(a.rest)            // @sink(none)
}

func Pointer() {
	a := &obj{}
	markPointer(a, lib.Source()) // @source(pointer)
	lib.Sink(a.val)              // @sink(pointer)
	lib.Sink(a.rest)             // @sink(none)
}

// The assertion to another type fails for this pointer: nothing is written to it.
func Other() {
	a := &obj{}
	markOther(a, lib.Source())
	lib.Sink(a.val) // @sink(none)
}

// A struct passed by value is a copy.
func Value() {
	a := obj{}
	markAssert(a, lib.Source())
	lib.Sink(a.val) // @sink(none)
}

func Named() {
	a := &obj{}
	markNamed(a, lib.Source()) // @source(named)
	lib.Sink(a.val)            // @sink(named)
	lib.Sink(a.rest)           // @sink(none)
}

// An alias is the same type: on the converted side, on the asserted side, and on both sides of a plain assertion.
// markAliased is called with the alias only, so the body read for it spells the type argument with the alias.
func markAliased[E any](x E, v string) {
	if b, ok := any(x).(*obj); ok {
		b.val = v
	}
}

func AliasConverted() {
	a := &same{}
	markAliased(a, lib.Source()) // @source(converted)
	lib.Sink(a.val)              // @sink(converted)
}

func AliasAsserted() {
	a := &obj{}
	any(a).(ptr).val = lib.Source() // @source(asserted)
	lib.Sink(a.val)                 // @sink(asserted)
}

func AliasValue() {
	a := &same{}
	any(a).(*obj).val = lib.Source() // @source(value)
	lib.Sink(a.val)                  // @sink(value)
}

func Either(first bool) {
	a, b, c := &obj{}, &obj{}, &obj{}
	var x any = a
	if !first {
		x = b
	}
	x.(*obj).val = lib.Source() // @source(either)
	lib.Sink(a.val)             // @sink(either)
	lib.Sink(b.val)             // @sink(either)
	lib.Sink(c.val)             // @sink(none)
}
