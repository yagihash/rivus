package valuecalls

import (
	"fmt"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

func TestWithoutTypeArgs(t *testing.T) {
	for _, c := range []struct {
		in, want string
		had      bool
	}{
		{"pkg.F$1", "pkg.F$1", false},
		{"pkg.F[int]$1", "pkg.F$1", true},
		{"pkg.F[map[string][]int, T]$1", "pkg.F$1", true},
		{"(*pkg.T[int]).M$2", "(*pkg.T).M$2", true},
	} {
		got, had := withoutTypeArgs(c.in)
		if got != c.want || had != c.had {
			t.Errorf("withoutTypeArgs(%q) = %q, %v; want %q, %v", c.in, got, had, c.want, c.had)
		}
	}
}

// The body of a generic literal and its instance are one function: only the instance is counted (and reported) as found.
func TestDropFoundGenericBodies(t *testing.T) {
	pos := ir.Pos{File: "a.go", Line: 3, Col: 2}
	lit := func(id string) *ir.Func { return &ir.Func{ID: ir.FuncID(id), File: "a.go", Pos: pos} }
	r := &resolver{src: ir.MemSource(&ir.Program{Funcs: []*ir.Func{lit("pkg.F$1"), lit("pkg.F[int]$1"), lit("pkg.G")}})}
	found := map[ir.FuncID]*found{"pkg.F$1": {}, "pkg.F[int]$1": {}, "pkg.G": {}}
	r.dropFoundGenericBodies(found)
	if len(found) != 2 || found["pkg.F$1"] != nil {
		t.Fatalf("found = %v: want the instance and pkg.G only", found)
	}
}

// The number that is judged against `most` and reported as ValueFound is the one with the bodies of generic literals left out: a
// literal and its instance are one function. With the body counted, most+1 functions would be over the limit; without it they are
// `most`, and the call keeps its candidates. One more function is over, and it is reported as most+1.
func TestResolveJudgesTheCountWithoutGenericBodies(t *testing.T) {
	run := func(raw int) *ir.Callee {
		pos := ir.Pos{File: "a.go", Line: 3, Col: 2}
		lit := func(id string) *ir.Func {
			return &ir.Func{ID: ir.FuncID(id), File: "a.go", Pos: pos, Blocks: []ir.Block{{Term: ir.Term{Kind: ir.TermReturn}}}, Roots: []ir.BlockID{0}}
		}
		f := &ir.Func{
			ID:     "F",
			Params: []ir.Param{{Name: "g", Class: ir.ClassFunc}},
			Locals: []ir.Local{{Class: ir.ClassFunc}, {Class: ir.ClassStruct}},
			Blocks: []ir.Block{{
				Instrs: []ir.Instr{
					{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0},
					{Op: ir.OpCall, Dsts: []ir.LocalID{1}, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeValue}},
				},
				Term: ir.Term{Kind: ir.TermReturn},
			}},
			Roots: []ir.BlockID{0},
		}
		// raw functions are passed to F: the generic literal's body and its instance (one function), and raw-2 others
		ids := []string{"L$1", "L[int]$1"}
		funcs := []*ir.Func{lit("L$1"), lit("L[int]$1")}
		for i := 0; i < raw-2; i++ {
			id := fmt.Sprintf("H%d", i)
			ids = append(ids, id)
			funcs = append(funcs, &ir.Func{ID: ir.FuncID(id), Blocks: []ir.Block{{Term: ir.Term{Kind: ir.TermReturn}}}, Roots: []ir.BlockID{0}})
		}
		main := &ir.Func{ID: "main", Entry: true, Roots: []ir.BlockID{0}}
		blk := ir.Block{Term: ir.Term{Kind: ir.TermReturn}}
		for i, id := range ids {
			main.Locals = append(main.Locals, ir.Local{Class: ir.ClassFunc}, ir.Local{Class: ir.ClassStruct})
			blk.Instrs = append(blk.Instrs,
				ir.Instr{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{ir.LocalID(2 * i)}, Func: ir.FuncID(id)},
				ir.Instr{Op: ir.OpCall, Dsts: []ir.LocalID{ir.LocalID(2*i + 1)}, Args: []ir.LocalID{ir.LocalID(2 * i)}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: "F", Symbol: "F"}})
		}
		main.Blocks = []ir.Block{blk}
		Resolve(ir.MemSource(&ir.Program{Funcs: append([]*ir.Func{main, f}, funcs...)}))
		return f.Blocks[0].Instrs[1].Callee
	}
	if c := run(most + 1); c.ValueLimit != "" || len(c.ValueCands) != most {
		t.Errorf("most+1 raw (most without the body): limit = %q, %d candidates; want no limit and %d candidates", c.ValueLimit, len(c.ValueCands), most)
	}
	if c := run(most + 2); c.ValueLimit != ir.ValueCandidateLimit || c.ValueFound != most+1 {
		t.Errorf("most+2 raw (most+1 without the body): limit = %q, found = %d; want %q and %d", c.ValueLimit, c.ValueFound, ir.ValueCandidateLimit, most+1)
	}
}
