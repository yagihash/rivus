// Package constidx: the elements of an array or a slice that a constant index names (a key of a composite literal,
// s[2]) are told apart. A function whose name ends in F has a flow, one that ends in C has none.
package constidx

import (
	"sort"

	"example.com/cases/lib"
)

var n = 1 // not a constant

func get0(p []string) string    { return p[0] }
func get1(p []string) string    { return p[1] }
func set1(p []string, v string) { p[1] = v }
func tail(p []string) []string  { return p[1:] }
func first(a ...string) string  { return a[0] }

type holder struct{ v []string }

func KeyF() {
	s := []string{2: "a", 0: lib.Source()}
	lib.SinkAny(s[0])
}

func KeyC() {
	s := []string{2: "a", 0: lib.Source()}
	lib.SinkAny(s[2])
}

func PositionF() {
	s := []string{lib.Source(), "b"}
	lib.SinkAny(s[0])
}

func PositionC() {
	s := []string{lib.Source(), "b"}
	lib.SinkAny(s[1])
}

func ArrayF() {
	a := [2]string{"x", lib.Source()}
	lib.SinkAny(a[1])
}

func ArrayC() {
	a := [2]string{"x", lib.Source()}
	lib.SinkAny(a[0])
}

func ArrayCopyF() {
	a := [2]string{"x", lib.Source()}
	b := a
	lib.SinkAny(b[1])
}

func ArrayCopyC() {
	a := [2]string{"x", lib.Source()}
	b := a
	lib.SinkAny(b[0])
}

func StoreF() {
	s := make([]string, 3)
	s[1] = lib.Source()
	lib.SinkAny(s[1])
}

func StoreC() {
	s := make([]string, 3)
	s[1] = lib.Source()
	lib.SinkAny(s[0])
}

// a write at an index that is not a constant is seen by every constant read
func DynamicWriteF() {
	s := make([]string, 3)
	s[n] = lib.Source()
	lib.SinkAny(s[0])
}

// a read at an index that is not a constant sees every constant write
func DynamicReadF() {
	s := make([]string, 3)
	s[2] = lib.Source()
	lib.SinkAny(s[n])
}

func DynamicReadC() {
	s := make([]string, 3)
	s[2] = "k"
	_ = lib.Source()
	lib.SinkAny(s[n])
}

// a constant beyond the bound is any element
func FarF() {
	s := make([]string, 40)
	s[30] = lib.Source()
	lib.SinkAny(s[31])
}

func RangeF() {
	s := []string{"a", lib.Source()}
	for _, v := range s {
		lib.SinkAny(v)
	}
}

func RangeC() {
	s := []string{"a", "b"}
	_ = lib.Source()
	for _, v := range s {
		lib.SinkAny(v)
	}
}

func AppendF() {
	s := append([]string{"a"}, lib.Source())
	lib.SinkAny(s[1])
}

func ElementAddressF() {
	s := make([]string, 2)
	p := &s[1]
	*p = lib.Source()
	lib.SinkAny(s[1])
}

// the first element of a slice that starts at the second is the second of the slice it was made from
func SubSliceReadF() {
	s := []string{"a", lib.Source()}
	t := s[1:]
	lib.SinkAny(t[0])
}

func SubSliceReadC() {
	s := []string{"a", lib.Source()}
	t := s[1:]
	_ = t
	lib.SinkAny(s[0])
}

// a write through the sub-slice reaches the element of the slice it was made from
func SubSliceWriteF() {
	s := make([]string, 2)
	t := s[1:]
	t[0] = lib.Source()
	lib.SinkAny(s[1])
}

func SubSliceWriteBeforeF() {
	s := make([]string, 2)
	t := s[1:]
	t[0] = lib.Source()
	lib.SinkAny(s[0]) // not the element, but the place of the element in a sub-slice is not kept
}

// a slice that starts at the first element keeps the places
func PrefixWriteC() {
	s := make([]string, 2)
	t := s[:1]
	t[0] = lib.Source()
	lib.SinkAny(s[1])
}

func PrefixWriteF() {
	s := make([]string, 2)
	t := s[:1]
	t[0] = lib.Source()
	lib.SinkAny(s[0])
}

func SubSliceOverwriteC() {
	s := []string{lib.Source(), "b"}
	t := s[1:]
	t[0] = "c"
	lib.SinkAny(s[1])
}

func ParamReadF() {
	s := []string{lib.Source(), "b"}
	lib.SinkAny(get0(s))
}

func ParamReadC() {
	s := []string{lib.Source(), "b"}
	lib.SinkAny(get1(s))
}

func ParamWriteF() {
	s := make([]string, 2)
	set1(s, lib.Source())
	lib.SinkAny(s[1])
}

func ParamWriteC() {
	s := make([]string, 2)
	set1(s, lib.Source())
	lib.SinkAny(s[0])
}

// a sub-slice given to a function: its element 0 is the element 1
func ParamSubSliceF() {
	s := []string{"a", lib.Source()}
	lib.SinkAny(get0(s[1:]))
}

func ReturnSubSliceF() {
	t := tail([]string{"a", lib.Source()})
	lib.SinkAny(t[0])
}

func FieldSubSliceF() {
	var h holder
	s := []string{"a", lib.Source()}
	h.v = s[1:]
	lib.SinkAny(h.v[0])
}

func VariadicF() {
	lib.SinkAny(first(lib.Source(), "b"))
}

func VariadicC() {
	lib.SinkAny(first("a", lib.Source()))
}

func AppendAnyF() {
	s := append([]string{"a"}, lib.Source())
	lib.SinkAny(s[0])
}

func AppendOnlyF() {
	var s []string
	s = append(s, lib.Source())
	lib.SinkAny(s[0])
}

func AppendOnly1F() {
	var s []string
	s = append(s, lib.Source())
	lib.SinkAny(s[1])
}

func AppendLit0F() {
	s := append([]string{"a"}, "b")
	_ = s
	t := append([]string{}, lib.Source())
	lib.SinkAny(t[1])
}

// a sort moves the elements: what was the second is now any of them
func SortF() {
	s := []string{"b", lib.Source()}
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	lib.SinkAny(s[0])
}
