package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A sink that a go or defer statement calls directly is reported by rivus at the keyword, and is in the ground truth of the flows at the start of the
// call. The keyword stands for that call only.
func TestStatementSinkPlace(t *testing.T) {
	const code = `package main

func f(s string) {
	defer sink(s)
	go sink(s)
	defer sink(s); sink(s)
	defer func() { sink(s) }()
}
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fixture.go"), []byte(code), 0o600); err != nil {
		t.Fatal(err)
	}
	src, err := LoadSource(dir)
	if err != nil {
		t.Fatal(err)
	}
	// column is the column of the n-th (from 0) occurrence of text in the line
	column := func(line int, text string, n int) int {
		l, at := strings.Split(code, "\n")[line-1], 0
		for range n {
			at += strings.Index(l[at:], text) + 1
		}
		return at + strings.Index(l[at:], text) + 1
	}
	source := Pos{File: "fixture.go", Line: 3, Col: 8}
	for _, tc := range []struct {
		name            string
		line, col       int // where rivus reports the sink
		truthCol        int // where the ground truth has the sink of the row
		flowClass, ctrl Class
	}{
		{"defer", 4, column(4, "defer", 0), column(4, "sink", 0), Match, FalsePositive},
		{"go", 5, column(5, "go", 0), column(5, "sink", 0), Match, FalsePositive},
		{"two sinks, the deferred one", 6, column(6, "defer", 0), column(6, "sink", 0), Match, FalsePositive},
		{"two sinks, the keyword is not the other one", 6, column(6, "defer", 0), column(6, "sink", 1), SilentMiss, ControlOK},
		{"two sinks, the other one", 6, column(6, "(", 1), column(6, "sink", 1), Match, FalsePositive},
		{"two sinks, the other one is not the deferred one", 6, column(6, "(", 1), column(6, "sink", 0), SilentMiss, ControlOK},
		{"literal: the keyword is not the sink inside", 7, column(7, "defer", 0), column(7, "sink", 0), SilentMiss, ControlOK},
		{"literal: the sink inside", 7, column(7, "(", 1), column(7, "sink", 0), Match, FalsePositive},
	} {
		js := fmt.Sprintf(`{"findings":[{"source":{"position":{"file":"fixture.go","line":%d,"column":%d}},"sink":{"position":{"file":"fixture.go","line":%d,"column":%d}}}]}`,
			source.Line, source.Col, tc.line, tc.col)
		res, err := ParseResult(strings.NewReader(js), src)
		if err != nil {
			t.Fatal(err)
		}
		row := Truth{Func: "f", Flow: true, Source: source, Sink: Pos{File: "fixture.go", Line: tc.line, Col: tc.truthCol}}
		if got := Classify(row, res); got != tc.flowClass {
			t.Errorf("%s: flow %s, want %s", tc.name, got, tc.flowClass)
		}
		// a control at the same place: a report there is one of rivus too
		row.Flow = false
		if got := Classify(row, res); got != tc.ctrl {
			t.Errorf("%s: control %s, want %s", tc.name, got, tc.ctrl)
		}
	}
	// only the sink of a flow is read so: the places of the calls and of a source are as they were
	keyword := Pos{File: "fixture.go", Line: 4, Col: column(4, "defer", 0)}
	if got := src.normalize(keyword); got != keyword {
		t.Errorf("normalize(%v) = %v, want it unchanged", keyword, got)
	}
}
