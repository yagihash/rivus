// Package elemnote: a flow that goes through the elements of a container that are told apart (a constant index of an array or a
// slice) has no container_element_imprecision note; one that goes through elements that are not (an index that is not a constant, a
// range, a map, a write through the index of another reference) has it. A function whose name ends in N has no note, one that
// ends in U has one.
package elemnote

import "example.com/cases/lib"

var n = 1 // not a constant

func first(a ...string) string { return a[0] }
func get0(p []string) string   { return p[0] }

func PositionN() {
	s := []string{lib.Source(), "b"}
	lib.SinkAny(s[0])
}

func StoreN() {
	s := make([]string, 3)
	s[1] = lib.Source()
	lib.SinkAny(s[1])
}

func ArrayN() {
	var a [3]string
	a[2] = lib.Source()
	lib.SinkAny(a[2])
}

func CopyN() {
	s := []string{lib.Source(), "b"}
	t := s
	lib.SinkAny(t[0])
}

func VariadicN() {
	lib.SinkAny(first(lib.Source(), "b"))
}

func ParamN() {
	s := []string{lib.Source(), "b"}
	lib.SinkAny(get0(s))
}

func WholeN() {
	s := []string{lib.Source(), "b"}
	lib.SinkAny(s)
}

func DynamicReadU() {
	s := make([]string, 3)
	s[2] = lib.Source()
	lib.SinkAny(s[n])
}

func DynamicWriteU() {
	s := make([]string, 3)
	s[n] = lib.Source()
	lib.SinkAny(s[0])
}

func RangeU() {
	s := []string{"a", lib.Source()}
	for _, v := range s {
		lib.SinkAny(v)
	}
}

func AliasWriteU() {
	s := make([]string, 3)
	t := s
	t[n] = lib.Source()
	lib.SinkAny(s[0])
}

func MapU() {
	m := map[string]string{"a": lib.Source()}
	lib.SinkAny(m["a"])
}

type item struct{ x, y string }

// the field of a constant element of a slice of structs: the address of the element is the element 0, then the field
func FieldOfElementN() {
	s := []item{{x: lib.Source(), y: "b"}}
	lib.SinkAny(s[0].x)
}

// the field of an element that the index does not name (a variable) is any element
func FieldOfDynamicElementU() {
	s := []item{{y: lib.Source()}}
	lib.SinkAny(s[n-1].y)
}

// the other element holds the source
func FieldOfOtherElementC() {
	s := []item{{x: lib.Source()}, {x: "a"}}
	lib.SinkAny(s[1].x)
}
