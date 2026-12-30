// Package ifaceparam writes through the address of an interface parameter, and through a reference asserted out of a
// variable of an interface type. What is written reaches the object that the caller put in the interface.
package ifaceparam

import (
	"encoding/json"

	"example.com/cases/lib"
)

type O struct{ A string }

func decode(s string, x any) { _ = json.Unmarshal([]byte(s), &x) }

func Decode() {
	o := &O{}
	decode(lib.Source(), o) // @source(decode)
	lib.Sink(o.A)           // @sink(decode)
}

func through(s string, x *any) { (*x).(*O).A = s }

func Asserted() {
	o := &O{}
	var x any = o
	through(lib.Source(), &x) // @source(asserted)
	lib.Sink(o.A)             // @sink(asserted)
}

type named interface{}

func throughNamed(s string, x *named) { (*x).(*O).A = s }

// A type assertion follows a variable of a named interface type too.
func Named() {
	o := &O{}
	var x named = o
	throughNamed(lib.Source(), &x) // @source(named)
	lib.Sink(o.A)                  // @sink(named)
}

func set(s string, x any) { through(s, &x) }

func Address() {
	o := &O{}
	set(lib.Source(), o) // @source(address)
	lib.Sink(o.A)        // @sink(address)
}

func pass(s string, x any) { set(s, x) }

func TwoCalls() {
	o := &O{}
	pass(lib.Source(), o) // @source(two_calls)
	lib.Sink(o.A)         // @sink(two_calls)
}

func captured(s string, x any) {
	func() { _ = json.Unmarshal([]byte(s), &x) }()
}

func Captured() {
	o := &O{}
	captured(lib.Source(), o) // @source(captured)
	lib.Sink(o.A)             // @sink(captured)
}

func mapThrough(s string, x *any) { (*x).(map[string]string)["a"] = s }

func setMap(s string, x any) { mapThrough(s, &x) }

func Map() {
	m := map[string]string{}
	setMap(lib.Source(), m) // @source(map)
	lib.Sink(m["a"])        // @sink(map)
}

func put(s string, x any) { x.(*O).A = s }

func unwrap(s string, x *any) { put(s, *x) }

func Unwrapped() {
	o := &O{}
	var x any = o
	unwrap(lib.Source(), &x) // @source(unwrapped)
	lib.Sink(o.A)            // @sink(unwrapped)
}

func decodeLoaded(s string, x *any) { _ = json.Unmarshal([]byte(s), *x) }

func Loaded() {
	o := &O{}
	var x any = o
	decodeLoaded(lib.Source(), &x) // @source(loaded)
	lib.Sink(o.A)                  // @sink(loaded)
}

func InPlace() {
	o := &O{}
	var x any = o
	p := &x
	(*p).(*O).A = lib.Source() // @source(in_place)
	lib.Sink(o.A)              // @sink(in_place)
}

// The controls: nothing flows.

// The interface holds a copy of the struct: the caller's variable is not written.
func Value() {
	o := O{}
	decode(lib.Source(), o)
	lib.Sink(o.A)
}

func OtherObject() {
	o, other := &O{}, &O{}
	set(lib.Source(), other)
	lib.Sink(o.A)
}

// A flow that is reported and does not happen, as for a pointer parameter: the parameter holds another object when it is
// written. The analysis does not follow the order of the statements for what a variable whose address is taken holds.
func replaced(s string, x any) {
	x = &O{}
	_ = json.Unmarshal([]byte(s), &x)
}

func ReplacedBefore() {
	o := &O{}
	replaced(lib.Source(), o) // @source(replaced_before)
	lib.Sink(o.A)             // @sink(replaced_before)
}

// Also reported and not happening: a decode puts a new value in the place of a map that an interface holds.
func DecodeMap() {
	m := map[string]string{}
	decode(lib.Source(), m) // @source(decode_map)
	lib.Sink(m["a"])        // @sink(decode_map)
}

func variable() *any { var x any = &O{}; return &x }

// The write is followed to nothing: what the variable holds is not known here, which a note says.
func Unfollowed() {
	p := variable()
	(*p).(*O).A = lib.Source() // unfollowed: returned
}

var kept = &O{}

func shared() any { return kept }

// What a call returned is not followed, whichever side the write is on: the caller says it for the callee.
func UnknownGiven() {
	x := shared()
	through(lib.Source(), &x) // unfollowed: given
}

// One value of the variable that is followed does not say that all are.
func UnknownBeside(c bool) {
	var x any = &O{}
	if c {
		x = shared()
	}
	p := &x
	(*p).(*O).A = lib.Source() // unfollowed: beside
}

var reg = map[string]*O{"a": {}}

func get() *O { return reg["a"] }

// A pointer that a call returned, made into the interface here, is not told.
func UnknownPointer() {
	var x any = get()
	p := &x
	(*p).(*O).A = lib.Source() // unfollowed: pointer
}

func UnknownPointerGiven() {
	var x any = get()
	through(lib.Source(), &x) // unfollowed: pointer given
}

func UnknownPointerOfTwo(c bool) {
	o := &O{}
	if c {
		o = get()
	}
	var x any = o
	p := &x
	(*p).(*O).A = lib.Source() // unfollowed: one of two pointers
}

func fill(x *any) { *x = shared() }

// What another function, or a closure, stores into the variable is not seen.
func Filled() {
	var x any = &O{}
	fill(&x)
	through(lib.Source(), &x) // unfollowed: filled
}

func Assigned() {
	var x any = &O{}
	func() { x = shared() }()
	p := &x
	(*p).(*O).A = lib.Source() // unfollowed: assigned
}

// What the called function stores into the variable of its caller, it says itself.
func replaceThrough(s string, x *any) {
	*x = shared()
	(*x).(*O).A = s // unfollowed: replaced
}

func Replaced() {
	var x any = &O{}
	replaceThrough(lib.Source(), &x)
}

// A variable that a value of its own content goes back into is walked once.
func Again() {
	var x any = &O{}
	p := &x
	x = (*p).(*O)
	(*p).(*O).A = lib.Source()
}

// A variable of a named interface type is one by its type, also where what is stored in it is not known.
func sharedNamed() named { return kept }

func UnknownNamed() {
	x := sharedNamed()
	throughNamed(lib.Source(), &x) // unfollowed: named
}

// A package variable is stored elsewhere.
var gx any = kept

func PackageVariable() {
	through(lib.Source(), &gx) // unfollowed: package variable
}

// An alias is the type behind it. Nothing else here has this one.
type anyAlias = any

func UnknownAlias() {
	var x anyAlias = shared()
	through(lib.Source(), &x) // unfollowed: alias
}

// A conversion between interfaces of the same methods is walked through.
func UnknownConverted() {
	var x any = sharedNamed()
	through(lib.Source(), &x) // unfollowed: converted
}

func Converted() {
	o := &O{}
	var x any = named(o)
	through(lib.Source(), &x) // @source(converted)
	lib.Sink(o.A)             // @sink(converted)
}

// A pointer of a defined type does not say by its name that it points to an interface.
type anyPointer *any

func definedThrough(s string, x anyPointer) { (*x).(*O).A = s }

func UnknownDefinedPointer() {
	var x any = shared()
	definedThrough(lib.Source(), &x) // unfollowed: defined pointer
}
