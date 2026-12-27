// Package callbackmaps gives maps.DeleteFunc and maps.EqualFunc, which call a function with the keys and the values
// of a map, or the values of two maps: what is given to one does not arrive in the other. Each shape stands beside
// the range loop that does the same, which has to give the same answer.
package callbackmaps

import (
	"maps"

	"example.com/cases/lib"
)

type T struct{ F, G string }

func DeleteFuncValueField() {
	m := map[string]T{"k": {F: lib.Source()}} // @source(DeleteFuncValueField)
	maps.DeleteFunc(m, func(_ string, v T) bool {
		lib.Sink(v.F) // @sink(DeleteFuncValueField)
		return false
	})
}

func RangeDeleteValueField() {
	m := map[string]T{"k": {F: lib.Source()}} // @source(RangeDeleteValueField)
	for _, v := range m {
		lib.Sink(v.F) // @sink(RangeDeleteValueField)
	}
}

func DeleteFuncOtherField() {
	m := map[string]T{"k": {G: lib.Source()}} // @source(DeleteFuncOtherField)
	maps.DeleteFunc(m, func(_ string, v T) bool {
		lib.Sink(v.F) // @sink(none)
		return false
	})
}

func RangeDeleteOtherField() {
	m := map[string]T{"k": {G: lib.Source()}} // @source(RangeDeleteOtherField)
	for _, v := range m {
		lib.Sink(v.F) // @sink(none)
	}
}

func DeleteFuncValueReadsKey() {
	m := map[string]string{"k": lib.Source()} // @source(DeleteFuncValueReadsKey)
	maps.DeleteFunc(m, func(k string, _ string) bool {
		lib.Sink(k) // @sink(none)
		return false
	})
}

func RangeDeleteValueReadsKey() {
	m := map[string]string{"k": lib.Source()} // @source(RangeDeleteValueReadsKey)
	for k := range m {
		lib.Sink(k) // @sink(none)
	}
}

func DeleteFuncKeyReadsValue() {
	m := map[string]string{lib.Source(): "v"} // @source(DeleteFuncKeyReadsValue)
	maps.DeleteFunc(m, func(_ string, v string) bool {
		lib.Sink(v) // @sink(none)
		return false
	})
}

func RangeDeleteKeyReadsValue() {
	m := map[string]string{lib.Source(): "v"} // @source(RangeDeleteKeyReadsValue)
	for _, v := range m {
		lib.Sink(v) // @sink(none)
	}
}

func DeleteFuncKeyReadsKey() {
	m := map[string]string{lib.Source(): "v"} // @source(DeleteFuncKeyReadsKey)
	maps.DeleteFunc(m, func(k string, _ string) bool {
		lib.Sink(k) // @sink(DeleteFuncKeyReadsKey)
		return false
	})
}

func RangeDeleteKeyReadsKey() {
	m := map[string]string{lib.Source(): "v"} // @source(RangeDeleteKeyReadsKey)
	for k := range m {
		lib.Sink(k) // @sink(RangeDeleteKeyReadsKey)
	}
}

func DeleteFuncStringValue() {
	m := map[string]string{"k": lib.Source()} // @source(DeleteFuncStringValue)
	maps.DeleteFunc(m, func(_ string, v string) bool {
		lib.Sink(v) // @sink(DeleteFuncStringValue)
		return false
	})
}

func RangeDeleteStringValue() {
	m := map[string]string{"k": lib.Source()} // @source(RangeDeleteStringValue)
	for _, v := range m {
		lib.Sink(v) // @sink(RangeDeleteStringValue)
	}
}

func DeleteFuncSliceValue() {
	m := map[string][]string{"k": {lib.Source()}} // @source(DeleteFuncSliceValue)
	maps.DeleteFunc(m, func(_ string, v []string) bool {
		lib.Sink(v[0]) // @sink(DeleteFuncSliceValue)
		return false
	})
}

func RangeDeleteSliceValue() {
	m := map[string][]string{"k": {lib.Source()}} // @source(RangeDeleteSliceValue)
	for _, v := range m {
		lib.Sink(v[0]) // @sink(RangeDeleteSliceValue)
	}
}

func DeleteFuncMapValue() {
	m := map[string]map[string]string{"k": {"j": lib.Source()}} // @source(DeleteFuncMapValue)
	maps.DeleteFunc(m, func(_ string, v map[string]string) bool {
		lib.Sink(v["j"]) // @sink(DeleteFuncMapValue)
		return false
	})
}

func RangeDeleteMapValue() {
	m := map[string]map[string]string{"k": {"j": lib.Source()}} // @source(RangeDeleteMapValue)
	for _, v := range m {
		lib.Sink(v["j"]) // @sink(RangeDeleteMapValue)
	}
}

