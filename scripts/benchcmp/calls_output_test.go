package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestSortCallRowsAndCounts(t *testing.T) {
	rows := []CallRow{
		{Lang: "go", Fixture: "b", Site: p("fixture.go", 2, 1), Callee: "x", Class: CallExtra},
		{Lang: "go", Fixture: "a", Site: p("fixture.go", 10, 1), Callee: "x", Class: CallEdgeFound},
		{Lang: "dart", Fixture: "z", Site: p("fixture.dart", 1, 1), Callee: "x", Class: CallImplicitNoEdge, Implicit: true},
		{Lang: "go", Fixture: "a", Site: p("fixture.go", 9, 5), Callee: "x", Class: CallSilentMiss},
	}
	SortCallRows(rows)
	var order []string
	for _, r := range rows {
		order = append(order, r.Lang+r.Fixture+r.Site.String())
	}
	if want := []string{"dartzfixture.dart:1:1", "goafixture.go:9:5", "goafixture.go:10:1", "gobfixture.go:2:1"}; !reflect.DeepEqual(order, want) {
		t.Errorf("order = %v", order)
	}
	c := CountCalls(rows)
	if *c["go"] != (CallCounts{Lines: 2, Edge: 1, SilentMiss: 1, Extra: 1}) || *c["dart"] != (CallCounts{Lines: 1, ImplicitNoEdge: 1}) {
		t.Errorf("counts = %+v %+v", c["go"], c["dart"])
	}
}

func TestWriteCalls(t *testing.T) {
	rows := []CallRow{
		{Lang: "go", Fixture: "a", Site: p("fixture.go", 9, 5), Callee: "fixture.go:5:6 first", Class: CallEdgeFound, Detail: []string{"static", "value"}},
		{Lang: "go", Fixture: "a", Site: p("fixture.go", 10, 1), Callee: "fixture.go:9:6 x\ty", Implicit: true, Class: CallImplicitNoEdge, Detail: []string{"dynamic_dispatch"}},
		{Lang: "go", Fixture: "a", Site: p("fixture.go", 11, 1), Callee: "fixture.go:9:6 z", Class: CallExtra, Detail: []string{"value"}},
		{Lang: "go", Fixture: "a", Site: p("fixture.go", 12, 1), Callee: "fixture.go:1:1 T", Class: CallExtraUnprobed, Detail: []string{"static"}},
	}
	var b strings.Builder
	if err := WriteCallsTSV(&b, rows); err != nil {
		t.Fatal(err)
	}
	want := "lang\tfixture\tsite\tcallee\timplicit\tclass\tdetail\n" +
		"go\ta\tfixture.go:9:5\tfixture.go:5:6 first\tfalse\tedge\tstatic,value\n" +
		"go\ta\tfixture.go:10:1\tfixture.go:9:6 x y\ttrue\timplicit_no_edge\tdynamic_dispatch\n" +
		"go\ta\tfixture.go:11:1\tfixture.go:9:6 z\tfalse\textra\tvalue\n" +
		"go\ta\tfixture.go:12:1\tfixture.go:1:1 T\tfalse\textra_unprobed\tstatic\n"
	if b.String() != want {
		t.Errorf("tsv:\n%q\nwant\n%q", b.String(), want)
	}
	b.Reset()
	if err := WriteCallsJSON(&b, CountCalls(rows)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `"extra": 1`) || !strings.Contains(b.String(), `"extra_unprobed": 1`) || !strings.Contains(b.String(), `"lines": 2`) || !strings.Contains(b.String(), `"implicit_no_edge": 1`) {
		t.Errorf("json: %s", b.String())
	}
	b.Reset()
	if err := WriteCallsSummary(&b, CountCalls(rows)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "| go | 2 | 1 | 0 | 0 | 1 | 0 | 1 | 0 | 0 | 1 |") {
		t.Errorf("summary: %s", b.String())
	}
}
