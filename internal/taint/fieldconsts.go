package taint

import (
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A branch on `a.f == b.g` where each side is a field that only ever holds constants of the program (the topic of an event, the
// topic of a subscription) is decided without knowing which object it reads: when the two sets of constants have nothing
// in common, the condition is never true. A flow that goes through the branch with a guard that says "true" does not happen
// (Guard, callInfo.feasible).
//
// The set of constants of a field is the union of what every store to it writes. A value is a constant of the set when it is
// a literal, a φ of such values, a copy, a read of another such field, or a parameter whose every call site is seen and passes
// such a value (parameterSet). Anything else (a call's result, an element of a list, a parameter that a caller we do not
// see may fill) is not known, and then so is the field: "not known" always keeps the flow.
// It is on for Dart only: its constructors store the fields they declare, so the stores seen are the stores there are.
// The field must be written by every constructor of its class (fieldSet): a field a constructor leaves out holds the default null.

// maxConstDepth bounds the chain of parameters and fields followed to a literal.
const maxConstDepth = 6

// constSet is the set of constants a value may be (top: any value).
type constSet struct {
	top bool
	m   map[string]struct{}
}

var constTop = constSet{top: true}

func constOf(c *ir.Const) constSet {
	if c == nil || c.Truncated {
		return constTop
	}
	switch c.Kind {
	case ir.ConstString, ir.ConstInt, ir.ConstBool:
		return constSet{m: map[string]struct{}{string(c.Kind) + ":" + c.Value: {}}}
	case ir.ConstNil:
		return constSet{m: map[string]struct{}{"nil": {}}}
	}
	return constTop
}

func (a constSet) union(b constSet) constSet {
	if a.top || b.top {
		return constTop
	}
	m := make(map[string]struct{}, len(a.m)+len(b.m))
	for k := range a.m {
		m[k] = struct{}{}
	}
	for k := range b.m {
		m[k] = struct{}{}
	}
	return constSet{m: m}
}

// disjoint is true when the two sets are known and have no constant in common.
func (a constSet) disjoint(b constSet) bool {
	if a.top || b.top {
		return false
	}
	for k := range a.m {
		if _, ok := b.m[k]; ok {
			return false
		}
	}
	return true
}

// single is the constant of a set of one.
func (a constSet) single() (string, bool) {
	if a.top || len(a.m) != 1 {
		return "", false
	}
	for k := range a.m {
		return k, true
	}
	return "", false
}

type fieldKey struct{ typ, field string }

// fieldConsts is what the program says of the constants its fields and parameters hold. It is built once, when the first
// guard is asked about.
type fieldConsts struct {
	prog *sg.Program
	on   bool
	// stores are the values that every store of a field writes, and allocs the functions that make an object of a type.
	stores map[fieldKey][]*sg.Value
	allocs map[string][]*sg.Func
	// storers are the functions that store a field
	storers map[fieldKey][]*sg.Func
	// poisoned are the names of the fields that something writes through an address: the stores are not all seen.
	poisoned map[string]bool
	// callers are the calls whose arguments are the parameters of a function, and external the functions that code we do not see
	// may call, or that a function value reaches.
	callers  map[*sg.Func][]*sg.Instr
	external map[*sg.Func]bool
	related  map[string][]string

	// mu holds the memos below: a result that is asked for while its own chain is open is not known, and must not be seen by
	// another goroutine as the answer
	mu     sync.Mutex
	fields map[fieldKey]memo
	params map[constParamKey]memo
	cuts   int // how many times a chain was cut (it came back to itself, or was too long)
	// verdicts is the answer for each condition (condVerdict).
	verdicts sync.Map // *sg.Value -> verdict
	// envVerdicts is the answer for a condition under the arguments of a call (under mu): the same guard is met with the
	// same arguments again and again, and each answer walks the chain of the fields.
	envVerdicts map[envVerdictKey]verdict
}

// envVerdictKey is a condition and the arguments a call gives the function it is in. The arguments are values of the graph,
// told apart by address.
type envVerdictKey struct {
	cond *sg.Value
	fn   *sg.Func
	n    int
	argv [maxEnvArgs]*sg.Value
}

// maxEnvArgs is how many arguments a cached answer tells apart; a call with more is answered each time.
const maxEnvArgs = 8

// memo is a set that was worked out, or the place of one that is being worked out.
type memo struct {
	set  constSet
	open bool
}

type constParamKey struct {
	fn  *sg.Func
	idx int
}

type verdict uint8

const (
	verdictUnknown verdict = iota
	verdictFalse
	verdictTrue
)

func newFieldConsts(p *sg.Program) *fieldConsts {
	c := &fieldConsts{
		prog: p, stores: map[fieldKey][]*sg.Value{}, storers: map[fieldKey][]*sg.Func{}, allocs: map[string][]*sg.Func{}, poisoned: map[string]bool{},
		callers: map[*sg.Func][]*sg.Instr{}, external: map[*sg.Func]bool{},
		fields: map[fieldKey]memo{}, params: map[constParamKey]memo{},
	}
	for _, f := range p.Funcs {
		if ir.LangOf(ir.FuncID(f.ID)) == ir.LangDart {
			c.on = true
			break
		}
	}
	if !c.on {
		return c
	}
	starts := false
	for _, f := range p.Funcs {
		if f.Entry {
			c.external[f] = true
			starts = starts || !f.Init
		}
	}
	for _, f := range p.Funcs {
		if (!starts && f.Exported && !f.Dep) || f.Entry {
			c.external[f] = true
		}
	}
	for _, f := range p.FrameworkCallbacks() {
		c.external[f] = true
	}
	for _, f := range p.Funcs {
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				c.scan(f, in)
			}
		}
	}
	c.related = relatedTypes(p.IR)
	// a method of a class that implements or extends a type of the SDK may be called by the SDK (Sink.add, Comparable.compareTo,
	// Iterator.moveNext) with what no call we see passes
	sdk := sdkSubtypes(p.IR)
	for _, f := range p.Funcs {
		if f.IR != nil && f.IR.Recv && len(f.IR.Params) > 0 && sdk[string(f.IR.Params[0].Type)] {
			c.external[f] = true
		}
	}
	// a store through a receiver that is not a class of the program (dynamic: the extractor writes `x.f = v` of a dynamic x as a store
	// of the type dynamic) may write the field of any class: the name is not known
	for k := range c.stores {
		if !c.known(k.typ) {
			c.poisoned[k.field] = true
		}
	}
	return c
}