func DeleteFuncPointerValue() {
	m := map[string]*T{"k": {F: lib.Source()}} // @source(DeleteFuncPointerValue)
	maps.DeleteFunc(m, func(_ string, v *T) bool {
		lib.Sink(v.F) // @sink(DeleteFuncPointerValue)
		return false
	})
}

func RangeDeletePointerValue() {
	m := map[string]*T{"k": {F: lib.Source()}} // @source(RangeDeletePointerValue)
	for _, v := range m {
		lib.Sink(v.F) // @sink(RangeDeletePointerValue)
	}
}

func DeleteFuncKeyField() {
	m := map[T]string{{F: lib.Source()}: "v"} // @source(DeleteFuncKeyField)
	maps.DeleteFunc(m, func(k T, _ string) bool {
		lib.Sink(k.F) // @sink(DeleteFuncKeyField)
		return false
	})
}

func RangeDeleteKeyField() {
	m := map[T]string{{F: lib.Source()}: "v"} // @source(RangeDeleteKeyField)
	for k := range m {
		lib.Sink(k.F) // @sink(RangeDeleteKeyField)
	}
}

// A key that is a struct is held as one value: what one of its fields holds is reported in another, as in the
// range loop. These two findings are false positives that the rows share with the loop.
func DeleteFuncKeyOtherField() {
	m := map[T]string{{G: lib.Source()}: "v"} // @source(DeleteFuncKeyOtherField)
	maps.DeleteFunc(m, func(k T, _ string) bool {
		lib.Sink(k.F) // @sink(DeleteFuncKeyOtherField)
		return false
	})
}

func RangeDeleteKeyOtherField() {
	m := map[T]string{{G: lib.Source()}: "v"} // @source(RangeDeleteKeyOtherField)
	for k := range m {
		lib.Sink(k.F) // @sink(RangeDeleteKeyOtherField)
	}
}

func EqualFuncValueField() {
	m := map[string]T{"k": {F: lib.Source()}} // @source(EqualFuncValueField1)
	n := map[string]T{"k": {F: lib.Source()}} // @source(EqualFuncValueField2)
	maps.EqualFunc(m, n, func(a, b T) bool {
		lib.Sink(a.F) // @sink(EqualFuncValueField1)
		lib.Sink(b.F) // @sink(EqualFuncValueField2)
		return false
	})
}

func RangeEqualValueField() {
	m := map[string]T{"k": {F: lib.Source()}} // @source(RangeEqualValueField1)
	n := map[string]T{"k": {F: lib.Source()}} // @source(RangeEqualValueField2)
	for k, a := range m {
		b := n[k]
		lib.Sink(a.F) // @sink(RangeEqualValueField1)
		lib.Sink(b.F) // @sink(RangeEqualValueField2)
	}
}

func EqualFuncOtherField() {
	m := map[string]T{"k": {G: lib.Source()}} // @source(EqualFuncOtherField1)
	n := map[string]T{"k": {G: lib.Source()}} // @source(EqualFuncOtherField2)
	maps.EqualFunc(m, n, func(a, b T) bool {
		lib.Sink(a.F) // @sink(none)
		lib.Sink(b.F) // @sink(none)
		return false
	})
}

func RangeEqualOtherField() {
	m := map[string]T{"k": {G: lib.Source()}} // @source(RangeEqualOtherField1)
	n := map[string]T{"k": {G: lib.Source()}} // @source(RangeEqualOtherField2)
	for k, a := range m {
		b := n[k]
		lib.Sink(a.F) // @sink(none)
		lib.Sink(b.F) // @sink(none)
	}
}

func EqualFuncKeyReadsValue() {
	m := map[string]string{lib.Source(): "v"} // @source(EqualFuncKeyReadsValue1)
	n := map[string]string{lib.Source(): "v"} // @source(EqualFuncKeyReadsValue2)
	maps.EqualFunc(m, n, func(a, b string) bool {
		lib.Sink(a) // @sink(none)
		lib.Sink(b) // @sink(none)
		return false
	})
}

func RangeEqualKeyReadsValue() {
	m := map[string]string{lib.Source(): "v"} // @source(RangeEqualKeyReadsValue1)
	n := map[string]string{lib.Source(): "v"} // @source(RangeEqualKeyReadsValue2)
	for k, a := range m {
		b := n[k]
		lib.Sink(a) // @sink(none)
		lib.Sink(b) // @sink(none)
	}
}

func EqualFuncStringValue() {
	m := map[string]string{"k": lib.Source()} // @source(EqualFuncStringValue1)
	n := map[string]string{"k": lib.Source()} // @source(EqualFuncStringValue2)
	maps.EqualFunc(m, n, func(a, b string) bool {
		lib.Sink(a) // @sink(EqualFuncStringValue1)
		lib.Sink(b) // @sink(EqualFuncStringValue2)
		return false
	})
}

