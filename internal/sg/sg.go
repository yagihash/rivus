// Package sg is the SSA graph the analyses run on: the neutral IR of every
// function, with its variables turned into values by internal/irssa. It is
// where the language neutral core meets the engine: a node is a value or an
// instruction, with pointers for identity, operands resolved to the values
// that define them, and blocks with predecessors and dominators.
//
// What does not appear in it: constants and parameters are values but not
// instructions; the loads and stores of promoted variables are gone (their
// values are the values stored); the copies that lower a source language's φ
// are gone (the φ takes the copied values).
package sg

import (
	"sync"

	"github.com/yagihash/rivus/internal/ir"
)

// Op is what an instruction does. It is an IR op, or one of the following.
type Op = ir.Op

const (
	OpPhi    Op = "phi"
	OpJump   Op = "jump"
	OpBranch Op = "branch"
	// OpReturn, OpThrow, OpJump, OpBranch and OpUnreachable are a block's terminator: build.go appends exactly one, as the
	// last instruction of the block, so a return is always the last instruction of its block (computeCtorKeepsThis in
	// internal/taint/dartobject.go reads only the last instruction of each block for it).
	OpReturn      Op = "return"
	OpThrow       Op = "throw"
	OpUnreachable Op = "unreachable"
)

// ValueKind says what a Value is.
type ValueKind uint8

const (
	// KResult is a result of an instruction (Instr, Index).
	KResult ValueKind = iota
	// KPhi is the result of a φ instruction.
	KPhi
	// KParam is a declared parameter (the receiver first).
	KParam
	// KFreeVar is a value a closure captured.
	KFreeVar
	// KConst is a constant (Const), or the zero value of a variable.
	KConst
	// KFunc is a function used as a value (Fn, FuncID).
	KFunc
	// KGlobal is the address of a package variable (Name).
	KGlobal
	// KUndef is nothing: no definition reaches.
	KUndef
)

// Value is a thing that has a value: an operand names one.
type Value struct {
	Kind  ValueKind
	Name  string
	Type  ir.TypeID
	Class ir.TypeClass
	// Instr and Index: the instruction that wrote a result, and which of its
	// results (KResult), or the φ instruction (KPhi).
	Instr *Instr
	Index int
	// Func is the function the value lives in (nil for a global or a
	// function value).
	Func *Func
	// Const is the literal of a KConst (nil for a zero value).
	Const *ir.Const
	// FuncID and Fn are the function of a KFunc; Fn is nil if the function
	// has no body in the program.
	FuncID ir.FuncID
	Fn     *Func
	// Param is the position of a KParam or a KFreeVar (free variables count
	// after the parameters).
	Param int
	// Pos is where the value is made, when known.
	Pos ir.Pos
}

// IsPointerLike reports whether the value refers to storage: its location
// is what it points to, not the value itself.
func (v *Value) IsPointerLike() bool { return PointerLike(v.Class) }

// PointerLike is the class test of the engine.
func PointerLike(c ir.TypeClass) bool {
	return c == ir.ClassPointer || c == ir.ClassContainer
}

