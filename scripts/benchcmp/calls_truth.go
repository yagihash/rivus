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
}

// ID is the callee as the line of the ground truth writes it ("fixture.go:5:6 first").
func (t CallTruth) ID() string { return fmt.Sprintf("%s %s", t.Callee, t.Name) }

type callTruthLine struct {
	Callee   string `json:"callee"`
	Fixture  string `json:"fixture"`
	Implicit bool   `json:"implicit"`
	Kind     string `json:"kind"`
	Site     string `json:"site"`
}

// ParseCallTruth reads a calls.jsonl. A blank line is skipped; any other line that is not as expected is an error that names the line. The line of
// a call that the ground truth records twice (a deferred call and an explicit one of the same function at the same site: told apart by `stmt`, which
// is not read here) is two rows.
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
		out = append(out, CallTruth{Fixture: l.Fixture, Site: site, Callee: callee, Name: name, Implicit: l.Implicit, Kind: l.Kind})
	}
	return out, sc.Err()
}
