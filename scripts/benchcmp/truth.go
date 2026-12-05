// Package main of benchcmp: compares the value flows that rivus reports with the ground truth of rivus-bench (truth/go/<fixture>.flow.jsonl)
// and prints a table of the agreement per kind of syntax. The ground truth does not come from rivus; this says on which syntax the graph is right.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

// Pos is a place in a fixture: the file (its base name) and the line. The column is not compared: rivus reports the parenthesis of a call and the
// ground truth the start of the expression.
type Pos struct {
	File string
	Line int
}

func (p Pos) String() string { return fmt.Sprintf("%s:%d", p.File, p.Line) }

// Truth is one line of a flow.jsonl: a pair (source, sink) of a function of a fixture, that is a flow or (flow false) a control.
type Truth struct {
	Fixture  string
	ID       string
	Func     string
	Flow     bool
	Implicit bool // a flow by control dependence
	Source   Pos
	Sink     Pos
}

// Kind is the kind of syntax of a fixture: what stands before "--" in <kind>--<variant> (the whole id when there is no "--").
func Kind(fixture string) string {
	k, _, _ := strings.Cut(fixture, "--")
	return k
}

type truthLine struct {
	Fixture  string `json:"fixture"`
	Flow     bool   `json:"flow"`
	Func     string `json:"func"`
	ID       string `json:"id"`
	Implicit bool   `json:"implicit"`
	Sink     string `json:"sink"`
	Source   string `json:"source"`
}

// ParseTruth reads a flow.jsonl. A blank line is skipped; any other line that is not as expected is an error that names the line.
func ParseTruth(r io.Reader) ([]Truth, error) {
	var out []Truth
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var l truthLine
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		src, err := parseLoc(l.Source)
		if err != nil {
			return nil, fmt.Errorf("line %d: source: %w", n, err)
		}
		snk, err := parseLoc(l.Sink)
		if err != nil {
			return nil, fmt.Errorf("line %d: sink: %w", n, err)
		}
		if l.Fixture == "" || l.Func == "" {
			return nil, fmt.Errorf("line %d: no fixture or func", n)
		}
		out = append(out, Truth{Fixture: l.Fixture, ID: l.ID, Func: l.Func, Flow: l.Flow, Implicit: l.Implicit, Source: src, Sink: snk})
	}
	return out, sc.Err()
}

// parseLoc reads "file:line:col" (or "file:line").
func parseLoc(s string) (Pos, error) {
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return Pos{}, fmt.Errorf("not file:line:col: %q", s)
	}
	line, err := strconv.Atoi(parts[1])
	if err != nil || line <= 0 {
		return Pos{}, fmt.Errorf("bad line in %q", s)
	}
	return Pos{File: path.Base(parts[0]), Line: line}, nil
}
