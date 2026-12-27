// Package main of benchcmp: compares the value flows that rivus reports with the ground truth of rivus-bench (truth/go/<fixture>.flow.jsonl)
// and prints a table of the agreement per kind of syntax. The ground truth does not come from rivus; this says on which syntax the graph is right.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// Pos is a place in a fixture: the file (its base name), the line and the column (1-based, in bytes; 0 when it is not known). The ground truth
// points at the start of the expression (see doc.go, "Places"); rivus points at the opening parenthesis of a call, which Source.startOf turns into it.
type Pos struct {
	File      string
	Line, Col int
}

func (p Pos) String() string {
	if p.Col == 0 {
		return fmt.Sprintf("%s:%d", p.File, p.Line)
	}
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
}

// at says whether the place p that rivus reported is the place t of the ground truth: the same file and line, and, with cols, the same column
// (unless the ground truth has none). Without the source of the fixture the columns of rivus cannot be turned into the ones of the ground truth,
// so only the lines are compared (Dart).
func (p Pos) at(t Pos, cols bool) bool {
	return p.File == t.File && p.Line == t.Line && (!cols || t.Col == 0 || p.Col == t.Col)
}

// Truth is one line of a flow.jsonl: a pair (source, sink) of a function of a fixture, that is a flow or (flow false) a control.
type Truth struct {
	Fixture  string
	ID       string
	Func     string
	Flow     bool
	Implicit bool // a flow by control dependence
	Source   Pos
	Sink     Pos
	// Type is the type of the value of the row ("int" or "string": the variant of the fixture), SinkType the type that the sink has when it is not the
	// one of the source (empty when it is the same: a comparison of ints is a row whose sink is a bool). rivus-bench v0.3.0 puts `type` on every row.
	Type     string
	SinkType string
	// Hops are the layers that the flow crosses (rows of programs/ and combos/ have them), and OnPath says that the row is counted by the functions of its path
	// (see uncertainForRow); the runners of programs and combos set it, a row of truth/<lang> and of stdlib/ has neither.
	Hops   []Hop
	OnPath bool
	// Axis and AlsoAxes are the axes of the value flow that the row tells apart (rows of programs/ and axes/); empty for a row that has none.
	Axis     string
	AlsoAxes []string
	// Neutralised: see truthLine. Only the std measurement reads it.
	Neutralised []string
}

// Kind is the kind of syntax of a fixture: what stands before "--" in <kind>--<variant> (the whole id when there is no "--").
func Kind(fixture string) string {
	k, _, _ := strings.Cut(fixture, "--")
	return k
}

// truthLine is a row of <fixture>.flow.jsonl. The newer fields of rivus-bench (data_dependent, data_reason) are not read: they take no part in
// the classification, and encoding/json skips them. Whether to use them is decided later.
type truthLine struct {
	Fixture  string   `json:"fixture"`
	Flow     bool     `json:"flow"`
	Func     string   `json:"func"`
	ID       string   `json:"id"`
	Implicit bool     `json:"implicit"`
	Sink     string   `json:"sink"`
	SinkType string   `json:"sink_type"`
	Source   string   `json:"source"`
	Type     string   `json:"type"`
	Axis     string   `json:"axis"`
	AlsoAxes []string `json:"also_axes"`
	// Neutralised are the categories that the row's sink value is verified harmless for ("xss": rivus-bench v0.52.0, only a row of stdlib/ has it).
	Neutralised []string `json:"neutralised"`
	Hops        []struct {
		Callee string `json:"callee"`
		Site   string `json:"site"`
	} `json:"hops"`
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
		// a row without a type is from a version of rivus-bench older than v0.3.0: it is not read as an int (the string rows would be counted as ints)
		if l.Type == "" {
			return nil, fmt.Errorf("line %d: no type (rivus-bench v0.3.0 or newer puts `type` on every row): is this a ground truth of an older version?", n)
		}
		t := Truth{Fixture: l.Fixture, ID: l.ID, Func: l.Func, Flow: l.Flow, Implicit: l.Implicit, Source: src, Sink: snk, Type: l.Type, SinkType: l.SinkType, Axis: l.Axis, AlsoAxes: l.AlsoAxes, Neutralised: l.Neutralised}
		for _, h := range l.Hops {
			hop, err := parseHop(h.Callee, h.Site)
			if err != nil {
				return nil, fmt.Errorf("line %d: hop: %w", n, err)
			}
			t.Hops = append(t.Hops, hop)
		}
		out = append(out, t)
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
	col := 0
	if len(parts) == 3 {
		if col, err = strconv.Atoi(parts[2]); err != nil || col <= 0 {
			return Pos{}, fmt.Errorf("bad column in %q", s)
		}
	}
	return Pos{File: fileKey(parts[0]), Line: line, Col: col}, nil
}

// fileKey is the name of a file in a Pos: a relative path (the ground truth's, or what rivus prints relative to the directory it analysed) is kept,
// cleaned and with slashes, so that two files of one name in two directories of a fixture (carrier.go and carrier/carrier.go of a combo) stay apart;
// an absolute path (a file outside the fixture: the harness, a library) is its base name. A file of a flat fixture is its base name either way.
func fileKey(f string) string {
	if f == "" {
		return ""
	}
	if filepath.IsAbs(f) || path.IsAbs(filepath.ToSlash(f)) {
		if rel, ok := progRel(f); ok {
			return rel
		}
		return path.Base(filepath.ToSlash(f))
	}
	return path.Clean(filepath.ToSlash(f))
}
