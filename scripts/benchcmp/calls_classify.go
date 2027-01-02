package main

import (
	"path"
	"sort"
	"strings"
)

// CallClass is how a line of the ground truth of the calls (a call that ran) and the call graph of rivus agree. An implicit call (the runtime makes it,
// the source does not write it) has the two classes of its own, as an implicit flow has: it is never counted as a silent miss. Extra is not a line of
// the ground truth: it is an edge of rivus that the ground truth does not have.
type CallClass int

const (
	CallEdgeFound         CallClass = iota // rivus has the edge: site -> callee
	CallUncertain                          // no edge, but rivus says it is not sure of the call at that site
	CallSilentMiss                         // no edge and no uncertainty at that site: the edge is lost without a word
	CallImplicitEdge                       // an implicit call that rivus has the edge of
	CallImplicitNoEdge                     // an implicit call that rivus has no edge of and no uncertainty at the site of: the edge is lost without a word
	CallExtra                              // an edge that the ground truth does not have, to a function of the fixture, from a place of the fixture
	CallStaticEdge                         // a line read from the source (derived: static, not seen in a run) that rivus has the edge of
	CallStaticUncertain                    // a derived: static line with no edge, but an uncertainty at the site
	CallStaticSilentMiss                   // a derived: static line with no edge and no uncertainty at the site
	CallExtraUnprobed                      // an edge that the ground truth cannot have: to a constructor that has no probe (rivus-bench probes the functions that have a body)
	CallImplicitUncertain                  // an implicit call with no edge, but an uncertainty at the site (as uncertain is for an explicit call)
	numCallClasses
)

// callSlugs are the names of the classes in the TSV.
var callSlugs = [numCallClasses]string{
	CallEdgeFound:         "edge",
	CallUncertain:         "uncertain",
	CallSilentMiss:        "silent_miss",
	CallImplicitEdge:      "implicit_edge",
	CallImplicitNoEdge:    "implicit_no_edge",
	CallExtra:             "extra",
	CallStaticEdge:        "static_edge",
	CallStaticUncertain:   "static_uncertain",
	CallStaticSilentMiss:  "static_silent_miss",
	CallExtraUnprobed:     "extra_unprobed",
	CallImplicitUncertain: "implicit_uncertain",
}

func (c CallClass) String() string { return callSlugs[c] }

// isExtra says whether the row is an edge of rivus (extra, or extra_unprobed) and not a line of the ground truth.
func (c CallClass) isExtra() bool { return c == CallExtra || c == CallExtraUnprobed }

// isStatic says whether the row is a line that was read from the source (derived: static) and not seen in a run. Such a line is counted apart from the
// lines that ran: it is not a call that ran, and a call that rivus loses there is not the loss of a call that ran.
func (c CallClass) isStatic() bool {
	return c == CallStaticEdge || c == CallStaticUncertain || c == CallStaticSilentMiss
}

// CallRow is a line of the ground truth with its class, or (CallExtra) an edge of rivus that has no line.
type CallRow struct {
	Lang    string
	Fixture string
	Site    Pos
	// Callee is the callee as the ground truth writes it ("fixture.go:5:6 first"); for an extra edge, the place of the declaration and the symbol of rivus.
	Callee   string
	Implicit bool
	Class    CallClass
	// Detail is what rivus says of the row: for an edge the kinds of the edges (static, interface, value), for an uncertain row (or an implicit call
	// without an edge) the kinds of the uncertainties at the site, none for a silent miss.
	Detail []string
	// Context is set on an extra edge that is an edge of the flow layer only (CallEdge.Context): every edge of the call to that callee is one. The extra edges
	// of the structure layer, and those that the call's own candidates give, have it unset.
	Context bool
}

