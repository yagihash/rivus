package graphdb

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// directedAt is a position on a line of gen.go that a directive gives to the same line of g.y, and 100 lines on.
func directedAt(line int) ir.Position {
	return ir.Position{File: "gen.go", Line: line, Column: 2, Offset: line * 10, Directive: ir.DirectivePos{File: "g.y", Line: line + 100, Column: line}}
}

// Every position that a finding holds comes back with the place that a directive gives it, and one under no directive
// comes back with none. Writing the findings again changes nothing.
func TestDirectivesOfFindingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.db")
	src := &sites.Site{ID: "s1", Role: "source", Symbol: "x.Src", Position: directedAt(1)}
	snk := &sites.Site{ID: "s2", Role: "sink", Symbol: "x.Sink", Position: ir.Position{File: "gen.go", Line: 2, Column: 2, Offset: 20}}
	if _, err := Write(path, &Input{Graph: &sg.Program{}, Sites: []*sites.Site{src, snk}}); err != nil {
		t.Fatal(err)
	}
	note := func(line int) []*taint.Uncertainty {
		return []*taint.Uncertainty{{Kind: "k", AttributableTo: taint.AttributableTarget, Position: directedAt(line)}}
	}
	cs := directedAt(5)
	f := plainFinding("f1")
	f.Uncertainties, f.ReferenceNotes = note(3), note(4)
	f.ConditionalNodes = []taint.ConditionalNode{{Function: "f", Location: directedAt(6), CallSite: &cs, Outcomes: map[string]string{},
		Provenance: &taint.Provenance{Resolved: []taint.ResolvedValue{{Value: "v", CallSite: directedAt(7)}},
			Unresolved: []taint.UnresolvedValue{{TerminalKind: "limit", Position: directedAt(8)}}}}}
	f.GuardedBy = []taint.SinkCheck{{Position: directedAt(9)}}
	f.Paths = []taint.Path{taint.NewPath([]taint.Step{{Func: "f", Desc: "call", Position: directedAt(10), Notes: note(11), ReferenceNotes: note(12)}}, 0)}
	in := &Findings{Findings: []*taint.Finding{f}, Uncertainties: note(13), Run: Run{IncompleteReasons: []string{}}}
	for range 2 {
		if err := WriteFindings(path, in); err != nil {
			t.Fatal(err)
		}
	}
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	got, err := d.ReadFindings()
	if err != nil {
		t.Fatal(err)
	}
	g := got.Findings[0]
	step := g.Paths[0].StepList()[0]
	for name, p := range map[string]struct{ got, want ir.Position }{
		"source":         {g.Source.Position, directedAt(1)},
		"sink":           {g.Sink.Position, snk.Position},
		"uncertainty":    {g.Uncertainties[0].Position, directedAt(3)},
		"reference note": {g.ReferenceNotes[0].Position, directedAt(4)},
		"call site":      {*g.ConditionalNodes[0].CallSite, directedAt(5)},
		"location":       {g.ConditionalNodes[0].Location, directedAt(6)},
		"resolved":       {g.ConditionalNodes[0].Provenance.Resolved[0].CallSite, directedAt(7)},
		"unresolved":     {g.ConditionalNodes[0].Provenance.Unresolved[0].Position, directedAt(8)},
		"guard":          {g.GuardedBy[0].Position, directedAt(9)},
		"step":           {step.Position, directedAt(10)},
		"step note":      {step.Notes[0].Position, directedAt(11)},
		"step reference": {step.ReferenceNotes[0].Position, directedAt(12)},
		"report note":    {got.Uncertainties[0].Position, directedAt(13)},
	} {
		if !reflect.DeepEqual(p.got, p.want) {
			t.Errorf("%s: %+v, want %+v", name, p.got, p.want)
		}
	}
}

// The functions, the calls and the references of the graph have their rows too, and the place where the code is can be
// found from the place that a directive gives.
func TestDirectivesOfTheGraphAreLookedUpByTheGivenPlace(t *testing.T) {
	g := edgeProgram(t)
	for _, fn := range g.Funcs {
		if fn.ID != "p.main" {
			continue
		}
		give := func(p *ir.Pos) { p.Directive = ir.DirectivePos{File: "g.y", Line: p.Line + 100} }
		give(&fn.Pos)
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				give(&in.Pos)
			}
		}
	}
	path := filepath.Join(t.TempDir(), "g.db")
	if _, err := Write(path, &Input{Graph: g}); err != nil {
		t.Fatal(err)
	}
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for given, want := range map[int]string{101: "main.go:1:1", 102: "main.go:2:1", 106: "main.go:6:1"} {
		var file string
		var line, col int
		if err := d.db.QueryRow(`SELECT f.path, x.line, x.col FROM directives x JOIN files f ON f.id = x.file_id WHERE x.dir_file = 'g.y' AND x.dir_line = ?`, given).Scan(&file, &line, &col); err != nil {
			t.Fatalf("g.y:%d: %v", given, err)
		}
		if got := fmt.Sprintf("%s:%d:%d", file, line, col); got != want {
			t.Errorf("g.y:%d is %s, want %s", given, got, want)
		}
	}
}

func TestTwoGivenPlacesForOnePlaceAreRefused(t *testing.T) {
	a, b := directedAt(1), directedAt(1)
	b.Directive.Line++
	_, err := Write(filepath.Join(t.TempDir(), "g.db"), &Input{Graph: &sg.Program{}, Sites: []*sites.Site{{ID: "s1", Position: a}, {ID: "s2", Position: b}}})
	if err == nil || !strings.Contains(err.Error(), "two places") {
		t.Errorf("err = %v", err)
	}
}
