package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// CallTruth is one line of a calls.jsonl of rivus-bench: a call that ran, from a place in the fixture (Site) to a function that the fixture defines
// (Callee, the place of its declaration; Name is what the line calls it, "T.m"). Implicit marks a call that the runtime makes and the source does not
// write (defer, a getter, the string conversion of an interpolation, ...); Kind says which.
type CallTruth struct {
	Fixture  string
	Site     Pos
	Callee   Pos
	Name     string
	Implicit bool
	Kind     string
	// Stmt is the place of the statement that makes the call (`stmt` of a line), or the zero Pos when the line has none. A deferred call runs where the
	// function ends (Site), and rivus puts its edge at the `defer` statement (Stmt).
	Stmt Pos
	// Derived is `derived` of a line: "static" for a line that rivus-bench read from the source (a call to a constructor that has no body: no probe, so
	// no run saw it), "site" for a line whose call a run saw but whose site it did not (rivus-bench v0.31.0: the frame of the code that awaits a default
	// StreamController's listener is not visible at run time, so the site is the `add` call), empty for a line that a run recorded (v0.5.0, DESIGN.md §3).
	// A "site" line is counted as any line a run recorded.
	Derived string
}

// derivedStatic is the value of `derived` of a line that was read from the source and not seen in a run.
const derivedStatic = "static"

// derivedSite is the value of `derived` of a line that a run saw, with the site taken from the source.
const derivedSite = "site"

// observed says whether a run saw the call of the line: a line that was read from the source is not a call that ran.
func (t CallTruth) observed() bool { return t.Derived != derivedStatic }

// ID is the callee as the line of the ground truth writes it ("fixture.go:5:6 first").
func (t CallTruth) ID() string { return fmt.Sprintf("%s %s", t.Callee, t.Name) }

type callTruthLine struct {
	Callee   string `json:"callee"`
	Fixture  string `json:"fixture"`
	Implicit bool   `json:"implicit"`
	Kind     string `json:"kind"`
	Site     string `json:"site"`
	Stmt     string `json:"stmt"`
	Derived  string `json:"derived"`
}

// ParseCallTruth reads a calls.jsonl. A blank line is skipped; any other line that is not as expected is an error that names the line. The line of
// a call that the ground truth records twice (a deferred call and an explicit one of the same function at the same site: told apart by `stmt`) is two rows.
func ParseCallTruth(r io.Reader) ([]CallTruth, error) {
	var out []CallTruth
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var l callTruthLine
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if l.Fixture == "" {
			return nil, fmt.Errorf("line %d: no fixture", n)
		}
		site, err := parseLoc(l.Site)
		if err != nil {
			return nil, fmt.Errorf("line %d: site: %w", n, err)
		}
		pos, name, ok := strings.Cut(l.Callee, " ")
		if !ok || name == "" {
			return nil, fmt.Errorf("line %d: callee is not \"file:line:col name\": %q", n, l.Callee)
		}
		callee, err := parseLoc(pos)
		if err != nil {
			return nil, fmt.Errorf("line %d: callee: %w", n, err)
		}
		var stmt Pos
		if l.Stmt != "" {
			if stmt, err = parseLoc(l.Stmt); err != nil {
				return nil, fmt.Errorf("line %d: stmt: %w", n, err)
			}
		}
		if l.Derived != "" && l.Derived != derivedStatic && l.Derived != derivedSite {
			return nil, fmt.Errorf("line %d: derived is %q, not %q or %q", n, l.Derived, derivedStatic, derivedSite)
		}
		out = append(out, CallTruth{Fixture: l.Fixture, Site: site, Callee: callee, Name: name, Implicit: l.Implicit, Kind: l.Kind, Stmt: stmt, Derived: l.Derived})
	}
	return out, sc.Err()
}

// implicitCtorCallee says whether the edge e goes to the constructor that the line of a static call (derived: static) names, as a constructor that the
// compiler makes for a class that has none (implicit-default): rivus gives it no place of its own (1:1 of the file), where the line puts it at the
// class (3:7). The name of the callee is what tells it from another function, and only a line that was read from the source can name such a constructor
// (a run records only a function that has a probe, and it has a body).
func (t CallTruth) implicitCtorCallee(e CallEdge) bool {
	return t.Derived == derivedStatic && e.Callee.File == t.Callee.File && e.Callee.Line == 1 && e.Callee.Col == 1 && ctorName(e.CalleeID) == ctorName(t.Name)
}

// staticSuperCtor says whether the line is the call of a class's implicit constructor to the one of its super class (kind super-ctor), read from the
// source (derived: static). The compiler makes the constructor, so it has no place, and rivus puts its call at 1:1 of the file (the callee is still compared).
func (t CallTruth) staticSuperCtor() bool {
	return t.Derived == derivedStatic && t.Kind == "super-ctor"
}

// matches says whether the edge e is the call of the line, as far as its place goes (the callee is compared by the caller). The place is the one of the
// line (Site); and, for a deferred call, the place of the `defer` statement (Stmt): the ground truth records the place where the call ran (the end of
// the function: a return, or the closing brace), and rivus has the edge at the statement that defers it, so it is the same call. An edge that has no
// site (a call that the builder adds) stands for a line of a kind that the runtime makes at a place that is not a call (noSiteKinds) and for no other:
// the pointer wrappers and the thunks that the compiler adds have no site either, and they are not the call that the ground truth records from the std
// library (fmt, sort, errors).
func (t CallTruth) matches(e CallEdge, cols bool) bool {
	if e.NoSite {
		return t.Implicit && noSiteKinds[t.Kind]
	}
	if t.staticSuperCtor() && e.Site.Line == 1 && e.Site.Col == 1 {
		return true // the constructor that the compiler made has no place: rivus puts the call at 1:1 of the file
	}
	return e.Site.at(t.Site, cols) || (t.Kind == "defer" && t.Stmt.Line != 0 && e.Site.at(t.Stmt, cols))
}

// sameStmtConvention says whether the edge e is at the place that rivus gives to a call that the ground truth records where it ran, for the two kinds
// of implicit lines whose place differs by convention (not by the call). It is not part of matches: ClassifyCalls asks it only of the edges that would
// be extra, for the lines that have no edge otherwise.
//   - lazy-init (a `late` initialiser): the ground truth has the place of the read, rivus the place of the declaration, which is the `stmt` of the
//     line. The edge is in the statement when it is on the line of the stmt (the lines are compared, not the columns: the call is inside the declaration);
//   - std-callback (the callback of a lazy iterator, `[5].map(Box.new).toList()`): the ground truth has the place of the call that runs it (`toList`),
//     rivus the place of the call that is given it (`map`). The line has no stmt, so the edge counts when it is on the line of the site or on the line
//     before it (the chain of one statement goes on to the next line).
//
// The callee is still compared by the caller, so an edge to another function, in another file or in another statement is not the line's.
func (t CallTruth) sameStmtConvention(e CallEdge) bool {
	if !t.Implicit || e.Site.File != t.Site.File {
		return false
	}
	switch t.Kind {
	case "lazy-init":
		return t.Stmt.Line != 0 && e.Site.File == t.Stmt.File && e.Site.Line == t.Stmt.Line
	case "std-callback":
		return t.Stmt.Line == 0 && (e.Site.Line == t.Site.Line || e.Site.Line == t.Site.Line-1)
	}
	return false
}

// noSiteKinds are the kinds of the implicit lines whose call rivus has without a site: a range-over-func loop calls its iterator, a package calls its
// init functions and the init of the packages it imports.
var noSiteKinds = map[string]bool{"range-func": true, "init-func": true, "import-init": true}
