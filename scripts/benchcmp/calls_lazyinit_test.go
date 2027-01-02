package main

import (
	"maps"
	"strings"
	"testing"
)

// TestClassifyCallsLateInitializer checks that the read of a `late` variable is counted the same whether the graph has what the initializer calls in
// the constructor or behind a call of a function that the extractor made for the initializer.
func TestClassifyCallsLateInitializer(t *testing.T) {
	p := func(line int) Pos { return Pos{File: "f.dart", Line: line, Col: 1} }
	call := func(site, decl int, caller, id, symbol string) CallEdge {
		return CallEdge{Site: p(site), Callee: p(decl), Caller: caller, CalleeID: id, Symbol: symbol, Kind: "static"}
	}
	user := func(site, decl int, caller, name string) CallEdge {
		return call(site, decl, caller, "p#"+name, "p#"+name)
	}
	made := func(site, decl int, caller, name string) CallEdge { return call(site, decl, caller, "p#"+name, "") }

	// line 1: describe, line 2: other, line 3: `late x = describe();`, line 10: main, line 20: the read in the function `read`
	lazy := CallTruth{Fixture: "fx", Site: p(20), Callee: p(1), Name: "describe", Implicit: true, Kind: "lazy-init", Stmt: p(3)}
	build := CallTruth{Fixture: "fx", Site: p(11), Callee: p(5), Name: "C.new"}
	read := CallTruth{Fixture: "fx", Site: p(12), Callee: p(19), Name: "read"}
	common := []CallEdge{user(11, 5, "p#main", "C.new"), user(12, 19, "p#main", "read")}

	inCtor := []CallEdge{user(3, 1, "p#C.new", "describe")}
	behind := []CallEdge{made(20, 3, "p#read", "C.x$init"), user(3, 1, "p#C.x$init", "describe")}

	for _, tc := range []struct {
		name  string
		truth []CallTruth
		edges []CallEdge
		want  map[CallClass]int
	}{
		{"in the constructor", []CallTruth{build, read, lazy}, inCtor, map[CallClass]int{CallEdgeFound: 2, CallImplicitEdge: 1}},
		{"behind the initializer", []CallTruth{build, read, lazy}, behind, map[CallClass]int{CallEdgeFound: 2, CallImplicitEdge: 1}},
		// nothing else says that `read` ran: the lazy-init line at its read does
		{"only the read says the reader ran", []CallTruth{lazy}, behind, map[CallClass]int{CallImplicitEdge: 1}},
		{"an initializer that reads another", []CallTruth{build, read, lazy},
			[]CallEdge{made(4, 3, "p#C.y$init", "C.x$init"), made(20, 4, "p#read", "C.y$init"), user(3, 1, "p#C.x$init", "describe")},
			map[CallClass]int{CallEdgeFound: 2, CallImplicitEdge: 1}},
		{"a call that the truth lacks, in the constructor", []CallTruth{build, read, lazy}, append([]CallEdge{user(3, 2, "p#C.new", "other")}, inCtor...),
			map[CallClass]int{CallEdgeFound: 2, CallImplicitEdge: 1, CallExtra: 1}},
		{"a call that the truth lacks, behind the initializer", []CallTruth{build, read, lazy}, append([]CallEdge{user(3, 2, "p#C.x$init", "other")}, behind...),
			map[CallClass]int{CallEdgeFound: 2, CallImplicitEdge: 1, CallExtra: 1}},
		// a function of the fixture that has the name of an initializer is a function like the others
		{"a function of the user named a$init", []CallTruth{build, read, lazy}, append([]CallEdge{user(12, 2, "p#main", "a$init")}, inCtor...),
			map[CallClass]int{CallEdgeFound: 2, CallImplicitEdge: 1, CallExtra: 1}},
		// `read` is known to have run only by the line that takes the edge into it by its convention
		{"a reader that ran by a convention only", []CallTruth{build, {Fixture: "fx", Site: p(13), Callee: p(19), Name: "read", Implicit: true, Kind: "std-callback"}},
			[]CallEdge{made(21, 3, "p#read", "C.x$init"), user(3, 2, "p#C.x$init", "other")},
			map[CallClass]int{CallEdgeFound: 1, CallImplicitEdge: 1, CallExtra: 1}},
		// the read of the line has lost its call of the initializer, and another read that ran still has one: the line does not take the edge inside
		{"the call of the initializer at the read of the line is lost", []CallTruth{build, read, lazy},
			[]CallEdge{made(21, 3, "p#main", "C.x$init"), user(3, 1, "p#C.x$init", "describe")},
			map[CallClass]int{CallEdgeFound: 2, CallImplicitNoEdge: 1, CallExtra: 1}},
		{"the call is lost, and the read is on the line of the declaration", []CallTruth{build, read, {Fixture: "fx", Site: p(3), Callee: p(1), Name: "describe", Implicit: true, Kind: "lazy-init", Stmt: p(3)}},
			[]CallEdge{made(21, 3, "p#main", "C.x$init"), user(3, 1, "p#C.x$init", "describe")},
			map[CallClass]int{CallEdgeFound: 2, CallImplicitNoEdge: 1, CallExtra: 1}},
		{"the call between two initializers is lost", []CallTruth{build, read, lazy},
			[]CallEdge{made(20, 4, "p#read", "C.y$init"), made(21, 3, "p#main", "C.x$init"), user(3, 1, "p#C.x$init", "describe")},
			map[CallClass]int{CallEdgeFound: 2, CallImplicitNoEdge: 1, CallExtra: 1}},
		// a function of the fixture that has the name of an initializer is not one: what a `late` local of it calls is the line's
		{"a late local in a function of the user named a$init", []CallTruth{build, read, lazy, {Fixture: "fx", Site: p(13), Callee: p(2), Name: "a$init"}},
			[]CallEdge{user(13, 2, "p#main", "a$init"), user(3, 1, "p#a$init", "describe")},
			map[CallClass]int{CallEdgeFound: 3, CallImplicitEdge: 1}},
		// a line that was read from the source says of no read that it ran
		{"a static line at the read", []CallTruth{{Fixture: "fx", Site: p(20), Callee: p(1), Name: "describe", Implicit: true, Kind: "lazy-init", Stmt: p(3), Derived: derivedStatic}},
			[]CallEdge{made(20, 3, "p#read", "C.x$init"), user(3, 2, "p#C.x$init", "other")},
			map[CallClass]int{CallStaticSilentMiss: 1}},
		// a closure has no symbol either: its call is a call
		{"a closure", []CallTruth{build, read, lazy}, append([]CallEdge{made(12, 2, "p#main", "main$1")}, inCtor...),
			map[CallClass]int{CallEdgeFound: 2, CallImplicitEdge: 1, CallExtra: 1}},
		// the initializer stands on the line of the callee of the line: the call of the initializer is not that callee
		{"the initializer is not the callee on its line", []CallTruth{{Fixture: "fx", Site: p(20), Callee: p(3), Name: "closure"}},
			[]CallEdge{made(20, 3, "p#read", "C.x$init")}, map[CallClass]int{CallSilentMiss: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edges := tc.edges
			if len(tc.truth) > 1 {
				edges = append(append([]CallEdge{}, common...), edges...)
			}
			got := map[CallClass]int{}
			var rows []string
			for _, r := range ClassifyCalls("dart", "fx", tc.truth, &CallResult{Edges: edges}) {
				got[r.Class]++
				rows = append(rows, r.Class.String()+" "+r.Callee)
			}
			if !maps.Equal(got, tc.want) {
				t.Errorf("got %v, want %v:\n%s", got, tc.want, strings.Join(rows, "\n"))
			}
		})
	}
}
