package modelfile

import (
	"reflect"
	"slices"
)

// What scripts/modelconv asks of this package while it writes model files from rule files, so that what a model file
// can say is decided here only.

// CurrentName is the name that the analysis has for a label.
func CurrentName(role Role, label string) (string, bool) { return currentName(role, label) }

// LabelsCalled are the bundled labels of the role that the analysis calls name, so that a check on the values that
// the analysis calls so names every one of them (CheckUse.OnlyOnValuesFrom), and a check that adds it is named.
func LabelsCalled(role Role, name string) []string {
	var out []string
	for label, current := range currentNames[role] {
		if current == name {
			out = append(out, label)
		}
	}
	slices.Sort(out)
	return out
}

// CheckCovers says how far a check at `at` reaches a flow that writes to `to`: the whole of what it writes, a part of
// it, or nothing. Both are positions as a file writes them.
func CheckCovers(at, to string) (whole, part bool) {
	a, aok := splitPosition(at)
	b, bok := splitPosition(to)
	if !aok || !bok {
		return false, false
	}
	return covers(a, b)
}

// NumericMoveKeys are the keys that an item of numeric_moves has.
func NumericMoveKeys() []string {
	var out []string
	for f := range reflect.TypeFor[NumericFlow]().Fields() {
		out = append(out, keyName(f.Name))
	}
	return out
}

// CanCheckAt says whether adds_check can be at the position: a move may write where a check cannot be.
func CanCheckAt(s string) bool {
	_, code, _ := parsePosition(s, slotCheckAt)
	return code == ""
}