// Instr is an instruction or a terminator.
type Instr struct {
	Op    Op
	Block *Block
	// Index is the position in Block.Instrs.
	Index int
	Dsts  []*Value
	Args  []*Value
	// IR is what the analysis reads of the IR instruction (nil for a φ and a
	// terminator). It is a copy of the few fields: the instruction itself is
	// not kept, so that the IR of the program can be dropped.
	IR *InstrInfo
	// IRBlock and IRIndex are where it is in the IR (-1 for a φ).
	IRBlock, IRIndex int
	Pos              ir.Pos
	// AddrPos is the position of the folded address computation.
	AddrPos ir.Pos

	// For a call:
	Callee *ir.Callee
	// ArgNames are the names of the named parameters that the operands are for (ir.Instr.ArgNames), for Dart.
	ArgNames []string
	// HeldArg is the argument of a model (k+1 for argk) that is already an element of the receiver (ir.Instr.HeldArg), for Dart.
	HeldArg int
	// Elems is ir.Instr.Elems.
	Elems ir.Elems
	// ListenerIDs are the functions that a call of StreamController.add calls, as the listeners of a controller that is read to
	// be sync (SetAddListeners, after the analysis). The listen has no call edge: it registers the callback.
	ListenerIDs []ir.FuncID
	// ListenerUnordered: the add may call more than ListenerIDs (SetAddListeners)
	ListenerUnordered bool
	// Static is the function a static call, or a call of a closure made
	// right there, reaches; StaticID is its ID even when it has no body.
	Static   *Func
	StaticID ir.FuncID
	// Bindings are the values the closure made right there captured.
	Bindings []*Value
	// Candidates are the functions a dynamic call may reach (the IDs, and the
	// functions that have a body).
	Candidates   []ir.FuncID
	CandidateFns []*Func
	// FoundCallees are the functions that the taint analysis followed a call of a function value to that are not
	// Candidates (SetCallMoreCallees), for the graph's "implicit_callee_unknown" line.
	FoundCallees []ir.FuncID
	// CandidateBindings are the values a candidate closure captured, when the
	// candidate was found from the closure being made (a call of a function
	// value).
	CandidateBindings map[*Func][]*Value

	// For a make_closure that captures values: Escapes is true when the closure value is used in
	// any way but being called, here, in this function (given as an argument, stored, returned,
	// captured by another closure: the places that call it are not seen from here). C-7.
	Escapes bool
	// AssumedCallee is the closure that the analysis applied where it is made (SetAssumedCall); empty when it did not.
	AssumedCallee ir.FuncID
	// AppliedBy are the calls that apply the closure that this make_closure makes (SetAppliedBy), sorted by position.
	AppliedBy []*Instr
}

// Recv is the receiver of a call, or nil.
func (in *Instr) Recv() *Value {
	if in.Callee == nil {
		return nil
	}
	switch {
	case in.Callee.Kind == ir.CalleeDynamic, in.Callee.Kind == ir.CalleeStatic && in.Callee.Recv:
		if len(in.Args) > 0 {
			return in.Args[0]
		}
	}
	return nil
}

// CallArgs are the arguments of a call, the receiver excluded.
func (in *Instr) CallArgs() []*Value {
	if in.Callee == nil {
		return nil
	}
	switch {
	case in.Callee.Kind == ir.CalleeDynamic, in.Callee.Kind == ir.CalleeValue, in.Callee.Kind == ir.CalleeStatic && in.Callee.Recv:
		if len(in.Args) > 0 {
			return in.Args[1:]
		}
		return nil
	}
	return in.Args
}

// Block is a basic block.
type Block struct {
	Func  *Func
	Index int
	// Instrs starts with the φ instructions and ends with the terminator.
	Instrs []*Instr
	Preds  []*Block
	Succs  []*Block
	// Idom is the immediate dominator (nil for a root).
	Idom *Block
	// Edges are the edges out of the block with their kinds (in step with
	// Succs).
	Edges []ir.Edge
	// Suspends is ir.Term.Suspends of the block.
	Suspends bool
}

// Dominates reports whether every path from a root to o passes through b
// (a block dominates itself).
func (b *Block) Dominates(o *Block) bool {
	for x := o; x != nil; x = x.Idom {
		if x == b {
			return true
		}
	}
	return false
}

// Terminator is the last instruction.
func (b *Block) Terminator() *Instr {
	if len(b.Instrs) == 0 {
		return nil
	}
	return b.Instrs[len(b.Instrs)-1]
}

// InstrInfo is the part of an IR instruction that the analysis reads.
type InstrInfo struct {
	Operator string
	Field    string
	Global   string
	Path     []ir.Step
	Func     ir.FuncID
	View     bool
	Folded   bool
	Keyed    bool
	// CharRead is the attribute of the same name of the instruction (ir.Instr.CharRead).
	CharRead bool
	// Elem is the Index of an alloc (1: a map that only the instructions of its function touch), an index_load, an index_store (k+1 for the fixed element k, 0 for any) and a View copy (1: it starts at
	// the first element of its source): see ir.Instr.Index.
	Elem int
	Go   bool
	// Defer is the flag of the call of the same name (ir.Instr.Defer): the call is made when the function returns.
	Defer bool
	// Await is the flag of the call of the same name (ir.Instr.Await): what follows it runs once what it waits for is done.
	Await bool
	// Env is the type of an alloc of a closure's environment (Rust: "{closure@file:l:c: l:c}"),
	// empty for every other instruction. A closure that captured values is made as this alloc, not
	// as a make_closure; Program.EnvClosures says which function it runs.
	Env string
	// Generated is true for the alloc of what a Dart generator yields into (the extractor names its type "generated").
	Generated bool
	// Reason is what an unsupported instruction says an extractor could not express.
	Reason string
	// Uncalled is the number of accessors that a read or a write of a field does not call (ir.Instr.Uncalled).
	Uncalled int
	// NotNil is true for the global_load of a Dart variable whose constant value is known (ir.Instr.Const).
	NotNil bool
}

