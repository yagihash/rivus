package taint

import "testing"

// Each row of FuncSizes holds its own function's work and summary: the rows add up to the stats, and a function with more
// ways through it has more elements than one with none.
func TestFuncSizesPerFunction(t *testing.T) {
	rules := emptyRules()
	l := loadModule(t, "package zz\n\nfunc join(a, b, c string) string { return a + b + c }\n\nfunc none() {}\n")
	e := l.engine(l.sites(rules), rules, DefaultOptions())
	st := e.Run().Stats

	rows := map[string]FuncSize{}
	var adds int64
	elems := 0
	for i, r := range e.FuncSizes() {
		if _, twice := rows[r.Func]; twice {
			t.Errorf("%s is in two rows", r.Func)
		}
		if i == 0 && r.Adds == 0 {
			t.Errorf("the first row has no work: %+v", r)
		}
		rows[r.Func] = r
		adds, elems = adds+r.Adds, elems+r.SummaryElems
	}
	join, none := rows["zz.join"], rows["zz.none"]
	if join.SummaryElems < 3 || join.Adds <= none.Adds || none.SummaryElems != 0 {
		t.Errorf("join %+v, none %+v", join, none)
	}
	if adds != st.AddsTotal || elems != st.SummaryElems {
		t.Errorf("the rows add up to %d adds and %d elements, stats has %d and %d", adds, elems, st.AddsTotal, st.SummaryElems)
	}
}
