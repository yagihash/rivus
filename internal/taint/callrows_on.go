package taint

import (
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A row of calls with on calls a method, by name, of an operand of the call: the accept of a visitor, a validator that
// asks its argument for its value. The method is that of the type of the operand, so the candidates are those of a call
// of the method on the operand. A name that no method of the code under analysis has is not called, and is said
// (CallsOnUnresolvedPrefix); it is never matched by the types of the parameters or by calling every method.

// CallsOnUnresolvedPrefix starts the detail of the unresolved_callee note of a row of calls with on whose method was not
// found: the summary counts the notes by it (summary.calls_on_unresolved).
const CallsOnUnresolvedPrefix = "calls_on_unresolved:"

// onTargets are what a row with on calls at one call.
type onTargets struct {
	// recv is what the methods are given as their receiver.
	recv *sg.Value
	fns  []*sg.Func
	// missing are the method names that no function was found for.
	missing []string
	// several says that one name has more than one function.
	several bool
}

func (e *Engine) onTargets(ci *sg.Instr, sym string, row model.CallRow, recv *sg.Value, args []*sg.Value) onTargets {
	var t onTargets
	names := e.onMethodNames(ci, sym, row)
	sel, err := model.ParseSelector(row.On)
	if err != nil {
		return t
	}
	v := pick(recv, args, sel)
	if v == nil {
		t.missing = names
		return t
	}
	operand, typ, concrete := concreteOperand(v)
	t.recv = operand
	for _, name := range names {
		var found []*sg.Func
		switch {
		case strings.Contains(typ, "#"):
			found = e.classMethods(typ, name)
		default:
			own := e.implMethods(typ)
			for _, fn := range own {
				if strings.HasSuffix(fn.ID, ")."+name) {
					found = append(found, fn)
				}
			}
			// a value that is not a pointer does not have the methods of a pointer receiver
			if !strings.HasPrefix(typ, "*") {
				found = slices.DeleteFunc(found, func(fn *sg.Func) bool { return strings.HasPrefix(string(fn.Params[0].Type), "*") })
			}
			// a method with a value receiver is there twice, once as the wrapper that takes a pointer: the one of the
			// operand's own type is what the call runs
			if i := slices.IndexFunc(found, func(fn *sg.Func) bool { return fn.ID == "("+typ+")."+name }); i >= 0 {
				found = found[i : i+1]
			}
			// a type with no method at all here is an interface (or is not the code under analysis): which type the value
			// has is not seen, unless it was converted from one
			if len(own) == 0 && !concrete {
				for _, id := range row.OnImpls[name] {
					if fn := e.prog.ByID[id]; fn != nil && !fn.Dep {
						found = append(found, fn)
					}
				}
			}
		}
		if len(found) == 0 {
			t.missing = append(t.missing, name)
			continue
		}
		t.several = t.several || len(found) > 1
		t.fns = append(t.fns, found...)
	}
	return t
}

// OnCalls tells what the analysis calls on what a call gives it (the rows of calls with on, and a function with no body
// and no model), for a caller outside the analysis: the call graph has an edge to the functions that the analysis calls.
type OnCalls struct{ eng Engine }

// NewOnCalls answers for the functions of prog under the rules.
func NewOnCalls(prog *sg.Program, rules *model.Rules) *OnCalls {
	return &OnCalls{Engine{prog: prog, rules: rules}}
}

// NoModel are the functions that the analysis takes a call of a function with no body and no model to call: the
// function values it is given (noModelGiven). all is false when a function is given that is not told which one it is.
func (o *OnCalls) NoModel(in *sg.Instr) (ids []ir.FuncID, all bool) {
	given, untold := o.eng.noModelGiven(in)
	for _, g := range given {
		for _, id := range g.ids {
			ids = append(ids, ir.FuncID(id))
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids), !untold
}

// Callees are the functions that the row (with on) calls at the call. all is false when the name of a method of the row
// was not found.
func (o *OnCalls) Callees(in *sg.Instr, row model.CallRow) (ids []ir.FuncID, all bool) {
	t := o.eng.onTargets(in, in.Callee.Symbol, row, in.Recv(), in.CallArgs())
	for _, fn := range t.fns {
		ids = append(ids, ir.FuncID(fn.ID))
	}
	return ids, len(t.missing) == 0
}

// concreteOperand follows the conversions of v to an interface (Go) to the value that was converted: its type, and
// whether it is known to be the type the value has.
func concreteOperand(v *sg.Value) (*sg.Value, string, bool) {
	for i := 0; i < 8 && v.Kind == sg.KResult && v.Instr != nil && len(v.Instr.Args) == 1; i++ {
		in := v.Instr
		if in.Op == ir.OpConvert && in.IR != nil && in.IR.Operator == "make_interface" {
			return in.Args[0], string(in.Args[0].Type), true
		}
		if in.Op != ir.OpCopy && (in.Op != ir.OpConvert || in.IR == nil || in.IR.Operator != "change_interface") {
			break
		}
		v = in.Args[0]
	}
	return v, string(v.Type), false
}

// classMethods are the methods named name that a value of the class typ (Dart) may run: those of the class and of its
// subtypes, or what they get from their supertypes. Only the code under analysis is called.
func (e *Engine) classMethods(typ, name string) []*sg.Func {
	if e.prog.IR == nil {
		return nil
	}
	e.loadTypes()
	seen := map[*sg.Func]bool{}
	var out []*sg.Func
	add := func(class string) bool {
		fn := e.prog.ByID[class+"."+name]
		if fn == nil {
			return false
		}
		if !fn.Dep && !seen[fn] {
			seen[fn] = true
			out = append(out, fn)
		}
		return true
	}
	// the class and its subtypes, each with what it gets from above: the order in which Dart resolves a superclass,
	// mixins and interfaces is not in the types, so every supertype line is followed up to the first class that has
	// the method, and all that are found are called
	queue := []string{typ}
	visited := map[string]bool{}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if visited[c] {
			continue
		}
		visited[c] = true
		queue = append(queue, e.subtypes[c]...)
	}
	queue = slices.Sorted(maps.Keys(visited))
	clear(visited)
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if visited[c] {
			continue
		}
		visited[c] = true
		if ti := e.typeInfo[c]; !add(c) && ti != nil {
			for _, sup := range ti.Supers {
				queue = append(queue, string(sup))
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// onMethodNames are the method names of the row at the call: the one written, or with {Self}, one for each class whose
// method the call may run (the candidates of the call; without them, the class that the symbol names).
func (e *Engine) onMethodNames(ci *sg.Instr, sym string, row model.CallRow) []string {
	if !strings.Contains(row.Method, model.SelfPlaceholder) {
		return []string{row.Method}
	}
	var ids []string
	for _, id := range ci.Callee.Candidates {
		ids = append(ids, string(id))
	}
	if ci.Callee.Kind == ir.CalleeStatic {
		ids = append(ids, string(ci.Callee.Func))
	}
	classes := func(ids []string) []string {
		var out []string
		for _, id := range ids {
			if c := classOfMethod(id); c != "" {
				out = append(out, strings.ReplaceAll(row.Method, model.SelfPlaceholder, strings.TrimSuffix(c, row.SelfStripSuffix)))
			}
		}
		slices.Sort(out)
		return slices.Compact(out)
	}
	if names := classes(ids); len(names) > 0 {
		return names
	}
	if names := classes([]string{sym}); len(names) > 0 {
		return names
	}
	return []string{row.Method}
}

// classOfMethod is the name of the class (Go: the type) of a method: `T` of `(*pkg/path.T).M` and of `lib#T.m`, or ""
// for what is not a method.
func classOfMethod(id string) string {
	var class string
	if rest, ok := strings.CutPrefix(id, "("); ok {
		end := strings.LastIndex(rest, ").")
		if end < 0 {
			return ""
		}
		class = rest[:end]
		if i := strings.Index(class, "["); i >= 0 {
			class = class[:i]
		}
		class = class[strings.LastIndexAny(class, "./*")+1:]
	} else if _, member, ok := strings.Cut(id, "#"); ok {
		if i := strings.LastIndex(member, "."); i >= 0 {
			class = member[:i]
		}
	}
	return class
}

// applyOnRow applies one row of calls with on at the call.
func (s *state) applyOnRow(cc *callCtx, row model.CallRow) {
	t := s.eng.onTargets(cc.in, cc.sym, row, cc.recv, cc.args)
	if len(t.missing) > 0 && !s.inDep() {
		s.newNote(cc.in, KindUnresolvedCallee, CallsOnUnresolvedPrefix+" "+cc.sym+" calls "+strings.Join(t.missing, ", ")+
			" of its operand "+row.On+", and no method of that name was found in the code under analysis: it is not called", cc.sym)
	}
	if len(t.fns) == 0 {
		return
	}
	var notes []*Uncertainty
	if t.several {
		d := s.newNote(cc.in, KindDynamicDispatch, cc.sym+" calls "+row.Method+" of its operand "+row.On+", which has several implementations", cc.sym)
		for _, fn := range t.fns {
			d.Candidates = append(d.Candidates, fn.ID)
		}
		sort.Strings(d.Candidates)
		notes = append(notes, d)
	}
	with := []*sg.Value{t.recv}
	for _, x := range row.With {
		var v *sg.Value
		if sel, err := model.ParseSelector(x); err == nil {
			v = pick(cc.recv, cc.args, sel)
		}
		if v == nil {
			v = &sg.Value{Kind: sg.KUndef}
		}
		with = append(with, v)
	}
	for _, fn := range t.fns {
		args := make([]*sg.Value, len(fn.Params))
		var boxed uint64
		for k := range args {
			if k < len(with) {
				args[k] = with[k]
			} else {
				args[k] = &sg.Value{Kind: sg.KUndef}
			}
			// an interface value that is not seen converted here, given where the method takes a pointer
			if k < 64 && args[k].Kind != sg.KUndef && !pointerLike(args[k]) && pointerLike(fn.Params[k]) {
				boxed |= 1 << k
			}
		}
		s.applySummary(&callCtx{in: cc.in, args: args, roots: cc.roots, sym: cc.sym, boxed: boxed}, fn, nil, notes, nil)
	}
}
