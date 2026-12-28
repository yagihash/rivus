package taint

import (
	"reflect"
	"slices"
)

// UnstableSummaries are the functions that have a kept summary, their own or one of an analysis with given arguments
// (funcspec.go), that joining it with itself would change. There is none when a summary has one form however many times
// its function was analysed. A check for the tests, called after Run.
func (e *Engine) UnstableSummaries() []string {
	var out []string
	check := func(sum *Summary) {
		if diff := joinChanges(sum); len(diff) > 0 {
			out = append(out, sum.Func+": "+diff[0])
		}
	}
	for _, sum := range e.summaries {
		check(sum)
	}
	for _, ent := range e.specs {
		check(ent.sum)
	}
	slices.Sort(out)
	return out
}

// joinChanges are the exported fields of sum that a join with itself changes. Coarse is not the join's to carry.
func joinChanges(sum *Summary) []string {
	a, b := reflect.ValueOf(sum).Elem(), reflect.ValueOf(joinSummaries(sum, sum)).Elem()
	var out []string
	for i := range a.NumField() {
		f := a.Type().Field(i)
		if !f.IsExported() || f.Name == "Coarse" {
			continue
		}
		if !reflect.DeepEqual(a.Field(i).Interface(), b.Field(i).Interface()) {
			out = append(out, f.Name)
		}
	}
	return out
}
