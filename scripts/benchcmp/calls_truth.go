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
}

// ID is the callee as the line of the ground truth writes it ("fixture.go:5:6 first").
func (t CallTruth) ID() string { return fmt.Sprintf("%s %s", t.Callee, t.Name) }

type callTruthLine struct {
	Callee   string `json:"callee"`
	Fixture  string `json:"fixture"`
	Implicit bool   `json:"implicit"`
	Kind     string `json:"kind"`
	Site     string `json:"site"`
	Stmt     string `json:"stmt"`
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
		out = append(out, CallTruth{Fixture: l.Fixture, Site: site, Callee: callee, Name: name, Implicit: l.Implicit, Kind: l.Kind, Stmt: stmt})
	}
	return out, sc.Err()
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
	return e.Site.at(t.Site, cols) || (t.Kind == "defer" && t.Stmt.Line != 0 && e.Site.at(t.Stmt, cols))
}

// noSiteKinds are the kinds of the implicit lines whose call rivus has without a site: a range-over-func loop calls its iterator, a package calls its
// init functions and the init of the packages it imports.
var noSiteKinds = map[string]bool{"range-func": true, "init-func": true, "import-init": true}