// Func is a function of the program.
type Func struct {
	ID string
	// IR is the function without its blocks and locals (they are in Blocks).
	IR     *ir.Func
	Prog   *Program
	Symbol string
	// Recv is true when Params[0] is the receiver.
	Recv     bool
	Dep      bool
	Exported bool
	Entry    bool
	Init     bool // the initializer of a variable: an entry, but not where a program starts
	Pos      ir.Pos
	Params   []*Value
	// ParamDefaults are the constants of the parameters that have one a call leaves out (ir.Instr.Const of the param); nil
	// when none has.
	ParamDefaults map[int]*ir.Const
	FreeVars      []*Value
	Blocks        []*Block
	// ParamBranches are the branches that constants and parameters decide: the arms that cannot run when a caller gives
	// constants for those parameters are left out of the analysis made with them (LiveBlocks).
	ParamBranches []ir.ParamBranch
}

// Program is the set of functions.
type Program struct {
	IR      *ir.Program
	Funcs   []*Func
	ByID    map[string]*Func
	Globals map[string]*Value
	// GlobalPos is where each package variable is declared.
	GlobalPos map[string]ir.Pos
	// GlobalType is the type of each package variable that the program declares, by name.
	GlobalType map[string]ir.TypeID
	// HasExceptions is true when the IR has an exception edge: the language
	// has exceptions in its control flow (Dart), and the values that are
	// thrown are followed. (Go panics and Rust panics are not.)
	HasExceptions bool
	// EnvClosures is, for each alloc of a closure's environment (Rust), the function the closure
	// runs: the one at the place where the type of the environment says the closure is written.
	EnvClosures map[*Instr]*Func
	// HasEnv is true when the program has an alloc of a closure's environment (Rust): the language
	// whose closures hold what they capture in the fields of an environment, and a mutable capture
	// as a pointer to the variable (ENV-PTR).
	HasEnv bool

	infos map[infoKey]*InstrInfo // the InstrInfo of the build, shared by the equal ones; nil after it

	globalMu sync.Mutex // Global makes a value the first time it is asked for
}

// Global is the value that stands for a package variable.
func (p *Program) Global(name string) *Value {
	p.globalMu.Lock()
	defer p.globalMu.Unlock()
	if g, ok := p.Globals[name]; ok {
		return g
	}
	// the address of a variable: a pointer, so that a copy of it is the same pointer
	g := &Value{Kind: KGlobal, Name: name, Class: ir.ClassPointer, Pos: p.GlobalPos[name]}
	p.Globals[name] = g
	return g
}

// Less is a fixed order of values, for places that must not depend on the
// order of a map: by the function, the kind, the name, and where the value is
// defined.
func (v *Value) Less(o *Value) bool {
	fid := func(x *Value) string {
		if x.Func != nil {
			return x.Func.ID
		}
		return ""
	}
	if a, b := fid(v), fid(o); a != b {
		return a < b
	}
	if v.Kind != o.Kind {
		return v.Kind < o.Kind
	}
	if v.Name != o.Name {
		return v.Name < o.Name
	}
	if v.Param != o.Param {
		return v.Param < o.Param
	}
	site := func(x *Value) (int, int, int) {
		if x.Instr != nil {
			return x.Instr.IRBlock, x.Instr.IRIndex, x.Index
		}
		return -1, -1, x.Index
	}
	ab, ai, ad := site(v)
	bb, bi, bd := site(o)
	if ab != bb {
		return ab < bb
	}
	if ai != bi {
		return ai < bi
	}
	return ad < bd
}

// Reachable is the set of functions the program can reach from where it
// starts: the entry points (main, the initialisation of the packages), or, for
// a program that has none (a library), the exported functions of the code that
// was read. The edges are the calls, the candidates of the calls through
// interfaces and function values, and the functions named as values. It is nil
// when nothing says where the program starts.
func (p *Program) Reachable() map[*Func]bool {
	return p.reach(nil)
}

