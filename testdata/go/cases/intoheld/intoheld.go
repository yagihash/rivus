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

// An interface holds what a decode writes through only where that is a pointer.

func PointerToMapInInterface() {
	m := map[string]string{}
	var x any = &m
	_ = json.Unmarshal([]byte(lib.Source()), &x) // @source(pointer_to_map_in_interface)
	lib.Sink(m["a"])                             // @sink(pointer_to_map_in_interface)
}

func NamedInterface() {
	o := &E{}
	var x error = o
	_ = json.Unmarshal([]byte(lib.Source()), &x) // @source(named_interface)
	lib.Sink(o.A)                                // @sink(named_interface)
}

func InterfaceField() {
	o := &T{}
	h := struct{ F any }{F: o}
	_ = json.Unmarshal([]byte(lib.Source()), &h.F) // @source(interface_field)
	lib.Sink(o.A)                                  // @sink(interface_field)
}

func InterfaceElement() {
	o := &T{}
	x := []any{o}
	_ = json.Unmarshal([]byte(lib.Source()), &x[0]) // @source(interface_element)
	lib.Sink(o.A)                                   // @sink(interface_element)
}

// The interface holds the pointer or the map: only what the pointer points to is written.
func PointerOrMap(b bool) {
	o := &T{}
	m := map[string]string{}
	var x any = o
	if b {
		x = m
	}
	_ = json.Unmarshal([]byte(lib.Source()), &x) // @source(pointer_or_map)
	lib.Sink(o.A)                                // @sink(pointer_or_map)
	lib.Sink(m["a"])
}

// The map is put into an interface elsewhere: the variable of the map type is decoded into all the same.
func MapAlsoInInterface() {
	m := map[string]string{}
	var other any = m
	h := struct{ F any }{F: m}
	x := m
	_ = json.Unmarshal([]byte(lib.Source()), &x) // @source(map_also_in_interface)
	lib.Sink(m["a"])                             // @sink(map_also_in_interface)
	_, _ = other, h
}

// The array is in one interface as a slice and in another by its address: the decode into the second writes it.
func ArrayAlsoSliced() {
	var a [2]string
	h := struct{ F any }{F: a[:]}
	var x any = &a
	_ = json.Unmarshal([]byte(lib.Source()), &x) // @source(array_also_sliced)
	lib.Sink(a[0])                               // @sink(array_also_sliced)
	_ = h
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

// A decode puts a new value in the place of a map or a slice that an interface holds.
func MapInInterface() {
	m := map[string]string{}
	var x any = m
	_ = json.Unmarshal([]byte(lib.Source()), &x)
	lib.Sink(m["a"])
}

func SliceInInterface() {
	s := []string{"a"}
	var x any = s
	_ = json.NewDecoder(strings.NewReader(lib.Source())).Decode(&x)
	lib.Sink(s[0])
}

func MapInInterfaceXML() {
	m := map[string]string{}
	var x any = m
	_ = xml.Unmarshal([]byte(lib.Source()), &x)
	lib.Sink(m["a"])
}

func SliceInInterfaceXML() {
	s := []string{"a"}
	var x any = s
	_ = xml.NewDecoder(strings.NewReader(lib.Source())).Decode(&x)
	lib.Sink(s[0])
}

type M map[string]string

func (M) Error() string { return "" }

func MapInNamedInterface() {
	m := M{}
	var x error = m
	_ = json.Unmarshal([]byte(lib.Source()), &x)
	lib.Sink(m["a"])
}

func MapInCopiedInterface() {
	m := map[string]string{}
	var x any = m
	y := x
	_ = json.Unmarshal([]byte(lib.Source()), &y)
	lib.Sink(m["a"])
}

func MapInInterfaceField() {
	m := map[string]string{}
	h := struct{ F any }{F: m}
	_ = json.Unmarshal([]byte(lib.Source()), &h.F)
	lib.Sink(m["a"])
}

func MapInInterfaceElement() {
	m := map[string]string{}
	x := []any{m}
	_ = json.Unmarshal([]byte(lib.Source()), &x[0])
	lib.Sink(m["a"])
}
