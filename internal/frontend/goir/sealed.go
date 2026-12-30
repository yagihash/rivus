package goir

import (
	"go/types"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/ir"
)

// unseenWriters collects the struct types whose fields may be written where no field_store is seen (ir.TypeInfo.Sealed): those
// that a value converted to an interface, to another type or to unsafe.Pointer can reach (reflection and unsafe write through
// these; reflection also makes what a function or an exported method it is given takes), and those in the signature of a function whose body is not scanned (one written in assembly, or a dependency's that
// is not converted: a generic one gets the program's types). It reads go/types, which tells what a named type is made of.
type unseenWriters struct {
	types map[types.Type]bool // walked
	// open are the names of the struct types reached
	open map[string]bool
	// bodies are the functions scanned that have a body (which releaseBody takes away afterwards), and used the functions that
	// the instructions name, told apart at the end.
	bodies map[*ssa.Function]bool
	used   map[*ssa.Function]bool
}

func newUnseenWriters() *unseenWriters {
	return &unseenWriters{types: map[types.Type]bool{}, open: map[string]bool{}, bodies: map[*ssa.Function]bool{}, used: map[*ssa.Function]bool{}}
}

// scan reads the instructions of a function before its body is released.
func (w *unseenWriters) scan(fn *ssa.Function) {
	if len(fn.Blocks) > 0 {
		w.bodies[fn] = true
	}
	var operands []*ssa.Value
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			operands = in.Operands(operands[:0])
			for _, op := range operands {
				if f, ok := (*op).(*ssa.Function); ok {
					w.used[f] = true
				}
			}
			switch in := in.(type) {
			case *ssa.MakeInterface:
				w.reach(in.X.Type())
			case *ssa.ChangeType:
				w.reach(in.X.Type())
				w.reach(in.Type())
			case *ssa.Convert:
				w.reach(in.X.Type())
				w.reach(in.Type())
			case *ssa.MultiConvert:
				w.reach(in.X.Type())
				w.reach(in.Type())
			case *ssa.SliceToArrayPointer:
				w.reach(in.X.Type())
			}
		}
	}
}

// signature reaches what a function takes, gives back and is instantiated with.
func (w *unseenWriters) signature(fn *ssa.Function) {
	if r := fn.Signature.Recv(); r != nil {
		w.reach(r.Type())
	}
	w.reach(fn.Signature)
	for _, t := range fn.TypeArgs() {
		w.reach(t)
	}
}

func (w *unseenWriters) reach(t types.Type) {
	if t == nil || w.types[t] {
		return
	}
	w.types[t] = true
	switch t := t.(type) {
	case *types.Alias:
		w.reach(types.Unalias(t))
	case *types.Named:
		if _, ok := t.Underlying().(*types.Struct); ok {
			w.open[typeString(t)] = true
		}
		w.reach(t.Underlying())
		for i := range t.NumMethods() {
			w.method(t.Method(i))
		}
	case *types.Interface:
		for i := range t.NumMethods() {
			w.method(t.Method(i))
		}
	case *types.Signature:
		for _, tuple := range []*types.Tuple{t.Params(), t.Results()} {
			for i := range tuple.Len() {
				w.reach(tuple.At(i).Type())
			}
		}
	case *types.Pointer:
		w.reach(t.Elem())
	case *types.Slice:
		w.reach(t.Elem())
	case *types.Array:
		w.reach(t.Elem())
	case *types.Chan:
		w.reach(t.Elem())
	case *types.Map:
		w.reach(t.Key())
		w.reach(t.Elem())
	case *types.Struct:
		for i := 0; i < t.NumFields(); i++ {
			w.reach(t.Field(i).Type())
		}
	}
}

// method reaches what a method takes and gives back, when reflection can call it: an exported one without a type parameter
// of its own (reflection does not offer those, and each of their results is a new type, so the walk would not end).
func (w *unseenWriters) method(m *types.Func) {
	if m.Exported() && m.Signature().TypeParams().Len() == 0 {
		w.reach(m.Type())
	}
}

// seal marks the types that nothing reached.
func (w *unseenWriters) seal(infos []ir.TypeInfo) {
	for fn := range w.used {
		if !w.bodies[fn] {
			w.signature(fn)
		}
	}
	for i := range infos {
		infos[i].Sealed = !w.open[string(infos[i].ID)]
	}
}
