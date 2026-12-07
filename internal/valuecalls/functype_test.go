package valuecalls

import (
	"reflect"
	"sort"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// funcTypeProgram: main passes the functions A and B to callIt, which calls its parameter; the value that callIt calls
// has the static type `typ` (Callee.FuncType, empty for none).
func funcTypeProgram(typ string, types []ir.FuncType) *ir.Program {
	main := &ir.Func{
		ID:     "main",
		Locals: []ir.Local{{Class: ir.ClassFunc}, {Class: ir.ClassFunc}, {Class: ir.ClassStruct}, {Class: ir.ClassStruct}},
		Blocks: []ir.Block{{
			Instrs: []ir.Instr{
				{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{0}, Func: "A"},
				{Op: ir.OpMakeClosure, Dsts: []ir.LocalID{1}, Func: "B"},
				{Op: ir.OpCall, Dsts: []ir.LocalID{2}, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: "callIt", Symbol: "callIt"}},
				{Op: ir.OpCall, Dsts: []ir.LocalID{3}, Args: []ir.LocalID{1}, Callee: &ir.Callee{Kind: ir.CalleeStatic, Func: "callIt", Symbol: "callIt"}},
			},
			Term: ir.Term{Kind: ir.TermReturn},
		}},
		Roots: []ir.BlockID{0},
		Entry: true,
	}
	callIt := &ir.Func{
		ID:     "callIt",
		Params: []ir.Param{{Name: "f", Class: ir.ClassFunc}},
		Locals: []ir.Local{{Class: ir.ClassFunc}, {Class: ir.ClassStruct}},
		Blocks: []ir.Block{{
			Instrs: []ir.Instr{
				{Op: ir.OpParam, Dsts: []ir.LocalID{0}, Index: 0},
				{Op: ir.OpCall, Dsts: []ir.LocalID{1}, Args: []ir.LocalID{0}, Callee: &ir.Callee{Kind: ir.CalleeValue, FuncType: typ}},
			},
			Term: ir.Term{Kind: ir.TermReturn},
		}},
		Roots: []ir.BlockID{0},
	}
	return &ir.Program{Funcs: []*ir.Func{main, callIt, fnLeaf("A"), fnLeaf("B")}, FuncTypes: types}
}

func funcTypeCands(t *testing.T, prog *ir.Program) []string {
	t.Helper()
	Resolve(ir.MemSource(prog))
	var ids []string
	for _, c := range prog.Funcs[1].Blocks[0].Instrs[1].Callee.ValueCands {
		ids = append(ids, string(c.ID))
	}
	sort.Strings(ids)
	return ids
}

func TestFuncTypeLeavesOutWhatIsNotASubtype(t *testing.T) {
	bNotT := []ir.FuncType{{ID: "String Function(String)", Funcs: []ir.FuncID{"B"}, NotSubtypeOf: []string{"int Function(int)"}}}
	both := []ir.FuncType{{ID: "x", Funcs: []ir.FuncID{"A", "B"}, NotSubtypeOf: []string{"int Function(int)"}}}
	for _, tc := range []struct {
		name  string
		typ   string
		types []ir.FuncType
		want  []string
	}{
		{"the type of B is not a subtype of the called value's", "int Function(int)", bNotT, []string{"A"}},
		{"the call says no type", "", bNotT, []string{"A", "B"}},
		{"another type", "void Function()", bNotT, []string{"A", "B"}},
		{"no record", "int Function(int)", nil, []string{"A", "B"}},
		// nothing that was found fits: the value comes from what was not seen, and what was found stays
		{"none would be left", "int Function(int)", both, []string{"A", "B"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := funcTypeCands(t, funcTypeProgram(tc.typ, tc.types)); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("candidates: got %v, want %v", got, tc.want)
			}
		})
	}
}