// ClassifyCalls classifies the lines of the ground truth of a fixture, and adds a row for every extra edge. The places are compared with their
// columns when rivus has the source of the fixture (Go: the places of rivus are turned into the ones of the ground truth), and with their lines
// only when it has not (Dart).
//
// An extra edge to a function that the ground truth cannot name is counted apart (extra_unprobed, see CallResult.unprobed), so that extra is only what
// rivus may have wrong.
//
// Extra edges are the ones of rivus that match no line, and that are in the scope of the ground truth:
//   - the call is at a place of a file that the ground truth of the fixture names (a file of a site or of a callee), and the callee is declared in one:
//     the ground truth records only the functions of the fixture that carry a probe, called from the fixture, so an edge to the library, to the harness,
//     or from the driver (main.go) is not compared;
//   - the call is in a function that ran: one that holds a call of a line, that a line calls, or an initializer that a read calls (ranInitializers). The functions that only the value-flow variants run
//     (flow_*, ctrl_*) are not run by the observation of the calls, so the ground truth says nothing of their calls.
//
// A function that ran and made no call of a line (all its edges are extra, or it calls nothing) is not seen as one that ran. An edge of a call that the
// run did not make in a function that ran (a branch that did not run, or a candidate of a call through an interface that was not the one) is extra:
// the ground truth is what ran.
func ClassifyCalls(lang, fixture string, truths []CallTruth, res *CallResult) []CallRow {
	cols := res.src != nil
	files := map[string]bool{}
	var rows []CallRow
	calls, inits := res.splitInitializers(lang) // only calls are matched with lines or counted as extra
	used := map[int]bool{}                      // the edges of calls that a line has
	initFns := newInitializers(lang, calls, inits, cols)
	ran := map[string]bool{}
	for _, t := range truths {
		files[t.Site.File], files[t.Callee.File] = true, true
		var kinds []string
		placeless := false // a super-ctor line has taken an edge that has no place (1:1)
		for i, e := range calls {
			if t.matches(e, cols) && (e.Callee.at(t.Callee, cols) || t.implicitCtorCallee(e)) && initFns.mayTake(t, e) {
				if t.staticSuperCtor() && !e.Site.at(t.Site, cols) {
					// The edge has no place (1:1), so the caller is what tells the lines apart, and the line has no caller: a line takes one such edge,
					// and an edge serves one line. Two subclasses of one parent, with the edge of one only, are one static_edge and one static_silent_miss.
					// Which line gets which edge is therefore the order of the lines and of the edges. When the edges differ in kind, the Detail of a
					// line is the kind of the edge it took, which need not be the edge of that subclass.
					if placeless || used[i] {
						continue
					}
					placeless = true
				}
				used[i] = true
				if t.observed() {
					ran[e.Caller], ran[e.CalleeID] = true, true
				}
				kinds = appendOnce(kinds, e.Kind)
			}
		}
		row := CallRow{Lang: lang, Fixture: t.Fixture, Site: t.Site, Callee: t.ID(), Implicit: t.Implicit}
		switch {
		case len(kinds) > 0:
			row.Class, row.Detail = CallEdgeFound, kinds
			if t.Implicit {
				row.Class = CallImplicitEdge
			}
			if t.Derived == derivedStatic {
				row.Class = CallStaticEdge
			}
		default:
			row.Detail = res.uncertaintyKindsAt(t.Site)
			switch {
			case t.Derived == derivedStatic && len(row.Detail) > 0:
				row.Class = CallStaticUncertain
			case t.Derived == derivedStatic:
				row.Class = CallStaticSilentMiss
			case t.Implicit && len(row.Detail) > 0:
				row.Class = CallImplicitUncertain
			case t.Implicit:
				row.Class = CallImplicitNoEdge
			case len(row.Detail) > 0:
				row.Class = CallUncertain
			default:
				row.Class = CallSilentMiss
			}
		}
		rows = append(rows, row)
	}
	ranInitializers(truths, inits, cols, ran)
	// An implicit line of a kind whose place is a convention (lazy-init, std-callback, see sameStmtConvention) that has no edge takes an edge that would
	// be extra, of the same callee and the same statement: the edge is right, and the ground truth puts the line at another place.
	inScope := func(i int) bool {
		e := calls[i]
		return !used[i] && ran[e.Caller] && files[e.Site.File] && files[e.Callee.File]
	}
	for ri := range rows {
		t := truths[ri]
		if c := rows[ri].Class; c != CallImplicitUncertain && c != CallImplicitNoEdge {
			continue
		}
		var kinds []string
		var take []int
		for i, e := range calls {
			if inScope(i) && t.sameStmtConvention(e) && e.Callee.at(t.Callee, cols) && initFns.mayTake(t, e) {
				take = append(take, i)
				kinds = appendOnce(kinds, e.Kind)
			}
		}
		for _, i := range take {
			used[i] = true
			ran[calls[i].CalleeID] = true // the callee ran, as the one of a line that matches (the line is implicit, never derived: static)
		}
		if len(take) > 0 {
			rows[ri].Class, rows[ri].Detail = CallImplicitEdge, kinds
		}
	}
	ranInitializers(truths, inits, cols, ran) // a function that only an edge taken above says ran may read one too
	// an extra edge is of the flow layer when every edge of the call to that callee is
	structural := map[[2]Pos]bool{}
	for i, e := range calls {
		if !used[i] && !e.Context {
			structural[[2]Pos{e.Site, e.Callee}] = true
		}
	}
	seen := map[[2]Pos]bool{}
	for i, e := range calls {
		if used[i] || !ran[e.Caller] || !files[e.Site.File] || !files[e.Callee.File] || seen[[2]Pos{e.Site, e.Callee}] {
			continue
		}
		seen[[2]Pos{e.Site, e.Callee}] = true
		class := CallExtra
		if res.unprobed(e) {
			class = CallExtraUnprobed
		}
		row := CallRow{Lang: lang, Fixture: fixture, Site: e.Site, Callee: e.Callee.String() + " " + shortSymbol(e.Symbol), Class: class, Detail: []string{e.Kind}}
		if e.Context && !structural[[2]Pos{e.Site, e.Callee}] {
			row.Context = true
			row.Detail = appendOnce(row.Detail, "context")
		}
		rows = append(rows, row)
	}
	return rows
}

// shortSymbol is the name of a symbol without its package ("pkg/path.T.m" -> "T.m").
func shortSymbol(sym string) string {
	if n := funcName(sym); n != "" {
		return n
	}
	return path.Base(strings.TrimSpace(sym)) // a closure: the last element of its symbol
}

func appendOnce(list []string, s string) []string {
	i := sort.SearchStrings(list, s)
	if i < len(list) && list[i] == s {
		return list
	}
	list = append(list, "")
	copy(list[i+1:], list[i:])
	list[i] = s
	return list
}
