package taint

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// The places of a variadic slice are read by the flows of `varargN` (varargSlots) and by the conditions on the type of a
// variadic argument (sites.VarargPlaces): the same call gets the same answer from both.
func TestVarargPlacesAgreeWithTheFlows(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/varargtype/...")
	g, err := sg.Build(ir.MemSource(prog.ir))
	if err != nil {
		t.Fatal(err)
	}
	known, unknown := 0, 0
	for _, fn := range g.Funcs {
		if !strings.HasSuffix(string(fn.IR.ID), "varargtype.shapes") {
			continue
		}
		s := &state{fn: fn}
		var body *ir.Func
		ir.Walk(ir.MemSource(prog.ir), func(_ ir.Ref, f *ir.Func) {
			if f.ID == fn.IR.ID {
				body = f
			}
		})
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpCall {
					continue
				}
				args := in.CallArgs()
				if len(args) == 0 {
					continue
				}
				v := args[len(args)-1]
				if v == nil || !strings.HasPrefix(string(v.Type), "[]") {
					continue
				}
				var want []int
				wantOK := true
				if v.Kind != sg.KConst {
					var slots map[int][]*sg.Value
					slots, wantOK = s.varargSlots(v)
					want = slices.Sorted(maps.Keys(slots))
				}
				irArgs := body.Blocks[in.IRBlock].Instrs[in.IRIndex].Args
				got, ok := sites.VarargPlaces(body, in.IRBlock, in.IRIndex, len(irArgs)-1)
				if ok != wantOK || ok && !slices.Equal(got, want) {
					t.Errorf("line %d: the conditions read %v (%t), the flows %v (%t)", in.Pos.Line, got, ok, want, wantOK)
				}
				if ok {
					known++
				} else {
					unknown++
				}
			}
		}
	}
	if known < 5 || unknown < 3 {
		t.Fatalf("the shapes gave %d known and %d unknown slices: the case does not reach both", known, unknown)
	}
}
