package main

import (
	"reflect"
	"strings"
	"testing"
)

// `derived` of a line is read ("static", "site", or none); another value is an error. A "site" line is one that a run saw: it is not a static line.
func TestParseCallTruthDerived(t *testing.T) {
	in := `{"callee":"fixture.dart:3:7 Box","derived":"static","fixture":"x","implicit":false,"site":"fixture.dart:16:13"}
{"callee":"fixture.dart:5:3 f","fixture":"x","implicit":false,"site":"fixture.dart:17:3"}
{"callee":"fixture.dart:9:1 func-lit","derived":"site","fixture":"x","implicit":true,"kind":"std-callback","site":"fixture.dart:18:3"}
`
	got, err := ParseCallTruth(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Derived != "static" || got[1].Derived != "" {
		t.Errorf("derived = %q, %q", got[0].Derived, got[1].Derived)
	}
	if got[2].Derived != "site" || got[2].Derived == derivedStatic {
		t.Errorf("a derived: site line = %q", got[2].Derived)
	}
	if _, err := ParseCallTruth(strings.NewReader(`{"callee":"a.dart:3:7 Box","derived":"guess","fixture":"x","site":"a.dart:1:1"}`)); err == nil {
		t.Error("no error for an unknown derived")
	}
}

func staticTruth(site, callee Pos, name string, implicit bool, kind string) CallTruth {
	return CallTruth{Fixture: "fx", Site: site, Callee: callee, Name: name, Implicit: implicit, Kind: kind, Derived: derivedStatic}
}

// A line that was read from the source is counted apart (static_*), whether or not rivus has its edge, and is not one of the lines that ran.
func TestClassifyCallsStatic(t *testing.T) {
	res := &CallResult{
		Edges: []CallEdge{
			{Site: p("fixture.dart", 10, 9), Callee: p("fixture.dart", 4, 3), Caller: "u#fixture", CalleeID: "u#Box.named", Symbol: "u#Box.named", Kind: "static"},
			// the default constructor has no place of its own: 1:1, the line puts it at the class
			{Site: p("fixture.dart", 11, 9), Callee: p("fixture.dart", 1, 1), Caller: "u#fixture", CalleeID: "u#K.new", Symbol: "u#K.new", Kind: "static"},
			// the implicit constructor of a class that extends one: its call is at 1:1 as well
			{Site: p("fixture.dart", 1, 1), Callee: p("fixture.dart", 1, 1), Caller: "u#Sub.new", CalleeID: "u#Box.new", Symbol: "u#Box.new", Kind: "static"},
			// another constructor at 1:1: not the one of the line (and the caller of a static edge did not run, so this edge is not extra either)
			{Site: p("fixture.dart", 12, 9), Callee: p("fixture.dart", 1, 1), Caller: "u#fixture", CalleeID: "u#Other.new", Symbol: "u#Other.new", Kind: "static"},
		},
		Uncertainties: []SiteUncertainty{{At: p("fixture.dart", 13, 9), Kind: "analysis:unmodeled_library_call"}},
	}
	rows := ClassifyCalls("dart", "fx", []CallTruth{
		staticTruth(p("fixture.dart", 10, 9), p("fixture.dart", 4, 3), "Box.named", false, ""),
		staticTruth(p("fixture.dart", 11, 9), p("fixture.dart", 3, 7), "K", false, ""),
		staticTruth(p("fixture.dart", 20, 7), p("fixture.dart", 3, 7), "Box", true, "super-ctor"),
		staticTruth(p("fixture.dart", 12, 9), p("fixture.dart", 6, 7), "T", false, ""),
		staticTruth(p("fixture.dart", 13, 9), p("fixture.dart", 6, 7), "T", false, ""),
		truth(p("fixture.dart", 30, 3), p("fixture.dart", 4, 3), "m", false),
	}, res)
	want := []string{"static_edge", "static_edge", "static_edge", "static_silent_miss", "static_uncertain", "silent_miss"}
	if got := classes(rows); !reflect.DeepEqual(got, want) {
		t.Fatalf("classes = %v, want %v", got, want)
	}
	c := CountCalls(rows)["dart"]
	if *c != (CallCounts{Lines: 1, SilentMiss: 1, StaticEdge: 3, StaticUncertain: 1, StaticSilentMiss: 1}) {
		t.Errorf("counts = %+v", c)
	}
}

// Without `derived`, the same line is one that ran: a callee at 1:1 is not taken for the constructor of the line.
func TestClassifyCallsNotStatic(t *testing.T) {
	res := &CallResult{Edges: []CallEdge{{Site: p("fixture.dart", 11, 9), Callee: p("fixture.dart", 1, 1), Caller: "u#fixture", CalleeID: "u#K.new", Symbol: "u#K.new", Kind: "static"}}}
	rows := ClassifyCalls("dart", "fx", []CallTruth{truth(p("fixture.dart", 11, 9), p("fixture.dart", 3, 7), "K", false)}, res)
	if got := classes(rows); !reflect.DeepEqual(got, []string{"silent_miss"}) {
		t.Errorf("classes = %v", got)
	}
}
