package ir

import (
	"go/constant"
	"go/token"
	"sort"

	"github.com/yagihash/rivus/internal/constcmp"
)

// CondExpr is the condition of a branch as a tree of constants, parameters and the operators that PruneConstBranches folds.
// A branch that only constants decide is cut when the function is read (PruneConstBranches); one that constants and
// parameters decide (Rust's `match name { "alpha" => .., "beta" => .. }` of a function that is given the name) is kept
// as a tree (ParamBranches), and a caller that gives constants for those parameters has the callee analysed with the arms
// that cannot run left out (sg.Func.LiveBlocks, taint's funcspec_branch.go).
type CondExpr struct {
	kind  condKind
	konst constant.Value
	param int
	op    token.Token
	lang  Lang
	args  []*CondExpr
}

type condKind uint8

const (
	condConst condKind = iota
	condParam
	condNot
	condBinop
	condStrEq // Rust: PartialEq::eq of two constants of one kind
)

// ParamBranch is a branch (the block that ends in it) whose condition has a parameter in it and nothing that is not a constant.
type ParamBranch struct {
	Block int
	Cond  *CondExpr
}

// ConstValue is the constant that a literal is, or false for a literal that is not a bool, a string or an int, or is cut.
func ConstValue(c *Const) (constant.Value, bool) {
	if c == nil || c.Truncated {
		return nil, false // a cut string is not the whole value
	}
	switch c.Kind {
	case ConstBool:
		return constant.MakeBool(c.Value == "true"), true
	case ConstString:
		return constant.MakeString(c.Value), true
	case ConstInt:
		if v := constant.MakeFromLiteral(c.Value, token.INT, 0); v.Kind() == constant.Int {
			return v, true
		}
	}
	return nil, false
}

// buildCond reads the condition l as a tree; false when something that is not a constant or a parameter is in it.
func buildCond(l LocalID, d *condDefs, depth int) (*CondExpr, bool) {
	lang, in := d.lang, d.defs[l]
	if depth > 8 || in == nil || d.counts[l] != 1 || len(in.Dsts) != 1 {
		return nil, false
	}
	sub := func(i int) (*CondExpr, bool) { return buildCond(in.Args[i], d, depth+1) }
	switch in.Op {
	case OpConst:
		if v, ok := ConstValue(in.Const); ok {
			return &CondExpr{kind: condConst, konst: v}, true
		}
	case OpParam:
		return &CondExpr{kind: condParam, param: in.Index}, true
	case OpCopy:
		// Rust's MIR moves a constant through a temporary (`_5 = const "beta"`), and a Dart local is a copy of what it was
		// last given (`var k = 1;`); Go reads a constant where it is used
		if (lang == LangRust || lang == LangDart) && len(in.Args) == 1 {
			return sub(0)
		}
	case OpLoad:
		// a Go variable is a cell (`k := 1` is an alloc and a store): the read of one that can hold one value only
		if len(in.Args) == 1 {
			if v, ok := d.cell(in.Args[0]); ok {
				return buildCond(v, d, depth+1)
			}
		}
	case OpCall:
		// a `match` on a string is `<str as PartialEq>::eq(scrutinee, pattern)` and a branch on its result: two constants of
		// one kind (a string, an int or a bool: no user type is a constant here) are equal or not
		if lang == LangRust && in.Callee != nil && in.Callee.Kind == CalleeStatic && in.Callee.Symbol == "std::cmp::PartialEq::eq" && len(in.Args) == 2 {
			a, ok1 := sub(0)
			b, ok2 := sub(1)
			if ok1 && ok2 {
				return &CondExpr{kind: condStrEq, args: []*CondExpr{a, b}}, true
			}
		}
	case OpUnop:
		if in.Operator == "!" && len(in.Args) == 1 {
			if a, ok := sub(0); ok {
				return &CondExpr{kind: condNot, args: []*CondExpr{a}}, true
			}
		}
	case OpBinop:
		op, ok := constcmp.Operators[in.Operator]
		if !ok || len(in.Args) != 2 {
			return nil, false
		}
		a, ok1 := sub(0)
		b, ok2 := sub(1)
		if ok1 && ok2 {
			return &CondExpr{kind: condBinop, op: op, lang: lang, args: []*CondExpr{a, b}}, true
		}
	}
	return nil, false
}

