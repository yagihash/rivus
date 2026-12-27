// Package callbackelem gives the functions of slices that call a function with the elements of a slice: what a field
// of an element holds arrives in that field of the parameter, and in no other.
package callbackelem

import (
	"slices"
	"strings"

	"example.com/cases/lib"
)

type T struct{ F, G string }

func ContainsFuncField() {
	s := []T{{F: lib.Source()}} // @source(ContainsFunc_field)
	slices.ContainsFunc(s, func(v T) bool {
		lib.Sink(v.F) // @sink(ContainsFunc_field)
		return false
	})
}

func DeleteFuncField() {
	s := []T{{F: lib.Source()}} // @source(DeleteFunc_field)
	slices.DeleteFunc(s, func(v T) bool {
		lib.Sink(v.F) // @sink(DeleteFunc_field)
		return false
	})
}

func IndexFuncField() {
	s := []T{{F: lib.Source()}} // @source(IndexFunc_field)
	slices.IndexFunc(s, func(v T) bool {
		lib.Sink(v.F) // @sink(IndexFunc_field)
		return false
	})
}

func CompactFuncField() {
	s := []T{{F: lib.Source()}} // @source(CompactFunc_field)
	slices.CompactFunc(s, func(a, b T) bool {
		lib.Sink(a.F) // @sink(CompactFunc_field)
		lib.Sink(b.F) // @sink(CompactFunc_field)
		return false
	})
}

func IsSortedFuncField() {
	s := []T{{F: lib.Source()}} // @source(IsSortedFunc_field)
	slices.IsSortedFunc(s, func(a, b T) int {
		lib.Sink(a.F) // @sink(IsSortedFunc_field)
		lib.Sink(b.F) // @sink(IsSortedFunc_field)
		return 0
	})
}

func MaxFuncField() {
	s := []T{{F: lib.Source()}} // @source(MaxFunc_field)
	slices.MaxFunc(s, func(a, b T) int {
		lib.Sink(a.F) // @sink(MaxFunc_field)
		lib.Sink(b.F) // @sink(MaxFunc_field)
		return 0
	})
}

func MinFuncField() {
	s := []T{{F: lib.Source()}} // @source(MinFunc_field)
	slices.MinFunc(s, func(a, b T) int {
		lib.Sink(a.F) // @sink(MinFunc_field)
		lib.Sink(b.F) // @sink(MinFunc_field)
		return 0
	})
}

func SortFuncField() {
	s := []T{{F: lib.Source()}} // @source(SortFunc_field)
	slices.SortFunc(s, func(a, b T) int {
		lib.Sink(a.F) // @sink(SortFunc_field)
		lib.Sink(b.F) // @sink(SortFunc_field)
		return 0
	})
}

func SortStableFuncField() {
	s := []T{{F: lib.Source()}} // @source(SortStableFunc_field)
	slices.SortStableFunc(s, func(a, b T) int {
		lib.Sink(a.F) // @sink(SortStableFunc_field)
		lib.Sink(b.F) // @sink(SortStableFunc_field)
		return 0
	})
}

func EqualFuncField() {
	x := []T{{F: lib.Source()}} // @source(EqualFunc1_field)
	y := []T{{F: lib.Source()}} // @source(EqualFunc2_field)
	slices.EqualFunc(x, y, func(a, b T) bool {
		lib.Sink(a.F) // @sink(EqualFunc1_field)
		lib.Sink(b.F) // @sink(EqualFunc2_field)
		return false
	})
}

func CompareFuncField() {
	x := []T{{F: lib.Source()}} // @source(CompareFunc1_field)
	y := []T{{F: lib.Source()}} // @source(CompareFunc2_field)
	slices.CompareFunc(x, y, func(a, b T) int {
		lib.Sink(a.F) // @sink(CompareFunc1_field)
		lib.Sink(b.F) // @sink(CompareFunc2_field)
		return 0
	})
}

func BinarySearchFuncField() {
	s := []T{{F: lib.Source()}} // @source(BinarySearchFunc_field)
	want := T{F: lib.Source()}  // @source(BinarySearchFuncTarget_field)
	slices.BinarySearchFunc(s, want, func(v, t T) int {
		lib.Sink(v.F) // @sink(BinarySearchFunc_field)
		lib.Sink(t.F) // @sink(BinarySearchFuncTarget_field)
		return 0
	})
}