// FrameworkCallbacks are the methods of the code that was read that a framework calls: they
// override (or implement) a method that a supertype declares and that no function of the code
// being analysed has (State.initState, StatelessWidget.build of a Flutter app: the framework
// is a dependency that is not read, or read and not followed to every call). The criterion is
// a fact of the code (ir.Func.Overrides, from the declarations of the supertypes), not a name.
func (p *Program) FrameworkCallbacks() []*Func {
	own := map[string]bool{} // the symbols that the code being analysed declares
	for _, f := range p.Funcs {
		if !f.Dep && f.Symbol != "" {
			own[f.Symbol] = true
		}
	}
	var out []*Func
	for _, f := range p.Funcs {
		if f.Dep || f.IR == nil {
			continue
		}
		for _, s := range f.IR.Overrides {
			if !own[s] {
				out = append(out, f)
				break
			}
		}
	}
	return out
}

// ReachableWithCallbacks is Reachable with the framework callbacks (FrameworkCallbacks) as
// entry points too, and what they reach. It is a superset of Reachable, and nil when
// Reachable is (nothing says where the program starts).
func (p *Program) ReachableWithCallbacks() map[*Func]bool {
	return p.reach(p.FrameworkCallbacks())
}

func (p *Program) reach(extra []*Func) map[*Func]bool {
	var work []*Func
	reach := map[*Func]bool{}
	add := func(f *Func) {
		if f != nil && !reach[f] {
			reach[f] = true
			work = append(work, f)
		}
	}
	starts := false
	for _, f := range p.Funcs {
		if f.Entry {
			add(f)
			// the initializer of a variable runs when the variable is read: it does not say
			// that the program is one that starts somewhere (a library has them too)
			if !f.Init {
				starts = true
			}
		}
	}
	if !starts {
		for _, f := range p.Funcs {
			if f.Exported && !f.Dep {
				add(f)
			}
		}
	}
	if len(work) == 0 {
		return nil
	}
	for _, f := range extra {
		add(f)
	}
	for len(work) > 0 {
		f := work[len(work)-1]
		work = work[:len(work)-1]
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				add(in.Static)
				for _, c := range in.CandidateFns {
					add(c)
				}
				// the methods that the standard library calls on what the call gives it (fmt calls String)
				if in.Callee != nil {
					for _, id := range in.Callee.Implicit {
						add(p.ByID[string(id)])
					}
				}
				// a closure that captured values, made as the alloc of its environment (Rust)
				add(p.EnvClosures[in])
				// A closure that captured a value is made here, and the function it runs is
				// reached (the same rule as a reference of kind closure in the graph). One that
				// captured nothing is a function value (KFunc), and is an argument below.
				if in.Op == ir.OpMakeClosure && in.IR != nil && in.IR.Func != "" {
					add(p.ByID[string(in.IR.Func)])
				}
				for _, a := range in.Args {
					add(a.FuncValue())
				}
			}
		}
	}
	return reach
}

// FuncValue is the function that a value is when it is a function named as a value: a KFunc, or
// one that was copied, or converted to another function type, on the way (Rust: a function item
// made a function pointer is a convert of it). Nil when it is not exactly one known function.
func (v *Value) FuncValue() *Func {
	if k := v.FuncRef(); k != nil {
		return k.Fn
	}
	return nil
}

// FuncRef is the KFunc value that a value is (see FuncValue), or nil. Its FuncID is the function
// even when the function has no body (Fn is nil).
func (v *Value) FuncRef() *Value {
	for i := 0; i < 8 && v != nil; i++ {
		if v.Kind == KFunc {
			return v
		}
		if v.Kind != KResult || v.Instr == nil || v.Instr.IR == nil || len(v.Instr.Args) != 1 {
			return nil
		}
		in := v.Instr
		switch {
		case in.Op == ir.OpCopy && !in.IR.View:
		case in.Op == ir.OpConvert && len(in.Dsts) == 1 && in.Dsts[0].Class == ir.ClassFunc && in.Args[0].Class == ir.ClassFunc:
		default:
			return nil
		}
		v = in.Args[0]
	}
	return nil
}