// eval is the constant that the tree is, with the constants that the parameters were given; false when a parameter has none
// or the language does not decide the comparison.
func (e *CondExpr) eval(consts map[int]constant.Value) (constant.Value, bool) {
	switch e.kind {
	case condConst:
		return e.konst, true
	case condParam:
		v, ok := consts[e.param]
		return v, ok
	case condNot:
		if b, ok := e.args[0].eval(consts); ok && b.Kind() == constant.Bool {
			return constant.MakeBool(!constant.BoolVal(b)), true
		}
	case condBinop:
		a, ok1 := e.args[0].eval(consts)
		b, ok2 := e.args[1].eval(consts)
		if ok1 && ok2 {
			if res, ok := constcmp.Fold(e.lang, a, e.op, b); ok {
				return constant.MakeBool(res), true
			}
		}
	case condStrEq:
		a, ok1 := e.args[0].eval(consts)
		b, ok2 := e.args[1].eval(consts)
		if ok1 && ok2 && a.Kind() == b.Kind() {
			if res, ok := constcmp.Fold(LangRust, a, token.EQL, b); ok {
				return constant.MakeBool(res), true
			}
		}
	}
	return nil, false
}

// Eval says which way the branch goes when the parameters have the constants given (true, false), or that it is not decided.
func (e *CondExpr) Eval(consts map[int]constant.Value) (taken, decided bool) {
	v, ok := e.eval(consts)
	if !ok || v.Kind() != constant.Bool {
		return false, false
	}
	return constant.BoolVal(v), true
}

// Params are the parameters that the condition reads, sorted.
func (e *CondExpr) Params() []int {
	set := map[int]bool{}
	var walk func(*CondExpr)
	walk = func(x *CondExpr) {
		if x.kind == condParam {
			set[x.param] = true
		}
		for _, a := range x.args {
			walk(a)
		}
	}
	walk(e)
	out := make([]int, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Ints(out)
	return out
}

func (e *CondExpr) hasParam() bool { return len(e.Params()) > 0 }

// selectsByName says whether the condition compares a parameter with a string literal by `==` or `!=`, negated or not: what a
// function does that picks its work by a name a caller gives it (a `switch` on a string is such comparisons).
func (e *CondExpr) selectsByName() bool {
	switch e.kind {
	case condNot:
		return e.args[0].selectsByName()
	case condBinop:
		if e.op != token.EQL && e.op != token.NEQ {
			return false
		}
		name := func(p, c *CondExpr) bool {
			return p.kind == condParam && c.kind == condConst && c.konst.Kind() == constant.String
		}
		return name(e.args[0], e.args[1]) || name(e.args[1], e.args[0])
	}
	return false
}

// ParamBranches are the branches that constants and parameters decide: the ones PruneConstBranches leaves because a
// parameter is in the condition. Run it on the function that PruneConstBranches returned. In Go and Dart only the branches
// that select by name (selectsByName): each function listed is analysed once more for each set of constants that its callers
// give, and a flag or a number is given to far more functions than a name that picks what is done.
func ParamBranches(f *Func) []ParamBranch {
	if f == nil || !pruneLangs[LangOf(f.ID)] {
		return nil
	}
	var d *condDefs
	var out []ParamBranch
	for bi := range f.Blocks {
		if f.Blocks[bi].Term.Kind != TermBranch {
			continue
		}
		if d == nil {
			d = newCondDefs(f)
		}
		if e, ok := buildCond(f.Blocks[bi].Term.Cond, d, 0); ok && e.hasParam() && (d.lang == LangRust || e.selectsByName()) {
			out = append(out, ParamBranch{Block: bi, Cond: e})
		}
	}
	return out
}
