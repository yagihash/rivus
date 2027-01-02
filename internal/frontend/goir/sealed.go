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
// what a function or an exported method it is given takes); of those, reflected tells apart the types that reflection can
// change. A body that is not scanned is taken to write what an interface gives it only as reflect does: one that uses unsafe
// on it is not seen. A program that goes past reflect itself, in its own code or in a dependency that is read (one that takes
// an interface apart with unsafe), gives up every type that an interface holds. It reads go/types, which tells what a named
// type is made of.
type unseenWriters struct {
	converted reachSet // by a conversion, or a body that is not scanned
	boxed     reachSet // by a conversion to an interface
	// reflected is the part of boxed that reflection reaches without passing an unexported field. It can change a copy of all
	// that it can read there, and put it back, return it or call a method on it (it refuses all of that with what it read
	// through an unexported field; an embedded field gives its exported ones).
	reflected reachSet
	// The data of the converted pointers, for the elements of slices that a write can reach through them (boxed.go):
	// boxedData of those converted to an interface, reflectedData the part of it that reflected would take (the one that
	// counts unless pastReflect), and unsafeData of those converted to unsafe.Pointer.
	boxedData, reflectedData, unsafeData reachSet
	// pastReflect says that the program can write what an interface holds where reflect itself does not set: it asks reflect
	// for what writes through an unexported field, or takes an interface apart with unsafe. What the standard library does
	// inside itself (inStdlib) is not the program doing so: sync.Map reads the interfaces it holds with unsafe.
	pastReflect bool
	inStdlib    func(*ssa.Function) bool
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
	// exportedOnly leaves out what is behind an unexported field that is not embedded
	exportedOnly bool
	// written walks what code that imports the package can name as it is declared, and not what reflection can do: it also
	// takes generic methods and the constraints of type parameters, and walks a generic type once, as declared, with its
	// type arguments (the instances of a generic method have no end).
	written bool
	// dataOnly leaves out the methods; elems and pointees are then the names of the elements of the slices and arrays and of
	// what the pointers reached point to
	dataOnly        bool
	elems, pointees map[string]bool
}

func newReachSet() reachSet {
	return reachSet{types: map[types.Type]bool{}, structs: map[string]bool{}}
}

