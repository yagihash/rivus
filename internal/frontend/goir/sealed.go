package goir

import (
	"go/types"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/ir"
)

// unseenWriters collects the struct types whose fields may be written where no field_store is seen (ir.TypeInfo.Writes).
// Two things make them so. A value converted to another type or to unsafe.Pointer can reach them, or they are in the signature
// of a function whose body is not scanned (one written in assembly, or a dependency's that is not converted: a generic one gets
// the program's types). Or a value converted to an interface can reach them (reflection writes through these, and also makes
// what a function or an exported method it is given takes); of those, settable tells apart the types whose fields reflection
// can set. It reads go/types, which tells what a named type is made of.
type unseenWriters struct {
	converted reachSet // by a conversion, or a body that is not scanned
	boxed     reachSet // by a conversion to an interface
	settable  settableSet
	// unsafeReflect says that the program asks reflect for what writes through an unexported field.
	unsafeReflect bool
	// bodies are the functions scanned that have a body (which releaseBody takes away afterwards), and used the functions that
	// the instructions name, told apart at the end.
	bodies map[*ssa.Function]bool
	used   map[*ssa.Function]bool
}

// reachSet is the types that the values of some types can reach.
type reachSet struct {
	types map[types.Type]bool // walked
	// structs are the names of the struct types reached
	structs map[string]bool
}

func newReachSet() reachSet {
	return reachSet{types: map[types.Type]bool{}, structs: map[string]bool{}}
}

func newUnseenWriters() *unseenWriters {
	return &unseenWriters{converted: newReachSet(), boxed: newReachSet(), settable: newSettableSet(),
		bodies: map[*ssa.Function]bool{}, used: map[*ssa.Function]bool{}}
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
					w.unsafeReflect = w.unsafeReflect || writesUnexported(f) && !inReflect(fn)
				}
			}
			switch in := in.(type) {
			case *ssa.MakeInterface:
				w.boxed.reach(in.X.Type())
				w.settable.reach(in.X.Type(), false)
			case *ssa.ChangeType:
				w.converted.reach(in.X.Type())
				w.converted.reach(in.Type())
			case *ssa.Convert:
				w.converted.reach(in.X.Type())
				w.converted.reach(in.Type())
			case *ssa.MultiConvert:
				w.converted.reach(in.X.Type())
				w.converted.reach(in.Type())
			case *ssa.SliceToArrayPointer:
				w.converted.reach(in.X.Type())
			}
		}
	}
}

// signature reaches what a function takes, gives back and is instantiated with.
func (w *unseenWriters) signature(fn *ssa.Function) {
	if r := fn.Signature.Recv(); r != nil {
		w.converted.reach(r.Type())
	}
	w.converted.reach(fn.Signature)
	for _, t := range fn.TypeArgs() {
		w.converted.reach(t)
	}
}

// writesUnexported says whether the function of reflect gives a way to write what reflect itself does not set.
func writesUnexported(fn *ssa.Function) bool {
	o := fn.Object()
	return o != nil && o.Pkg() != nil && o.Pkg().Path() == "reflect" && (o.Name() == "NewAt" || o.Name() == "UnsafeAddr")
}

func inReflect(fn *ssa.Function) bool { return fn.Pkg != nil && fn.Pkg.Pkg.Path() == "reflect" }

func (w *reachSet) reach(t types.Type) {
	if t == nil || w.types[t] {
		return
	}
	w.types[t] = true
	switch t := t.(type) {
	case *types.Alias:
		w.reach(types.Unalias(t))
	case *types.Named:
		if _, ok := t.Underlying().(*types.Struct); ok {
			w.structs[typeString(t)] = true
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
func (w *reachSet) method(m *types.Func) {
	if m.Exported() && m.Signature().TypeParams().Len() == 0 {
		w.reach(m.Type())
	}
}

// seal says of each type where its fields may be written.
func (w *unseenWriters) seal(infos []ir.TypeInfo) {
	for fn := range w.used {
		if !w.bodies[fn] {
			w.signature(fn)
		}
	}
	for i := range infos {
		id := string(infos[i].ID)
		switch {
		case w.converted.structs[id]:
			infos[i].Writes = ir.WritesUnseen
		case !w.boxed.structs[id]:
			infos[i].Writes = ir.WritesSealed
		case w.settable.structs[id] || w.unsafeReflect:
			infos[i].Writes = ir.WritesUnseen
		default:
			infos[i].Writes = ir.WritesReadOnly
		}
	}
}