// known says whether the type is a class of the program: one that has objects made, or whose supertypes are told.
func (c *fieldConsts) known(typ string) bool {
	if _, ok := c.related[typ]; ok {
		return true
	}
	return len(c.allocs[typ]) > 0
}

func (c *fieldConsts) scan(f *sg.Func, in *sg.Instr) {
	for _, a := range in.Args {
		// a function used as a value is called by code that passes it whatever it likes
		if a != nil && a.Kind == sg.KFunc && a.Fn != nil {
			c.external[a.Fn] = true
		}
	}
	switch in.Op {
	case ir.OpFieldStore:
		if in.IR != nil && len(in.Args) == 2 {
			k := fieldKey{string(in.Args[0].Type), in.IR.Field}
			c.stores[k] = append(c.stores[k], in.Args[1])
			c.storers[k] = append(c.storers[k], f)
		}
	case ir.OpAlloc:
		if len(in.Dsts) == 1 {
			t := string(in.Dsts[0].Type)
			if n := len(c.allocs[t]); n == 0 || c.allocs[t][n-1] != f {
				c.allocs[t] = append(c.allocs[t], f)
			}
		}
	case ir.OpAddrOf:
		if in.IR != nil {
			for _, st := range in.IR.Path {
				if st.Kind == ir.StepField {
					c.poisoned[st.Field] = true
				}
			}
		}
	case ir.OpMakeClosure:
		if in.IR != nil {
			if g := c.prog.ByID[string(in.IR.Func)]; g != nil {
				c.external[g] = true
			}
		}
	case ir.OpCall:
		if in.Static != nil {
			c.callers[in.Static] = append(c.callers[in.Static], in)
		}
		if in.Callee != nil && in.Callee.Kind == ir.CalleeValue {
			for _, g := range in.CandidateFns {
				c.external[g] = true
			}
			return
		}
		for _, g := range in.CandidateFns {
			c.callers[g] = append(c.callers[g], in)
		}
	}
}