func newUnseenWriters(inStdlib func(*ssa.Function) bool) *unseenWriters {
	w := &unseenWriters{inStdlib: inStdlib, converted: newReachSet(), boxed: newReachSet(), reflected: newReachSet(),
		boxedData: newDataSet(), reflectedData: newDataSet(), unsafeData: newDataSet(), bodies: map[*ssa.Function]bool{}, used: map[*ssa.Function]bool{}}
	w.reflected.exportedOnly = true
	w.reflectedData.exportedOnly = true
	return w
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
					w.pastReflect = w.pastReflect || writesUnexported(f) && !w.inStdlib(fn)
				}
			}
			switch in := in.(type) {
			case *ssa.MakeInterface:
				w.boxed.reach(in.X.Type())
				w.reflected.reach(in.X.Type())
				w.box(in.X, &w.boxedData, &w.reflectedData)
			case *ssa.ChangeType:
				w.converted.reach(in.X.Type())
				w.converted.reach(in.Type())
			case *ssa.Convert:
				w.pastReflect = w.pastReflect || takesInterfaceApart(in) && !w.inStdlib(fn)
				w.converted.reach(in.X.Type())
				w.converted.reach(in.Type())
				if types.Identical(in.Type().Underlying(), types.Typ[types.UnsafePointer]) {
					w.box(in.X, &w.unsafeData)
				}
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

// takesInterfaceApart says whether the conversion makes an unsafe.Pointer of a pointer to what holds an interface: through
// it the data that the interface holds is written without naming its type.
func takesInterfaceApart(in *ssa.Convert) bool {
	p, ok := in.X.Type().Underlying().(*types.Pointer)
	return ok && types.Identical(in.Type().Underlying(), types.Typ[types.UnsafePointer]) && holdsInterface(p.Elem())
}

// holdsInterface says whether a value of the type has an interface in its own memory (not behind a reference).
func holdsInterface(t types.Type) bool {
	switch t := t.Underlying().(type) {
	case *types.Interface:
		return true
	case *types.Array:
		return holdsInterface(t.Elem())
	case *types.Struct:
		for i := range t.NumFields() {
			if holdsInterface(t.Field(i).Type()) {
				return true
			}
		}
	}
	return false
}

// writesUnexported says whether the function of reflect gives the address of what reflect itself may not set.
func writesUnexported(fn *ssa.Function) bool {
	o := fn.Object()
	if o == nil || o.Pkg() == nil || o.Pkg().Path() != "reflect" {
		return false
	}
	switch o.Name() {
	case "NewAt", "UnsafeAddr", "UnsafePointer", "Pointer", "InterfaceData":
		return true
	}
	return false
}

func (w *reachSet) reach(t types.Type) {
	if t == nil || w.types[t] {
		return
	}
	w.types[t] = true
	switch t := t.(type) {
	case *types.Alias:
		w.reach(types.Unalias(t))
	case *types.Named:
		if w.written && t.TypeArgs().Len() > 0 {
			for i := range t.TypeArgs().Len() {
				w.reach(t.TypeArgs().At(i))
			}
			w.reach(t.Origin())
			return
		}
		if _, ok := t.Underlying().(*types.Struct); ok {
			w.structs[typeString(t)] = true
		}
		w.constraints(t.TypeParams())
		w.reach(t.Underlying())
		for i := 0; !w.dataOnly && i < t.NumMethods(); i++ {
			w.method(t.Method(i))
		}
	case *types.Interface:
		for i := 0; !w.dataOnly && i < t.NumMethods(); i++ {
			w.method(t.Method(i))
		}
		for i := 0; w.written && i < t.NumEmbeddeds(); i++ {
			w.reach(t.EmbeddedType(i))
		}
	case *types.Union:
		for i := range t.Len() {
			w.reach(t.Term(i).Type())
		}
	case *types.TypeParam:
		if w.written {
			w.reach(t.Constraint())
		}
	case *types.Signature:
		w.constraints(t.TypeParams())
		for _, tuple := range []*types.Tuple{t.Params(), t.Results()} {
			for i := range tuple.Len() {
				w.reach(tuple.At(i).Type())
			}
		}
	case *types.Pointer:
		w.note(w.pointees, t.Elem())
		w.reach(t.Elem())
	case *types.Slice:
		w.note(w.elems, t.Elem())
		w.reach(t.Elem())
	case *types.Array:
		w.note(w.elems, t.Elem())
		w.reach(t.Elem())
	case *types.Chan:
		w.reach(t.Elem())
	case *types.Map:
		w.reach(t.Key())
		w.reach(t.Elem())
	case *types.Struct:
		for i := 0; i < t.NumFields(); i++ {
			if f := t.Field(i); !w.exportedOnly || f.Exported() || f.Embedded() {
				w.reach(f.Type())
			}
		}
	}
}

// constraints reaches what the type parameters are constrained by, also of one that nothing names: a type of the code
// that imports may satisfy it, and is handed what its methods take. Only on a walk of what is written.
func (w *reachSet) constraints(params *types.TypeParamList) {
	for i := 0; w.written && i < params.Len(); i++ {
		w.reach(params.At(i))
	}
}

// note keeps the name of t in the set, where the set is kept.
func (w *reachSet) note(set map[string]bool, t types.Type) {
	if set != nil {
		set[typeString(t)] = true
	}
}

// reflectCalls says whether reflection can call the method: an exported one without a type parameter of its own (reflection
// does not offer those, and each of their results is a new type, so a walk would not end).
func reflectCalls(m *types.Func) bool {
	return m.Exported() && m.Signature().TypeParams().Len() == 0
}

// method reaches what a method that reflection can call takes and gives back.
func (w *reachSet) method(m *types.Func) {
	if reflectCalls(m) || w.written && m.Exported() {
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
		case w.reflected.structs[id] || w.pastReflect:
			infos[i].Writes = ir.WritesUnseen
		default:
			infos[i].Writes = ir.WritesReadOnly
		}
	}
}
