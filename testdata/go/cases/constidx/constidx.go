// Package constidx: the elements of an array or a slice that a constant index names (a key of a composite literal,
// s[2]) are told apart. A function whose name ends in F has a flow, one that ends in C has none.
package constidx

import (
	"os"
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

// the places in a sub-slice are kept when its low bound is a constant: t[0] is s[1], not s[0]
func SubSliceWriteBeforeC() {
	s := make([]string, 2)
	t := s[1:]
	t[0] = lib.Source()
	lib.SinkAny(s[0])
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

// the element that the append adds is the second, not the first
func AppendAnyC() {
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
	lib.SinkAny(t[0])
}

// an append to an empty slice puts the element first: the second is not it
func AppendLit0C() {
	t := append([]string{}, lib.Source())
	lib.SinkAny(t[1])
}

// a sort moves the elements: what was the second is now any of them
func SortF() {
	s := []string{"b", lib.Source()}
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	lib.SinkAny(s[0])
}

// a sub-slice of a sub-slice adds the low bounds: u[0] is s[3]
func SubSubSliceF() {
	s := make([]string, 5)
	u := s[1:][2:]
	u[0] = lib.Source()
	lib.SinkAny(s[3])
}

func SubSubSliceC() {
	s := make([]string, 5)
	u := s[1:][2:]
	u[0] = lib.Source()
	lib.SinkAny(s[2])
}

func SubSubSliceReadF() {
	s := []string{"a", "b", "c", lib.Source(), "e"}
	u := s[2:][1:]
	lib.SinkAny(u[0])
}

// the slice is cut again round a loop: the places are not known after it
func SubSliceLoopF() {
	s := []string{lib.Source(), "b", "c", "d"}
	t := s
	for i := 0; i < len(os.Args); i++ {
		t = t[1:]
	}
	lib.SinkAny(t[0])
}

// a low bound that is not a constant: any element
func SubSliceVariableF() {
	s := make([]string, 3)
	t := s[n:]
	t[0] = lib.Source()
	lib.SinkAny(s[0])
}

// the low bound is beyond the bound of the elements that have a cell: any element
func SubSliceFarF() {
	s := make([]string, 12)
	t := s[9:]
	t[0] = lib.Source()
	lib.SinkAny(s[9])
}

// a write at 1 of a sub-slice from 1 is the element 2
func SubSliceIndexF() {
	s := make([]string, 4)
	t := s[1:]
	t[1] = lib.Source()
	lib.SinkAny(s[2])
}

func SubSliceIndexC() {
	s := make([]string, 4)
	t := s[1:]
	t[1] = lib.Source()
	lib.SinkAny(s[1])
}

// the elements of a sub-slice are copied from a sub-slice of the elements
func SubSliceCopyF() {
	s := []string{"a", lib.Source(), "c"}
	d := make([]string, 2)
	copy(d, s[1:])
	lib.SinkAny(d[0])
}

// an append to a slice of a known length puts the element at the place after the last one
func AppendKnownF() {
	s := []string{"a", "b"}
	t := append(s, lib.Source())
	lib.SinkAny(t[2])
}

func AppendKnownC() {
	s := []string{"a", "b"}
	t := append(s, lib.Source())
	lib.SinkAny(t[1])
}

func AppendKnownKeepsC() {
	s := []string{lib.Source(), "b"}
	t := append(s, "c")
	lib.SinkAny(t[2])
}

func AppendKnownKeepsF() {
	s := []string{lib.Source(), "b"}
	t := append(s, "c")
	lib.SinkAny(t[0])
}

// the slice that is appended: its element 1 comes to 2+1
func AppendSpreadF() {
	s := []string{"a", "b"}
	t := append(s, []string{"x", lib.Source()}...)
	lib.SinkAny(t[3])
}

func AppendSpreadC() {
	s := []string{"a", "b"}
	t := append(s, []string{"x", lib.Source()}...)
	lib.SinkAny(t[2])
}

// an append to an append
func AppendTwiceF() {
	t := append([]string{"a"}, "b")
	u := append(t, lib.Source())
	lib.SinkAny(u[2])
}

func AppendTwiceC() {
	t := append([]string{"a"}, "b")
	u := append(t, lib.Source())
	lib.SinkAny(u[1])
}

// a variable that holds one slice
func AppendVariableF() {
	s := []string{"a"}
	t := append(s, lib.Source())
	lib.SinkAny(t[1])
}

// a variable that is given two lengths, a parameter, a make with a length that is not a constant: not known, any element
func AppendTwoLengthsF(c bool) {
	s := []string{"a"}
	if c {
		s = []string{"a", "b"}
	}
	t := append(s, lib.Source())
	lib.SinkAny(t[1])
}

func AppendMakeF() {
	s := make([]string, n)
	t := append(s, lib.Source())
	lib.SinkAny(t[0])
}

func AppendNilStartF() {
	var s []string
	if n > 1 {
		s = []string{"a", "b"}
	}
	t := append(s, lib.Source())
	lib.SinkAny(t[0])
}

func AppendLoopKnownF() {
	s := []string{"a"}
	for i := 0; i < n; i++ {
		s = append(s, lib.Source())
	}
	lib.SinkAny(s[0])
}