// reach is start and every type that the edges lead to, directly or not.
func reach(start string, next map[string][]string) map[string]bool {
	seen := map[string]bool{start: true}
	stack := []string{start}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, y := range next[x] {
			if !seen[y] {
				seen[y] = true
				stack = append(stack, y)
			}
		}
	}
	return seen
}

// superSubEdges are the supertypes and the subtypes each type of the program has, one step away.
func superSubEdges(p *ir.Program) (sup, sub map[string][]string) {
	sup, sub = map[string][]string{}, map[string][]string{}
	for _, t := range p.Types {
		for _, s := range t.Supers {
			sup[string(t.ID)] = append(sup[string(t.ID)], string(s))
			sub[string(s)] = append(sub[string(s)], string(t.ID))
		}
	}
	return sup, sub
}

// sdkSubtypes are the types that have a type of the SDK among the supertypes they extend, implement or mix in, directly or not.
// The extractor does not list `Object` (every class's, and it says nothing) among the supertypes, so nothing is left out here.
// This walks upward, which ir.Program.IsSubtype (downward from one super) cannot do without asking once per SDK type.
func sdkSubtypes(p *ir.Program) map[string]bool {
	sup, _ := superSubEdges(p)
	out := map[string]bool{}
	for _, t := range p.Types {
		id := string(t.ID)
		for x := range reach(id, sup) {
			if x != id && strings.HasPrefix(x, "dart:") {
				out[id] = true
				break
			}
		}
	}
	return out
}

// relatedTypes maps a type to itself, what it is a subtype of and what is a subtype of it: an object of a class may
// be of a subclass, and the field it reads may be declared (and stored) by the superclass.
func relatedTypes(p *ir.Program) map[string][]string {
	sup, sub := superSubEdges(p)
	out := map[string][]string{}
	for _, t := range p.Types {
		id := string(t.ID)
		seen := reach(id, sup)
		for x := range reach(id, sub) {
			seen[x] = true
		}
		for x := range seen {
			out[id] = append(out[id], x)
		}
	}
	return out
}

// valueSet is the set of constants a value may be.
func (c *fieldConsts) valueSet(v *sg.Value, depth int, env *callEnv) constSet {
	if v == nil {
		return constTop
	}
	if depth > maxConstDepth {
		c.cuts++
		return constTop
	}
	switch v.Kind {
	case sg.KConst:
		return constOf(v.Const)
	case sg.KParam:
		if v.Func == nil {
			return constTop
		}
		return c.parameterSet(v.Func, v.Param, depth+1)
	case sg.KPhi:
		if v.Instr == nil {
			return constTop
		}
		out := constSet{m: map[string]struct{}{}}
		for _, a := range v.Instr.Args {
			out = out.union(c.valueSet(a, depth+1, env))
			if out.top {
				return out
			}
		}
		return out
	case sg.KResult:
		in := v.Instr
		if in == nil {
			return constTop
		}
		switch in.Op {
		case ir.OpCopy:
			if len(in.Args) == 1 {
				return c.valueSet(in.Args[0], depth+1, env)
			}
		case ir.OpFieldLoad:
			if in.IR != nil && len(in.Args) == 1 && c.known(string(in.Args[0].Type)) {
				// a parameter of the function the guard is in, and the call gives it an object made right there
				if b := in.Args[0]; env != nil && b.Kind == sg.KParam && b.Func == env.fn && b.Param < len(env.argv) {
					if set := c.madeFieldSet(env.argv[b.Param], string(b.Type), in.IR.Field, depth+1); !set.top {
						return set
					}
				}
				return c.fieldSet(string(in.Args[0].Type), in.IR.Field, depth+1)
			}
		}
	}
	return constTop
}

// parameterSet is the set of what the calls of fn pass for its parameter idx.
func (c *fieldConsts) parameterSet(fn *sg.Func, idx, depth int) constSet {
	k := constParamKey{fn, idx}
	if s, ok := c.params[k]; ok {
		if s.open {
			c.cuts++
		}
		return s.set
	}
	c.params[k] = memo{set: constTop, open: true} // a chain that comes back to it is not known
	before := c.cuts
	s := c.parameterSetUncached(fn, idx, depth)
	if c.cuts == before {
		c.params[k] = memo{set: s}
	} else {
		delete(c.params, k) // it depended on where the chain was cut: not an answer of its own
	}
	return s
}

