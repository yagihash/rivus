package main

import (
	"fmt"
	"testing"
)

// The boundaries of Classify: what counts as an uncertainty of a row, for a flow and for a control, with and without the source of the fixture
// (Dart). The class of each case is written in a table; a failing case is named.
func TestClassifyBoundaries(t *testing.T) {
	src := writeFixture(t)
	flowRow := row("flow_call", true, false, 14, 7, 16, 2)
	ctrlRow := row("flow_call", false, false, 14, 7, 16, 2)
	hit := finding(14, 13, 16, 6)
	hitU := findingU(14, 13, 16, 6, "container_element_imprecision")  // a finding with an uncertainty of its own
	whole := `{"func":"","position":{"file":"","line":0,"column":0}}` // an uncertainty of the whole run: no function, no place
	abs := unc("x.helper", src.dir+"/fixture.go")
	for _, tc := range []struct {
		name string
		src  *Source
		row  Truth
		find []string
		uncs []string
		want Class
	}{
		// uncertainty that is not counted
		{"flow: whole-run uncertainty is not counted (miss)", src, flowRow, nil, []string{whole}, SilentMiss},
		{"flow: whole-run uncertainty is not counted (found)", src, flowRow, []string{hit}, []string{whole}, Match},
		{"flow: no place is not counted even in a called function", src, flowRow, nil, []string{unc("x.helper", "")}, SilentMiss},
		{"flow: outside the fixture, called function name", src, flowRow, nil, []string{unc("x.helper", "../../harness/rt/rt.go")}, SilentMiss},
		{"flow: outside the fixture, found", src, flowRow, []string{hit}, []string{unc("x.helper", "../../harness/rt/rt.go")}, Match},
		{"control: outside the fixture, not found", src, ctrlRow, nil, []string{unc("x.helper", "rt.go")}, ControlOK},
		{"control: outside the fixture, found", src, ctrlRow, []string{hit}, []string{unc("x.helper", "rt.go")}, FalsePositive},
		{"control: no place, found", src, ctrlRow, []string{hit}, []string{unc("x.helper", "")}, FalsePositive},
		{"control: whole-run uncertainty, found", src, ctrlRow, []string{hit}, []string{whole}, FalsePositive},
		{"flow: function that is not called", src, row("flow_plain", true, false, 7, 7, 8, 2), nil, []string{unc("x.flow_call", "fixture.go")}, SilentMiss},
		// uncertainty that is counted
		{"flow: in the function itself (miss)", src, flowRow, nil, []string{unc("x.flow_call", "fixture.go")}, UncertainMiss},
		{"flow: in the function itself (found): the uncertainty of the result is not counted", src, flowRow, []string{hit}, []string{unc("x.flow_call", "fixture.go")}, Match},
		{"flow: the uncertainty of the finding itself (found)", src, flowRow, []string{hitU}, nil, MatchCaveat},
		{"flow: the uncertainty of the finding itself, and none in the result", src, flowRow, []string{hitU}, []string{whole}, MatchCaveat},
		{"flow: in a closure of the function", src, flowRow, nil, []string{unc("x.flow_call.func1", "fixture.go")}, UncertainMiss},
		{"flow: in a callee (miss)", src, flowRow, nil, []string{unc("x.helper", "fixture.go")}, UncertainMiss},
		{"flow: in a callee (found): the uncertainty of the result is not counted", src, flowRow, []string{hit}, []string{unc("x.helper", "fixture.go")}, Match},
		{"flow: in a callee, absolute path of the fixture", src, flowRow, nil, []string{abs}, UncertainMiss},
		{"flow: in a callee next to a not counted one", src, flowRow, nil, []string{whole, unc("x.helper", "fixture.go")}, UncertainMiss},
		{"control: in a callee, not found", src, ctrlRow, nil, []string{unc("x.helper", "fixture.go")}, ControlOK},
		{"control: in a callee, found: the uncertainty of the result is not counted", src, ctrlRow, []string{hit}, []string{unc("x.helper", "fixture.go")}, FalsePositive},
		{"control: the uncertainty of the finding itself", src, ctrlRow, []string{hitU}, nil, UncertainFalsePositive},
		// without the source (Dart): the function alone; any file with a name counts; lines only
		{"no source: in the function (miss)", nil, flowRow, nil, []string{unc("x.flow_call", "any.dart")}, UncertainMiss},
		{"no source: in the function (found): the uncertainty of the result is not counted", nil, flowRow, []string{hit}, []string{unc("x.flow_call", "any.dart")}, Match},
		{"no source: the uncertainty of the finding itself", nil, flowRow, []string{hitU}, nil, MatchCaveat},
		{"no source: no place is not counted", nil, flowRow, nil, []string{unc("x.flow_call", "")}, SilentMiss},
		{"no source: other function is not counted", nil, flowRow, nil, []string{unc("x.helper", "any.dart")}, SilentMiss},
		{"no source: control found with an uncertainty of its finding", nil, ctrlRow, []string{hitU}, nil, UncertainFalsePositive},
		{"no source: control not found", nil, ctrlRow, nil, nil, ControlOK},
	} {
		res := result(t, tc.src, tc.find, tc.uncs)
		if got := Classify(tc.row, res); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}

// LineOnly: a row that is not reported at its columns but is on its lines. Only a row that is counted as a miss or a control that is not
// reported is marked; a row that is reported at its columns, or a reported control, is not.
func TestLineOnlyMarks(t *testing.T) {
	src := writeFixture(t)
	other := finding(14, 99, 16, 6) // same lines, another column of the source
	hit := finding(14, 13, 16, 6)
	hitU := findingU(14, 13, 16, 6, "k")
	elsewhere := finding(3, 1, 4, 1) // other lines
	flowRow := row("flow_call", true, false, 14, 7, 16, 2)
	ctrlRow := row("flow_call", false, false, 14, 7, 16, 2)
	helperUnc := []string{unc("x.helper", "fixture.go")}
	for _, tc := range []struct {
		name     string
		row      Truth
		find     []string
		uncs     []string
		want     Class
		lineOnly bool
	}{
		{"silent miss on its lines", flowRow, []string{other}, nil, SilentMiss, true},
		{"uncertain miss on its lines", flowRow, []string{other}, helperUnc, UncertainMiss, true},
		{"control ok on its lines", ctrlRow, []string{other}, nil, ControlOK, true},
		{"control ok on its lines, with an uncertainty", ctrlRow, []string{other}, helperUnc, ControlOK, true},
		{"silent miss, finding on other lines", flowRow, []string{elsewhere}, nil, SilentMiss, false},
		{"silent miss, no finding", flowRow, nil, nil, SilentMiss, false},
		{"uncertain miss, no finding", flowRow, nil, helperUnc, UncertainMiss, false},
		{"control ok, no finding", ctrlRow, nil, nil, ControlOK, false},
		{"match is not marked", flowRow, []string{hit}, nil, Match, false},
		{"match with a caveat is not marked", flowRow, []string{hitU}, nil, MatchCaveat, false},
		{"false positive is not marked", ctrlRow, []string{hit}, nil, FalsePositive, false},
		{"uncertain false positive is not marked", ctrlRow, []string{hitU}, nil, UncertainFalsePositive, false},
		{"match is not marked even with another finding on its lines", flowRow, []string{hit, other}, nil, Match, false},
	} {
		rows := ClassifyAll("go", []Truth{tc.row}, result(t, src, tc.find, tc.uncs))
		if rows[0].Class != tc.want || rows[0].LineOnly != tc.lineOnly {
			t.Errorf("%s: class %s LineOnly %v, want %s %v", tc.name, rows[0].Class, rows[0].LineOnly, tc.want, tc.lineOnly)
		}
	}
	// without the source the columns are not compared: a finding on the lines is the row
	res := result(t, nil, []string{other}, nil)
	rows := ClassifyAll("dart", []Truth{flowRow}, res)
	if rows[0].Class != Match || rows[0].LineOnly {
		t.Errorf("no source: class %s LineOnly %v, want match false", rows[0].Class, rows[0].LineOnly)
	}
}

// An implicit flow (control dependence) has a class of its own: it is never counted as a silent miss, whatever the uncertainties. A control is never
// counted as implicit, even if its row says implicit.
func TestImplicitCounted(t *testing.T) {
	src := writeFixture(t)
	hit := finding(7, 13, 8, 6)
	helperUnc := []string{unc("x.flow_plain", "fixture.go")}
	for _, tc := range []struct {
		name string
		row  Truth
		find []string
		uncs []string
		want Class
	}{
		{"implicit flow, found", row("flow_plain", true, true, 7, 7, 8, 2), []string{hit}, nil, ImplicitReported},
		{"implicit flow, found with a caveat", row("flow_plain", true, true, 7, 7, 8, 2), []string{hit}, helperUnc, ImplicitReported},
		{"implicit flow, missed", row("flow_plain", true, true, 7, 7, 8, 2), nil, nil, ImplicitNotReported},
		{"implicit flow, missed with an uncertainty", row("flow_plain", true, true, 7, 7, 8, 2), nil, helperUnc, ImplicitNotReported},
		{"plain flow, missed", row("flow_plain", true, false, 7, 7, 8, 2), nil, nil, SilentMiss},
		{"control marked implicit, not reported", row("flow_plain", false, true, 7, 7, 8, 2), nil, nil, ControlOK},
		{"control marked implicit, reported", row("flow_plain", false, true, 7, 7, 8, 2), []string{hit}, nil, FalsePositive},
	} {
		rows := ClassifyAll("go", []Truth{tc.row}, result(t, src, tc.find, tc.uncs))
		if rows[0].Class != tc.want {
			t.Errorf("%s: class %s, want %s", tc.name, rows[0].Class, tc.want)
			continue
		}
		var c Counts
		c.add(rows[0])
		if c.Plain[SilentMiss] != map[bool]int{true: 1}[tc.want == SilentMiss] || c.Total() != 1 {
			t.Errorf("%s: silent_miss %d total %d", tc.name, c.Plain[SilentMiss], c.Total())
		}
	}
}

// An uncertainty of a call of the harness (rt) stands in the fixture but is not about the row: it is not counted. One of another callee in the
// fixture still is.
func TestHarnessUncertaintyNotCounted(t *testing.T) {
	src := writeFixture(t)
	hit := finding(7, 13, 8, 6)
	at := func(sym string) string {
		return fmt.Sprintf(`{"func":"x.flow_plain","symbol":%q,"position":{"file":"fixture.go","line":1,"column":1}}`, sym)
	}
	for _, tc := range []struct {
		name string
		find []string
		sym  string
		want Class
	}{
		{"dart rt call, found", []string{hit}, "package:rivus_bench_rt/rt.dart#t", Match},
		{"dart rt call, missed", nil, "package:rivus_bench_rt/rt.dart#d", SilentMiss},
		{"go rt call, found", []string{hit}, modulePath + "/harness/rt.P", Match},
		{"go rt call, missed", nil, modulePath + "/harness/rt.P", SilentMiss},
		{"other callee, found: the uncertainty of the result is not counted", []string{hit}, "package:other/o.dart#f", Match},
		{"other callee, missed", nil, "example.com/lib.F", UncertainMiss},
		{"no symbol, missed", nil, "", UncertainMiss},
	} {
		rows := ClassifyAll("go", []Truth{row("flow_plain", true, false, 7, 7, 8, 2)}, result(t, src, tc.find, []string{at(tc.sym)}))
		if rows[0].Class != tc.want {
			t.Errorf("%s: class %s, want %s", tc.name, rows[0].Class, tc.want)
		}
	}
}