func ContainsFuncOther() {
	s := []T{{G: lib.Source()}} // @source(ContainsFunc_other)
	slices.ContainsFunc(s, func(v T) bool {
		lib.Sink(v.F) // @sink(none)
		return false
	})
}

func DeleteFuncOther() {
	s := []T{{G: lib.Source()}} // @source(DeleteFunc_other)
	slices.DeleteFunc(s, func(v T) bool {
		lib.Sink(v.F) // @sink(none)
		return false
	})
}

func IndexFuncOther() {
	s := []T{{G: lib.Source()}} // @source(IndexFunc_other)
	slices.IndexFunc(s, func(v T) bool {
		lib.Sink(v.F) // @sink(none)
		return false
	})
}

func CompactFuncOther() {
	s := []T{{G: lib.Source()}} // @source(CompactFunc_other)
	slices.CompactFunc(s, func(a, b T) bool {
		lib.Sink(a.F) // @sink(none)
		lib.Sink(b.F) // @sink(none)
		return false
	})
}

func IsSortedFuncOther() {
	s := []T{{G: lib.Source()}} // @source(IsSortedFunc_other)
	slices.IsSortedFunc(s, func(a, b T) int {
		lib.Sink(a.F) // @sink(none)
		lib.Sink(b.F) // @sink(none)
		return 0
	})
}

func MaxFuncOther() {
	s := []T{{G: lib.Source()}} // @source(MaxFunc_other)
	slices.MaxFunc(s, func(a, b T) int {
		lib.Sink(a.F) // @sink(none)
		lib.Sink(b.F) // @sink(none)
		return 0
	})
}

func MinFuncOther() {
	s := []T{{G: lib.Source()}} // @source(MinFunc_other)
	slices.MinFunc(s, func(a, b T) int {
		lib.Sink(a.F) // @sink(none)
		lib.Sink(b.F) // @sink(none)
		return 0
	})
}

func SortFuncOther() {
	s := []T{{G: lib.Source()}} // @source(SortFunc_other)
	slices.SortFunc(s, func(a, b T) int {
		lib.Sink(a.F) // @sink(none)
		lib.Sink(b.F) // @sink(none)
		return 0
	})
}

func SortStableFuncOther() {
	s := []T{{G: lib.Source()}} // @source(SortStableFunc_other)
	slices.SortStableFunc(s, func(a, b T) int {
		lib.Sink(a.F) // @sink(none)
		lib.Sink(b.F) // @sink(none)
		return 0
	})
}

func EqualFuncOther() {
	x := []T{{G: lib.Source()}} // @source(EqualFunc1_other)
	y := []T{{G: lib.Source()}} // @source(EqualFunc2_other)
	slices.EqualFunc(x, y, func(a, b T) bool {
		lib.Sink(a.F) // @sink(none)
		lib.Sink(b.F) // @sink(none)
		return false
	})
}

func CompareFuncOther() {
	x := []T{{G: lib.Source()}} // @source(CompareFunc1_other)
	y := []T{{G: lib.Source()}} // @source(CompareFunc2_other)
	slices.CompareFunc(x, y, func(a, b T) int {
		lib.Sink(a.F) // @sink(none)
		lib.Sink(b.F) // @sink(none)
		return 0
	})
}

func BinarySearchFuncOther() {
	s := []T{{G: lib.Source()}} // @source(BinarySearchFunc_other)
	want := T{G: lib.Source()}  // @source(BinarySearchFuncTarget_other)
	slices.BinarySearchFunc(s, want, func(v, t T) int {
		lib.Sink(v.F) // @sink(none)
		lib.Sink(t.F) // @sink(none)
		return 0
	})
}

func ContainsFuncSplit() {
	s := strings.Split(lib.Source(), ",") // @source(ContainsFunc_split)
	slices.ContainsFunc(s, func(v string) bool {
		lib.Sink(v) // @sink(ContainsFunc_split)
		return false
	})
}

func DeleteFuncSplit() {
	s := strings.Split(lib.Source(), ",") // @source(DeleteFunc_split)
	slices.DeleteFunc(s, func(v string) bool {
		lib.Sink(v) // @sink(DeleteFunc_split)
		return false
	})
}

func IndexFuncSplit() {
	s := strings.Split(lib.Source(), ",") // @source(IndexFunc_split)
	slices.IndexFunc(s, func(v string) bool {
		lib.Sink(v) // @sink(IndexFunc_split)
		return false
	})
}