func (c *fieldConsts) parameterSetUncached(fn *sg.Func, idx, depth int) constSet {
	calls := c.callers[fn]
	if c.external[fn] || len(calls) == 0 || idx < 0 || idx >= len(fn.Params) {
		return constTop
	}
	out := constSet{m: map[string]struct{}{}}
	for _, in := range calls {
		if len(in.Args) != len(fn.Params) {
			return constTop
		}
		v := c.valueSet(in.Args[idx], depth, nil)
		if _, isNil := v.m["nil"]; isNil {
			return constTop // an argument that a call leaves out reads as nil here, and the parameter takes its default
		}
		out = out.union(v)
		if out.top {
			return out
		}
	}
	return out
}

// fieldSet is the set of constants the field of an object of the type may hold.
func (c *fieldConsts) fieldSet(typ, field string, depth int) constSet {
	k := fieldKey{typ, field}
	if s, ok := c.fields[k]; ok {
		if s.open {
			c.cuts++
		}
		return s.set
	}
	c.fields[k] = memo{set: constTop, open: true}
	before := c.cuts
	s := c.fieldSetUncached(typ, field, depth)
	if c.cuts == before {
		c.fields[k] = memo{set: s}
	} else {
		delete(c.fields, k)
	}
	return s
}

func (c *fieldConsts) fieldSetUncached(typ, field string, depth int) constSet {
	rel := c.related[typ]
	if len(rel) == 0 {
		rel = []string{typ}
	}
	if c.poisoned[field] {
		return constTop
	}
	out := constSet{m: map[string]struct{}{}}
	any := false
	for _, t := range rel {
		vals := c.stores[fieldKey{t, field}]
		if len(vals) == 0 {
			if len(c.allocs[t]) > 0 {
				return constTop // an object of the type is made and never written the field
			}
			continue
		}
		any = true
		// every function that makes an object of the type writes the field, or the object holds the default
		for _, f := range c.allocs[t] {
			if !c.writes(f, fieldKey{t, field}) {
				return constTop
			}
		}
		for _, v := range vals {
			out = out.union(c.valueSet(v, depth, nil))
			if out.top {
				return out
			}
		}
	}
	if !any {
		return constTop
	}
	return out
}

// writes says whether the function stores the field of an object of the type.
func (c *fieldConsts) writes(f *sg.Func, k fieldKey) bool {
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpFieldStore && in.IR != nil && in.IR.Field == k.field && len(in.Args) == 2 && string(in.Args[0].Type) == k.typ {
				return true
			}
		}
	}
	return false
}

// condVerdict decides a condition that compares two values with == or != (and !) when the constants they may be say so.
func (c *fieldConsts) condVerdict(cond *sg.Value, env *callEnv) verdict {
	if c == nil || !c.on || cond == nil {
		return verdictUnknown
	}
	v, ok := c.verdicts.Load(cond)
	if !ok {
		c.mu.Lock()
		v = c.condVerdictUncached(cond, 0, nil)
		c.mu.Unlock()
		c.verdicts.Store(cond, v)
	}
	if v.(verdict) == verdictUnknown && env != nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		if len(env.argv) > maxEnvArgs {
			return c.condVerdictUncached(cond, 0, env)
		}
		k := envVerdictKey{cond: cond, fn: env.fn, n: len(env.argv)}
		copy(k.argv[:], env.argv)
		if r, ok := c.envVerdicts[k]; ok {
			return r
		}
		r := c.condVerdictUncached(cond, 0, env)
		if c.envVerdicts == nil {
			c.envVerdicts = map[envVerdictKey]verdict{}
		}
		c.envVerdicts[k] = r
		return r
	}
	return v.(verdict)
}

// callEnv is the arguments a call gives to the parameters of the function the condition is in.
type callEnv struct {
	fn   *sg.Func
	argv []*sg.Value
}

