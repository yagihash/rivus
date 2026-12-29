// Package intoheld decodes into the address of a variable. What the variable holds is written too: the object a
// pointer, an interface, a map or a slice in it refers to (a move with into_held).
package intoheld

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"strings"

	"example.com/cases/lib"
)

type T struct{ A string }

type E struct{ A string }

func (e *E) Error() string { return e.A }

func Pointer() {
	o := &T{}
	x := o
	_ = json.Unmarshal([]byte(lib.Source()), &x) // @source(pointer)
	lib.Sink(o.A)                                // @sink(pointer)
}

func Interface() {
	o := &T{}
	var x any = o
	_ = json.Unmarshal([]byte(lib.Source()), &x) // @source(interface)
	lib.Sink(o.A)                                // @sink(interface)
}

func Map() {
	m := map[string]string{}
	x := m
	_ = json.Unmarshal([]byte(lib.Source()), &x) // @source(map)
	lib.Sink(m["a"])                             // @sink(map)
}

func Slice() {
	s := make([]string, 1, 4)
	x := s
	_ = json.Unmarshal([]byte(lib.Source()), &x) // @source(slice)
	lib.Sink(s[0])                               // @sink(slice)
}

func PointerToPointer() {
	o := &T{}
	p := o
	x := &p
	_ = json.Unmarshal([]byte(lib.Source()), x) // @source(pointer_to_pointer)
	lib.Sink(o.A)                               // @sink(pointer_to_pointer)
}

func Field() {
	o := &T{}
	h := struct{ P *T }{P: o}
	_ = json.Unmarshal([]byte(lib.Source()), &h.P) // @source(field)
	lib.Sink(o.A)                                  // @sink(field)
}

func Decoder() {
	o := &T{}
	x := o
	_ = json.NewDecoder(strings.NewReader(lib.Source())).Decode(&x) // @source(decoder)
	lib.Sink(o.A)                                                   // @sink(decoder)
}

func XML() {
	o := &T{}
	x := o
	_ = xml.Unmarshal([]byte(lib.Source()), &x) // @source(xml)
	lib.Sink(o.A)                               // @sink(xml)
}

func XMLDecoder() {
	o := &T{}
	x := o
	_ = xml.NewDecoder(strings.NewReader(lib.Source())).Decode(&x) // @source(xml_decoder)
	lib.Sink(o.A)                                                  // @sink(xml_decoder)
}

func putPointer(x *T, b []byte) { _ = json.Unmarshal(b, &x) }

func PointerParameter() {
	o := &T{}
	putPointer(o, []byte(lib.Source())) // @source(pointer_parameter)
	lib.Sink(o.A)                       // @sink(pointer_parameter)
}

func putMap(m map[string]string, b []byte) { _ = json.Unmarshal(b, &m) }

func MapParameter() {
	m := map[string]string{}
	putMap(m, []byte(lib.Source())) // @source(map_parameter)
	lib.Sink(m["a"])                // @sink(map_parameter)
}

func decode(b []byte, dst any) { _ = json.Unmarshal(b, dst) }

// A helper that decodes into what it is given, given the address of a variable.
func Helper() {
	o := &T{}
	x := o
	decode([]byte(lib.Source()), &x) // @source(helper)
	lib.Sink(o.A)                    // @sink(helper)
}

// The two below report a flow that does not happen: the variable holds another object when the call decodes into it. The
// analysis does not follow the order of the statements for what a variable whose address is taken holds. No finding is the
// right answer for both, and reading the order removes them.

func ReplacedBefore() {
	o := &T{}
	x := o
	x = &T{}
	_ = json.Unmarshal([]byte(lib.Source()), &x) // @source(replaced_before)
	lib.Sink(o.A)                                // @sink(replaced_before)
}

func AssignedAfter() {
	o := &T{}
	var x *T
	_ = json.Unmarshal([]byte(lib.Source()), &x) // @source(assigned_after)
	x = o
	lib.Sink(o.A) // @sink(assigned_after)
	_ = x
}

// Controls with no finding.

func FromNil() {
	o := &T{}
	var x *T
	_ = json.Unmarshal([]byte(lib.Source()), &x)
	lib.Sink(o.A)
}

// errors.As puts the error into the variable and leaves alone what it held.
func Replaces() {
	o := &E{}
	x := o
	errors.As(error(&E{A: lib.Source()}), &x)
	lib.Sink(o.A)
}
