package goir

import (
	"fmt"
	"go/constant"
	"go/types"
	"sort"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
)

// The functions of the standard library call code of the program on what they are given: fmt calls Error, String,
// Format and GoString on its operands, errors.Is calls Is and Unwrap on the errors of a chain. The body of such
// a function is not read, so the call graph has no edge for the call it makes. This file is the table of what the
// functions of the standard library call (go-runs.yaml), and the work of reading which method, of which type, a
// call gives them: the result is Callee.Implicit (the functions that are called) and Callee.ImplicitUnknown (the
// call may call more than those: the type of an operand is not known, or a value that the operand holds may be
// printed through its own methods).
//
// Whether the function recovers the panic of the method it calls is told by ir.StdCallRecoversPanic (internal/ir/stdrecover.go).
//
// The table says what the function calls, not what a rule wants of it: a function that is not in it is not
// known to call anything on what it is given (graphdb leaves a mark at the call when a function value goes to
// a function without a body that the table does not name).

// stdKind is the way a function of the table calls what it is given.
type stdKind int

const (
	// stdFmt: the operands (the variadic `...any` parameter, at stdRule.operand) are printed: fmt calls their methods
	// by the rules of its verbs (fmtMethods).
	stdFmt stdKind = iota
	// stdChain: the error at stdRule.operand, and the errors that it wraps, are asked the methods in stdRule.methods.
	stdChain
	// stdMethods: the interface value at stdRule.operand is asked the methods in stdRule.methods (sort.Sort asks Len, Less and Swap).
	stdMethods
)

// stdRule is what one function of the standard library calls on its arguments.
type stdRule struct {
	kind stdKind
	// operand is the index of the argument that holds the operands (stdFmt: the slice of the variadic parameter) or
	// the error (stdChain).
	operand int
	// format is the index of the argument of the format string of a stdFmt function, or -1 for the ones that have none.
	format int
	// methods are the methods that a stdChain or stdMethods function asks.
	methods []string
}

// The rows are the `runs:` of go-runs.yaml (the built-in model): the table of the functions whose callee is told by
// the type of an operand (fmt, errors, sort.Sort), keyed by the symbol of the function (go/types FullName). The functions
// that call a function value they are given (sort.Search, strings.Map, ...) are the rows of calls of go-callbacks.yaml
// (stdFuncTable).
const runsRuleSet = "rivus/go/runs@1"

var (
	stdRulesOnce sync.Once
	stdRulesMap  map[string]stdRule
)

// stdRuleOf gives the shipped row of the function that has one.
func stdRuleOf(symbol string) (stdRule, bool) {
	r, ok := stdRuleTable()[symbol]
	return r, ok
}

// stdRuleTable is every row, read once from the built-in model.
func stdRuleTable() map[string]stdRule {
	stdRulesOnce.Do(func() {
		rows, err := loadStdRules()
		if err != nil {
			// without the table every edge of fmt and errors to the methods of the program is gone, and nothing says so
			panic("goir: the table of functions that call methods of their operands: " + err.Error())
		}
		stdRulesMap = rows
	})
	return stdRulesMap
}

// loadStdRules reads the rows of runs of the built-in model; it fails when the model does not load or has no rule set
// of runsRuleSet.
func loadStdRules() (map[string]stdRule, error) {
	sets, err := builtin.Only("go").Load()
	if err != nil {
		return nil, err
	}
	rows := map[string]stdRule{}
	found := false
	for _, rs := range sets {
		if rs.Name != runsRuleSet {
			continue
		}
		found = true
		for _, row := range rs.Runs {
			r := stdRule{format: -1, methods: row.Methods}
			var err error
			if r.operand, err = argIndex(row.At); err != nil {
				return nil, fmt.Errorf("%s: at: %w", row.Symbol, err)
			}
			if row.Format != "" {
				if r.format, err = argIndex(row.Format); err != nil {
					return nil, fmt.Errorf("%s: format: %w", row.Symbol, err)
				}
			}
			switch row.Runs {
			case model.RunsOperands:
				r.kind = stdFmt
			case model.RunsChain:
				r.kind = stdChain
			case model.RunsMethods:
				r.kind = stdMethods
			default:
				return nil, fmt.Errorf("%s: runs: %s is not one that the Go extractor reads", row.Symbol, row.Runs)
			}
			rows[row.Symbol] = r
		}
	}
	if !found {
		return nil, fmt.Errorf("no rule set %s in the built-in model", runsRuleSet)
	}
	return rows, nil
}