func RangeEqualStringValue() {
	m := map[string]string{"k": lib.Source()} // @source(RangeEqualStringValue1)
	n := map[string]string{"k": lib.Source()} // @source(RangeEqualStringValue2)
	for k, a := range m {
		b := n[k]
		lib.Sink(a) // @sink(RangeEqualStringValue1)
		lib.Sink(b) // @sink(RangeEqualStringValue2)
	}
}

func EqualFuncSliceValue() {
	m := map[string][]string{"k": {lib.Source()}} // @source(EqualFuncSliceValue1)
	n := map[string][]string{"k": {lib.Source()}} // @source(EqualFuncSliceValue2)
	maps.EqualFunc(m, n, func(a, b []string) bool {
		lib.Sink(a[0]) // @sink(EqualFuncSliceValue1)
		lib.Sink(b[0]) // @sink(EqualFuncSliceValue2)
		return false
	})
}

func RangeEqualSliceValue() {
	m := map[string][]string{"k": {lib.Source()}} // @source(RangeEqualSliceValue1)
	n := map[string][]string{"k": {lib.Source()}} // @source(RangeEqualSliceValue2)
	for k, a := range m {
		b := n[k]
		lib.Sink(a[0]) // @sink(RangeEqualSliceValue1)
		lib.Sink(b[0]) // @sink(RangeEqualSliceValue2)
	}
}

func EqualFuncMapValue() {
	m := map[string]map[string]string{"k": {"j": lib.Source()}} // @source(EqualFuncMapValue1)
	n := map[string]map[string]string{"k": {"j": lib.Source()}} // @source(EqualFuncMapValue2)
	maps.EqualFunc(m, n, func(a, b map[string]string) bool {
		lib.Sink(a["j"]) // @sink(EqualFuncMapValue1)
		lib.Sink(b["j"]) // @sink(EqualFuncMapValue2)
		return false
	})
}

func RangeEqualMapValue() {
	m := map[string]map[string]string{"k": {"j": lib.Source()}} // @source(RangeEqualMapValue1)
	n := map[string]map[string]string{"k": {"j": lib.Source()}} // @source(RangeEqualMapValue2)
	for k, a := range m {
		b := n[k]
		lib.Sink(a["j"]) // @sink(RangeEqualMapValue1)
		lib.Sink(b["j"]) // @sink(RangeEqualMapValue2)
	}
}

func EqualFuncPointerValue() {
	m := map[string]*T{"k": {F: lib.Source()}} // @source(EqualFuncPointerValue1)
	n := map[string]*T{"k": {F: lib.Source()}} // @source(EqualFuncPointerValue2)
	maps.EqualFunc(m, n, func(a, b *T) bool {
		lib.Sink(a.F) // @sink(EqualFuncPointerValue1)
		lib.Sink(b.F) // @sink(EqualFuncPointerValue2)
		return false
	})
}

func RangeEqualPointerValue() {
	m := map[string]*T{"k": {F: lib.Source()}} // @source(RangeEqualPointerValue1)
	n := map[string]*T{"k": {F: lib.Source()}} // @source(RangeEqualPointerValue2)
	for k, a := range m {
		b := n[k]
		lib.Sink(a.F) // @sink(RangeEqualPointerValue1)
		lib.Sink(b.F) // @sink(RangeEqualPointerValue2)
	}
}

func EqualFuncKeyField() {
	m := map[T]string{{F: lib.Source()}: "v"} // @source(EqualFuncKeyField1)
	n := map[T]string{{F: lib.Source()}: "v"} // @source(EqualFuncKeyField2)
	maps.EqualFunc(m, n, func(a, b string) bool {
		lib.Sink(a) // @sink(none)
		lib.Sink(b) // @sink(none)
		return false
	})
}

func RangeEqualKeyField() {
	m := map[T]string{{F: lib.Source()}: "v"} // @source(RangeEqualKeyField1)
	n := map[T]string{{F: lib.Source()}: "v"} // @source(RangeEqualKeyField2)
	for k, a := range m {
		b := n[k]
		lib.Sink(a) // @sink(none)
		lib.Sink(b) // @sink(none)
	}
}

func EqualFuncKeyOtherField() {
	m := map[T]string{{G: lib.Source()}: "v"} // @source(EqualFuncKeyOtherField1)
	n := map[T]string{{G: lib.Source()}: "v"} // @source(EqualFuncKeyOtherField2)
	maps.EqualFunc(m, n, func(a, b string) bool {
		lib.Sink(a) // @sink(none)
		lib.Sink(b) // @sink(none)
		return false
	})
}

func RangeEqualKeyOtherField() {
	m := map[T]string{{G: lib.Source()}: "v"} // @source(RangeEqualKeyOtherField1)
	n := map[T]string{{G: lib.Source()}: "v"} // @source(RangeEqualKeyOtherField2)
	for k, a := range m {
		b := n[k]
		lib.Sink(a) // @sink(none)
		lib.Sink(b) // @sink(none)
	}
}