func SortFuncSplit() {
	s := strings.Split(lib.Source(), ",") // @source(SortFunc_split)
	slices.SortFunc(s, func(a, b string) int {
		lib.Sink(a) // @sink(SortFunc_split)
		lib.Sink(b) // @sink(SortFunc_split)
		return 0
	})
}

// An element that is a slice holds its values where it points to.

func ContainsFuncNested() {
	s := [][]string{{lib.Source()}} // @source(ContainsFunc_nested)
	slices.ContainsFunc(s, func(v []string) bool {
		lib.Sink(v[0]) // @sink(ContainsFunc_nested)
		return false
	})
}

func DeleteFuncNested() {
	s := [][]string{{lib.Source()}} // @source(DeleteFunc_nested)
	slices.DeleteFunc(s, func(v []string) bool {
		lib.Sink(v[0]) // @sink(DeleteFunc_nested)
		return false
	})
}

func IndexFuncNested() {
	s := [][]string{{lib.Source()}} // @source(IndexFunc_nested)
	slices.IndexFunc(s, func(v []string) bool {
		lib.Sink(v[0]) // @sink(IndexFunc_nested)
		return false
	})
}

func CompactFuncNested() {
	s := [][]string{{lib.Source()}} // @source(CompactFunc_nested)
	slices.CompactFunc(s, func(a, b []string) bool {
		lib.Sink(a[0]) // @sink(CompactFunc_nested)
		lib.Sink(b[0]) // @sink(CompactFunc_nested)
		return false
	})
}

func IsSortedFuncNested() {
	s := [][]string{{lib.Source()}} // @source(IsSortedFunc_nested)
	slices.IsSortedFunc(s, func(a, b []string) int {
		lib.Sink(a[0]) // @sink(IsSortedFunc_nested)
		lib.Sink(b[0]) // @sink(IsSortedFunc_nested)
		return 0
	})
}

func MaxFuncNested() {
	s := [][]string{{lib.Source()}} // @source(MaxFunc_nested)
	slices.MaxFunc(s, func(a, b []string) int {
		lib.Sink(a[0]) // @sink(MaxFunc_nested)
		lib.Sink(b[0]) // @sink(MaxFunc_nested)
		return 0
	})
}

func MinFuncNested() {
	s := [][]string{{lib.Source()}} // @source(MinFunc_nested)
	slices.MinFunc(s, func(a, b []string) int {
		lib.Sink(a[0]) // @sink(MinFunc_nested)
		lib.Sink(b[0]) // @sink(MinFunc_nested)
		return 0
	})
}

func SortFuncNested() {
	s := [][]string{{lib.Source()}} // @source(SortFunc_nested)
	slices.SortFunc(s, func(a, b []string) int {
		lib.Sink(a[0]) // @sink(SortFunc_nested)
		lib.Sink(b[0]) // @sink(SortFunc_nested)
		return 0
	})
}

func SortStableFuncNested() {
	s := [][]string{{lib.Source()}} // @source(SortStableFunc_nested)
	slices.SortStableFunc(s, func(a, b []string) int {
		lib.Sink(a[0]) // @sink(SortStableFunc_nested)
		lib.Sink(b[0]) // @sink(SortStableFunc_nested)
		return 0
	})
}

func EqualFuncNested() {
	x := [][]string{{lib.Source()}} // @source(EqualFunc1_nested)
	y := [][]string{{lib.Source()}} // @source(EqualFunc2_nested)
	slices.EqualFunc(x, y, func(a, b []string) bool {
		lib.Sink(a[0]) // @sink(EqualFunc1_nested)
		lib.Sink(b[0]) // @sink(EqualFunc2_nested)
		return false
	})
}

func CompareFuncNested() {
	x := [][]string{{lib.Source()}} // @source(CompareFunc1_nested)
	y := [][]string{{lib.Source()}} // @source(CompareFunc2_nested)
	slices.CompareFunc(x, y, func(a, b []string) int {
		lib.Sink(a[0]) // @sink(CompareFunc1_nested)
		lib.Sink(b[0]) // @sink(CompareFunc2_nested)
		return 0
	})
}

func BinarySearchFuncNested() {
	s := [][]string{{lib.Source()}} // @source(BinarySearchFunc_nested)
	slices.BinarySearchFunc(s, "x", func(v []string, t string) int {
		lib.Sink(v[0]) // @sink(BinarySearchFunc_nested)
		return 0
	})
}