func argIndex(s string) (int, error) {
	n, ok := strings.CutPrefix(s, "arg")
	if !ok {
		return 0, fmt.Errorf("%q is not argN", s)
	}
	return strconv.Atoi(n)
}

// implicitCalls fills Callee.Implicit and ImplicitUnknown of the call of a function that the table names.
func (c *conv) implicitCalls(callee *ir.Callee, fn *ssa.Function, args []ssa.Value) {
	sym := gossa.Symbol(fn)
	r := &implicitResult{seen: map[ir.FuncID]bool{}}
	if idx, ok := c.std.calls[sym]; ok {
		// the positions of a row do not count the receiver; the arguments of the call do
		off := 0
		if fn.Signature.Recv() != nil {
			off = 1
		}
		for _, i := range idx {
			// a row of the user's may name an argument that the function does not have: the others still hold
			if i+off >= len(args) {
				continue
			}
			ids, ok := funcValues(args[i+off], 0)
			if !ok {
				r.unknown = true
			}
			for _, id := range ids {
				r.add(id)
			}
		}
	} else {
		rule, ok := c.std.runs[sym]
		if !ok || rule.operand >= len(args) {
			return
		}
		switch rule.kind {
		case stdFmt:
			r.fmtCall(rule, args)
		case stdChain:
			r.chainCall(rule, args[rule.operand])
		case stdMethods:
			r.methodsCall(rule, args[rule.operand])
		}
		callee.ImplicitOperand = rule.operand
	}
	if len(r.ids) > 0 {
		sort.Slice(r.ids, func(i, j int) bool { return r.ids[i] < r.ids[j] })
		callee.Implicit = r.ids
	}
	callee.ImplicitUnknown = r.unknown
}

type implicitResult struct {
	ids     []ir.FuncID
	seen    map[ir.FuncID]bool
	unknown bool
}

func (r *implicitResult) add(id ir.FuncID) {
	if !r.seen[id] {
		r.seen[id] = true
		r.ids = append(r.ids, id)
	}
}

// method adds the method name of the type t, when t has it with the signature that the standard library asks for;
// it says whether t has it. A method that comes from an interface (an interface embedded in a struct) is not a
// function: which one is called is not known.
func (r *implicitResult) method(t types.Type, name string) bool {
	sel := types.NewMethodSet(t).Lookup(nil, name)
	if sel == nil {
		return false
	}
	f, ok := sel.Obj().(*types.Func)
	if !ok {
		return false
	}
	sig, ok := f.Type().(*types.Signature)
	if !ok || !askedSignature(name, sig) {
		return false
	}
	if recv := sig.Recv(); recv == nil || types.IsInterface(recv.Type()) {
		r.unknown = true
		return true
	}
	if n := namedOf(sig.Recv().Type()); n != nil && n.TypeArgs().Len() > 0 {
		r.unknown = true // the ID of an instance of a generic type is not the name of the method
		return true
	}
	r.add(ir.FuncID(f.FullName()))
	return true
}

func namedOf(t types.Type) *types.Named {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	n, _ := types.Unalias(t).(*types.Named)
	return n
}

// askedSignature says whether sig is the signature of the method that the standard library asks for by name
// (Error() string, Format(fmt.State, rune), Is(error) bool, ...).
func askedSignature(name string, sig *types.Signature) bool {
	p, rs := sig.Params(), sig.Results()
	isString := func(t types.Type) bool { b, ok := t.(*types.Basic); return ok && b.Kind() == types.String }
	isBool := func(t types.Type) bool { b, ok := t.(*types.Basic); return ok && b.Kind() == types.Bool }
	switch name {
	case "Error", "String", "GoString":
		return p.Len() == 0 && rs.Len() == 1 && isString(rs.At(0).Type())
	case "Format":
		return p.Len() == 2 && rs.Len() == 0
	case "Is", "As":
		return p.Len() == 1 && rs.Len() == 1 && isBool(rs.At(0).Type())
	case "Unwrap":
		return p.Len() == 0 && rs.Len() == 1
	case "Len":
		return p.Len() == 0 && rs.Len() == 1
	case "Less":
		return p.Len() == 2 && rs.Len() == 1 && isBool(rs.At(0).Type())
	case "Swap":
		return p.Len() == 2 && rs.Len() == 0
	}
	return false
}

