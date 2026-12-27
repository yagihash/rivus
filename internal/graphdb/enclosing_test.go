package graphdb

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The functions whose end is not known are the answer only where no function with an end can be: the ends are given here
// by hand, with functions that have none where extractors make them (at the top of a file, at the name of a method).
func TestEnclosingFunc(t *testing.T) {
	t.Parallel()
	at := func(line, col int) ir.Pos {
		if line == 0 {
			return ir.Pos{}
		}
		return ir.Pos{File: "a.go", Line: line, Col: col, Offset: line*1000 + col}
	}
	p := &ir.Program{}
	for _, f := range []struct {
		id                         string
		line, col, endLine, endCol int
	}{
		{"made", 1, 1, 0, 0},
		{"outer", 10, 1, 30, 2},
		{"bound", 10, 6, 0, 0},
		{"closure", 12, 7, 14, 3},
		{"after", 40, 1, 42, 2},
		{"late", 50, 1, 0, 0},
		{"first", 60, 1, 60, 10},
		{"second", 60, 12, 60, 20},
		{"wide", 70, 1, 72, 2},
		{"nested", 71, 4, 71, 9},
	} {
		p.Funcs = append(p.Funcs, &ir.Func{ID: ir.FuncID(f.id), Symbol: f.id, Pos: at(f.line, f.col), End: at(f.endLine, f.endCol),
			Roots: []ir.BlockID{0}, Blocks: []ir.Block{{Term: ir.Term{Kind: ir.TermReturn}}}})
	}
	g, err := sg.Build(ir.MemSource(p))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "g.db")
	if _, err := Write(path, &Input{Graph: g, Meta: Meta{RivusVersion: "t", CreatedAt: time.Now(), SourceHash: "h", Dir: "/proj"}}); err != nil {
		t.Fatal(err)
	}
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, c := range []struct {
		line int
		want string
	}{
		{1, "made"}, // only a function with no end can be meant
		{5, "made"},
		{10, "outer"}, // not the one that stands at its name
		{11, "outer"},
		{13, "closure"},
		{14, "closure"},
		{15, "outer"}, // after the closure
		{30, "outer"},
		{31, ""}, // "made" and "bound" begin before functions that have ended
		{35, ""},
		{41, "after"},
		{45, ""},
		{55, "late"},   // begins after every end before it
		{60, "second"}, // two on a line: the one that begins last
		{61, ""},       // "late" begins before "first" and "second" end
		{71, "nested"},
		{72, "wide"},
		{99, ""},
	} {
		f, err := d.EnclosingFunc("a.go", c.line)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if f != nil {
			got = f.FID
		}
		if got != c.want {
			t.Errorf("line %d: %q, want %q", c.line, got, c.want)
		}
	}
	// all the functions that have code on the line: the innermost alone where it has the whole line
	for _, c := range []struct {
		line int
		want []string
	}{
		{11, []string{"outer"}},
		{12, []string{"outer", "closure"}}, // the line where it begins
		{13, []string{"closure"}},
		{14, []string{"outer", "closure"}},
		{31, nil},
		{55, []string{"late"}},
		{60, []string{"first", "second"}},
		{70, []string{"wide"}},
		{71, []string{"wide", "nested"}},
	} {
		fs, err := d.FuncsOnLine("a.go", c.line)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range fs {
			got = append(got, f.FID)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("line %d: on it %q, want %q", c.line, got, c.want)
		}
	}
	if f, err := d.EnclosingFunc("b.go", 11); err != nil || f != nil {
		t.Errorf("a file that the graph does not have: %+v %v", f, err)
	}
}