func (c *fieldConsts) condVerdictUncached(cond *sg.Value, depth int, env *callEnv) verdict {
	if cond == nil || cond.Kind != sg.KResult || cond.Instr == nil || cond.Instr.IR == nil || depth > 4 {
		return verdictUnknown
	}
	in := cond.Instr
	switch in.Op {
	case ir.OpUnop:
		if in.IR.Operator == "!" && len(in.Args) == 1 {
			switch c.condVerdictUncached(in.Args[0], depth+1, env) {
			case verdictFalse:
				return verdictTrue
			case verdictTrue:
				return verdictFalse
			}
		}
	case ir.OpBinop:
		if (in.IR.Operator != "==" && in.IR.Operator != "!=") || len(in.Args) != 2 {
			return verdictUnknown
		}
		l, r := c.valueSet(in.Args[0], 0, env), c.valueSet(in.Args[1], 0, env)
		eq := verdictUnknown
		if l.disjoint(r) {
			eq = verdictFalse
		} else if a, ok := l.single(); ok {
			if b, ok := r.single(); ok && a == b {
				eq = verdictTrue
			}
		}
		if in.IR.Operator == "!=" {
			switch eq {
			case verdictFalse:
				return verdictTrue
			case verdictTrue:
				return verdictFalse
			}
		}
		return eq
	}
	return verdictUnknown
}

// never reports whether the guard is on a side of its condition that the constants of the fields say is not taken.
func (c *fieldConsts) never(g Guard, argv []*sg.Value) bool {
	if g.cond == nil || g.fn == nil || ir.LangOf(ir.FuncID(g.fn.ID)) != ir.LangDart {
		return false
	}
	var env *callEnv
	if g.Call == nil && len(argv) > 0 { // the arguments of the call that this guard is first met at
		env = &callEnv{fn: g.fn, argv: argv}
	}
	switch c.condVerdict(g.cond, env) {
	case verdictFalse:
		return g.Polarity
	case verdictTrue:
		return !g.Polarity
	}
	return false
}

// fieldConsts is the constants of the fields, built when first asked for.
func (e *Engine) fieldConsts() *fieldConsts {
	e.constsOnce.Do(func() { e.consts = newFieldConsts(e.prog) })
	return e.consts
}

// madeFieldSet is the set of constants that the field of an object made right there (the result of a call of a
// constructor) holds: what the constructor stores into it is a parameter, and the call's argument for it, or a literal. The
// object is not changed later: every store to the field is in a function that makes an object of the type.
func (c *fieldConsts) madeFieldSet(v *sg.Value, typ, field string, depth int) constSet {
	if v == nil || v.Kind != sg.KResult || v.Instr == nil || v.Instr.Op != ir.OpCall || v.Instr.Static == nil {
		return constTop
	}
	call, ctor := v.Instr, v.Instr.Static
	if len(call.Dsts) != 1 || call.Dsts[0] != v || len(call.Args) != len(ctor.Params) || !c.writtenOnlyByMakers(typ, field) {
		return constTop
	}
	var made *sg.Value
	for _, b := range ctor.Blocks {
		if t := b.Terminator(); t != nil && t.Op == sg.OpReturn {
			if len(t.Args) != 1 || (made != nil && made != t.Args[0]) {
				return constTop
			}
			made = t.Args[0]
		}
	}
	if made == nil || made.Kind != sg.KResult || made.Instr == nil || made.Instr.Op != ir.OpAlloc {
		return constTop
	}
	var stored *sg.Value
	for _, b := range ctor.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpFieldStore && in.IR != nil && in.IR.Field == field && len(in.Args) == 2 && in.Args[0] == made {
				if stored != nil {
					return constTop
				}
				stored = in.Args[1]
			}
		}
	}
	if stored == nil {
		return constTop
	}
	switch stored.Kind {
	case sg.KConst:
		return constOf(stored.Const)
	case sg.KParam:
		if stored.Func == ctor && stored.Param < len(call.Args) {
			if s := c.valueSet(call.Args[stored.Param], depth, nil); !s.top {
				if _, isNil := s.m["nil"]; !isNil {
					return s
				}
			}
		}
	}
	return constTop
}

// writtenOnlyByMakers says that the field of the type (and of the types related to it) is written only by functions that make
// an object of that type: the constructors, so an object does not change after it is made.
func (c *fieldConsts) writtenOnlyByMakers(typ, field string) bool {
	rel := c.related[typ]
	if len(rel) == 0 {
		rel = []string{typ}
	}
	for _, t := range rel {
		for _, f := range c.storers[fieldKey{t, field}] {
			ok := false
			for _, m := range c.allocs[t] {
				ok = ok || m == f
			}
			if !ok {
				return false
			}
		}
	}
	return !c.poisoned[field]
}