// fmtCall adds what fmt calls on the operands: Format when the type has it (for every verb); else, with a verb
// that prints a string (%v %s %x %X %q), Error, or String when there is no Error; GoString with %#v (which calls neither of the two). The format string tells
// which verbs there are, when it is a constant.
func (r *implicitResult) fmtCall(rule stdRule, args []ssa.Value) {
	stringVerb, goVerb, anyVerb := true, true, true
	if rule.format >= 0 {
		stringVerb, goVerb, anyVerb = false, false, false
		if rule.format >= len(args) {
			return
		}
		if k, ok := args[rule.format].(*ssa.Const); ok && k.Value != nil && k.Value.Kind() == constant.String {
			stringVerb, goVerb, anyVerb = verbsOf(constant.StringVal(k.Value))
		} else {
			stringVerb, goVerb, anyVerb = true, true, true
		}
	}
	ts, ok := variadicTypes(args[rule.operand], 0)
	if !ok {
		r.unknown = true
		return
	}
	for _, t := range ts {
		r.fmtOperand(t, stringVerb, goVerb, anyVerb)
	}
}

func (r *implicitResult) fmtOperand(t types.Type, stringVerb, goVerb, anyVerb bool) {
	// fmt calls Format for every verb but %T and %p (which print the type and the address, and call no method)
	if !anyVerb {
		return
	}
	if r.method(t, "Format") {
		return
	}
	found := false
	if goVerb && r.method(t, "GoString") {
		found = true
	}
	if stringVerb {
		if r.method(t, "Error") || r.method(t, "String") {
			found = true
		}
	}
	if found {
		return
	}
	if mayPrintInner(t, 0, map[types.Type]bool{}) {
		r.unknown = true
	}
}

// mayPrintInner says whether fmt may call a method of a value that t holds (a field, an element, what a pointer points
// to) when it prints it, or whether this is not known (an interface). fmt does it for the values that are
// reachable by a field or an element, to a depth; past the depth it is taken to be so.
func mayPrintInner(t types.Type, depth int, seen map[types.Type]bool) bool {
	if depth > 4 {
		return true
	}
	if seen[t] {
		return false
	}
	seen[t] = true
	inner := func(e types.Type) bool {
		if types.IsInterface(e) {
			return true
		}
		for _, m := range []string{"Format", "GoString", "Error", "String"} {
			if types.NewMethodSet(e).Lookup(nil, m) != nil || types.NewMethodSet(types.NewPointer(e)).Lookup(nil, m) != nil {
				return true
			}
		}
		return mayPrintInner(e, depth+1, seen)
	}
	switch u := t.Underlying().(type) {
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if inner(u.Field(i).Type()) {
				return true
			}
		}
	case *types.Pointer:
		return inner(u.Elem())
	case *types.Slice:
		return inner(u.Elem())
	case *types.Array:
		return inner(u.Elem())
	case *types.Map:
		return inner(u.Key()) || inner(u.Elem())
	case *types.Interface:
		return true
	}
	return false
}

// verbsOf reads the verbs of a format string and says whether one of them prints a string
// with the methods (v s x X q, and w of Errorf), whether one is %#v, and whether there is a verb that calls Format
// (every verb but %T, %p and %%).
func verbsOf(s string) (stringVerb, goVerb, anyVerb bool) {
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			continue
		}
		i++
		sharp := false
		for i < len(s) && strings.IndexByte("+-# 0123456789.*[]", s[i]) >= 0 {
			if s[i] == '#' {
				sharp = true
			}
			i++
		}
		if i >= len(s) {
			break
		}
		if s[i] != 'T' && s[i] != 'p' && s[i] != '%' {
			anyVerb = true
		}
		switch s[i] {
		case 'v':
			if sharp {
				goVerb = true // %#v calls GoString, and neither Error nor String
			} else {
				stringVerb = true
			}
		case 's', 'x', 'X', 'q', 'w':
			stringVerb = true
		}
	}
	return stringVerb, goVerb, anyVerb
}

// chainCall adds the methods that the function asks of the error and of what it wraps. When an error has Unwrap,
// the chain goes on into what it returns, which is not known.
func (r *implicitResult) chainCall(rule stdRule, arg ssa.Value) {
	ts, ok := dynTypes(arg, 0)
	if !ok {
		r.unknown = true
		return
	}
	for _, t := range ts {
		for _, m := range rule.methods {
			if r.method(t, m) && m == "Unwrap" {
				r.unknown = true
			}
		}
	}
}

// variadicTypes gives the types that the elements of a variadic `...any` argument hold.
func variadicTypes(v ssa.Value, depth int) (ts []types.Type, ok bool) {
	switch v := v.(type) {
	case *ssa.Const:
		return nil, true // no operands: a nil slice
	case *ssa.Slice:
		alloc, isAlloc := v.X.(*ssa.Alloc)
		if !isAlloc {
			return nil, false
		}
		for _, ref := range *alloc.Referrers() {
			switch ref := ref.(type) {
			case *ssa.Slice, *ssa.DebugRef:
			case *ssa.IndexAddr:
				for _, rr := range *ref.Referrers() {
					st, isStore := rr.(*ssa.Store)
					if !isStore || st.Addr != ssa.Value(ref) {
						if _, dbg := rr.(*ssa.DebugRef); dbg {
							continue
						}
						return nil, false
					}
					et, eok := dynTypes(st.Val, depth+1)
					if !eok {
						return nil, false
					}
					ts = append(ts, et...)
				}
			default:
				return nil, false
			}
		}
		return ts, true
	}
	return nil, false
}

// dynTypes gives the types that a value of an interface type may hold: the type that was made into the interface
// (the operand of the conversion), through the copies of the value in a local variable. ok is false when the type
// is not known.
func dynTypes(v ssa.Value, depth int) (ts []types.Type, ok bool) {
	if depth > 6 {
		return nil, false
	}
	switch v := v.(type) {
	case *ssa.MakeInterface:
		return []types.Type{v.X.Type()}, true
	case *ssa.ChangeInterface:
		return dynTypes(v.X, depth+1)
	case *ssa.Const:
		if v.IsNil() {
			return nil, true
		}
	case *ssa.TypeAssert:
		if !v.CommaOk && !types.IsInterface(v.AssertedType) {
			return []types.Type{v.AssertedType}, true
		}
	case *ssa.Phi:
		for _, e := range v.Edges {
			et, eok := dynTypes(e, depth+1)
			if !eok {
				return nil, false
			}
			ts = append(ts, et...)
		}
		return ts, true
	case *ssa.UnOp:
		if alloc, isAlloc := v.X.(*ssa.Alloc); isAlloc && v.Op.String() == "*" {
			return allocTypes(alloc, depth+1)
		}
	}
	if t := v.Type(); !types.IsInterface(t) {
		if _, isTuple := t.(*types.Tuple); !isTuple {
			return []types.Type{t}, true
		}
	}
	return nil, false
}

// allocTypes gives the types that the values stored in a local variable have, when nothing but loads and stores
// reach the variable (its address is not taken).
func allocTypes(a *ssa.Alloc, depth int) (ts []types.Type, ok bool) {
	for _, ref := range *a.Referrers() {
		switch ref := ref.(type) {
		case *ssa.Store:
			if ref.Addr != ssa.Value(a) {
				return nil, false
			}
			et, eok := dynTypes(ref.Val, depth+1)
			if !eok {
				return nil, false
			}
			ts = append(ts, et...)
		case *ssa.UnOp, *ssa.DebugRef:
		default:
			return nil, false
		}
	}
	return ts, true
}

// methodsCall adds the methods that the function asks of the value of an interface type.
func (r *implicitResult) methodsCall(rule stdRule, arg ssa.Value) {
	ts, ok := dynTypes(arg, 0)
	if !ok {
		r.unknown = true
		return
	}
	for _, t := range ts {
		for _, m := range rule.methods {
			r.method(t, m)
		}
	}
}

// funcValues gives the functions that a function value may be: a function literal or a declared function, through the copies of the
// value in a local variable. ok is false when it is not known (a parameter, a field, a method value).
func funcValues(v ssa.Value, depth int) (ids []ir.FuncID, ok bool) {
	if depth > 6 {
		return nil, false
	}
	switch v := v.(type) {
	case *ssa.Function:
		return []ir.FuncID{ir.FuncID(gossa.FuncID(v))}, true
	case *ssa.MakeClosure:
		if fn, isFn := v.Fn.(*ssa.Function); isFn && fn.Synthetic == "" {
			return []ir.FuncID{ir.FuncID(gossa.FuncID(fn))}, true
		}
	case *ssa.ChangeType:
		return funcValues(v.X, depth+1)
	case *ssa.Phi:
		for _, e := range v.Edges {
			ei, eok := funcValues(e, depth+1)
			if !eok {
				return nil, false
			}
			ids = append(ids, ei...)
		}
		return ids, true
	case *ssa.UnOp:
		if alloc, isAlloc := v.X.(*ssa.Alloc); isAlloc && v.Op.String() == "*" {
			for _, ref := range *alloc.Referrers() {
				switch ref := ref.(type) {
				case *ssa.Store:
					if ref.Addr != ssa.Value(alloc) {
						return nil, false
					}
					ei, eok := funcValues(ref.Val, depth+1)
					if !eok {
						return nil, false
					}
					ids = append(ids, ei...)
				case *ssa.UnOp, *ssa.DebugRef:
				default:
					return nil, false
				}
			}
			return ids, true
		}
	}
	return nil, false
}
