package ir

import (
	"go/constant"
	"go/token"

	"github.com/yagihash/rivus/internal/constcmp"
)

// pruneLangs are the languages whose branches PruneConstBranches cuts. A language is added here after its fixtures have
// been checked.
var pruneLangs = map[Lang]bool{LangGo: true, LangDart: true, LangRust: true}

// PruneConstBranches returns the function with each branch whose condition is a constant turned into a jump to the side
// that runs, and the code that only the other side reached emptied (`if false { x = source() }` has no flow). A branch
// is cut only when its condition is a local that is written once in the function, by a constant bool, by `!`, or by a
// comparison of constants of one kind (`==`, `!=`, `<`, `<=`, `>`, `>=` on ints and strings, `==` and `!=` on bools),
// built from such locals. Which pairs of different kinds are decided depends on the language (constcmp.Fold): in Dart a
// bool against an int is never equal, so `==` and `!=` between them are cut too. A parameter, a field, a call result, a
// local that is written more than once and anything that go/constant cannot compare keeps the branch. Which operators
// appear depends on the language: Dart's String has no `<`, so the string order comparisons come only from Go; a Dart
// local that a closure captures and assigns is a cell, read by a load, and keeps the branch. In Rust a `match` of a string
// literal against string literals is `str::eq(scrutinee, pattern)` (a call of PartialEq::eq on two constants) and a branch
// on `result == 0`, and the constants go through copies of a temporary; both are folded. What the Rust extractor does not
// model (a discriminant, a length) is a constant of no kind, so it never decides a branch. The function is returned
// as it is when nothing is cut, and is never changed in place (other layers read the same one). The numbers of the
// blocks and of the instructions in a block that stays do not move.
func PruneConstBranches(f *Func) *Func {
	if f == nil || !pruneLangs[LangOf(f.ID)] {
		return f
	}
	var defs map[LocalID]*Instr
	counts := map[LocalID]int{}
	cut := map[int]EdgeKind{} // block -> the side that runs
	for bi := range f.Blocks {
		if f.Blocks[bi].Term.Kind != TermBranch {
			continue
		}
		if defs == nil {
			defs = map[LocalID]*Instr{}
			for i := range f.Blocks {
				for j := range f.Blocks[i].Instrs {
					in := &f.Blocks[i].Instrs[j]
					for _, d := range in.Dsts {
						counts[d]++
						defs[d] = in
					}
				}
			}
		}
		v, ok := evalConst(f.Blocks[bi].Term.Cond, LangOf(f.ID), defs, counts, 0)
		if !ok || v.Kind() != constant.Bool {
			continue
		}
		if constant.BoolVal(v) {
			cut[bi] = EdgeTrue
		} else {
			cut[bi] = EdgeFalse
		}
	}
	if len(cut) == 0 {
		return f
	}
	g := *f
	g.Blocks = append([]Block(nil), f.Blocks...)
	before := reachable(f.Blocks, f.Roots)
	for bi, run := range cut {
		b := &g.Blocks[bi]
		b.Term = Term{Kind: TermJump, Pos: b.Term.Pos}
		var succs []Edge
		for _, e := range f.Blocks[bi].Succs {
			if e.Kind == run {
				succs = append(succs, Edge{To: e.To, Kind: EdgeNormal})
			} else if e.Kind != EdgeTrue && e.Kind != EdgeFalse {
				succs = append(succs, e)
			}
		}
		b.Succs = succs
	}
	after := reachable(g.Blocks, g.Roots)
	for i := range g.Blocks {
		if before[i] && !after[i] {
			g.Blocks[i] = Block{ID: g.Blocks[i].ID, Term: Term{Kind: TermUnreachable}}
		}
	}
	return &g
}

func reachable(blocks []Block, roots []BlockID) []bool {
	seen := make([]bool, len(blocks))
	work := append([]BlockID(nil), roots...)
	if len(work) == 0 && len(blocks) > 0 {
		work = []BlockID{0}
	}
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		if int(b) >= len(blocks) || seen[b] {
			continue
		}
		seen[b] = true
		for _, e := range blocks[b].Succs {
			work = append(work, e.To)
		}
	}
	return seen
}

func evalConst(l LocalID, lang Lang, defs map[LocalID]*Instr, counts map[LocalID]int, depth int) (constant.Value, bool) {
	in := defs[l]
	if depth > 8 || in == nil || counts[l] != 1 || len(in.Dsts) != 1 {
		return nil, false
	}
	switch in.Op {
	case OpConst:
		if in.Const == nil || in.Const.Truncated {
			return nil, false // a cut string is not the whole value
		}
		switch in.Const.Kind {
		case ConstBool:
			return constant.MakeBool(in.Const.Value == "true"), true
		case ConstString:
			return constant.MakeString(in.Const.Value), true
		case ConstInt:
			if v := constant.MakeFromLiteral(in.Const.Value, token.INT, 0); v.Kind() == constant.Int {
				return v, true
			}
		}
	case OpCopy:
		// Rust's MIR moves a constant through a temporary (`_5 = const "beta"`); Go and Dart read a constant where it is used
		if lang == LangRust && len(in.Args) == 1 {
			return evalConst(in.Args[0], lang, defs, counts, depth+1)
		}
	case OpCall:
		// a `match` on a string is `<str as PartialEq>::eq(scrutinee, pattern)` and a branch on its result: two constants of
		// one kind (a string, an int or a bool: no user type is a constant here) are equal or not
		if lang == LangRust && in.Callee != nil && in.Callee.Kind == CalleeStatic && in.Callee.Symbol == "std::cmp::PartialEq::eq" && len(in.Args) == 2 {
			a, ok1 := evalConst(in.Args[0], lang, defs, counts, depth+1)
			b, ok2 := evalConst(in.Args[1], lang, defs, counts, depth+1)
			if ok1 && ok2 && a.Kind() == b.Kind() {
				if res, ok := constcmp.Fold(lang, a, token.EQL, b); ok {
					return constant.MakeBool(res), true
				}
			}
		}
	case OpUnop:
		if in.Operator == "!" && len(in.Args) == 1 {
			if b, ok := evalConst(in.Args[0], lang, defs, counts, depth+1); ok && b.Kind() == constant.Bool {
				return constant.MakeBool(!constant.BoolVal(b)), true
			}
		}
	case OpBinop:
		op, ok := constcmp.Operators[in.Operator]
		if !ok || len(in.Args) != 2 {
			return nil, false
		}
		a, ok1 := evalConst(in.Args[0], lang, defs, counts, depth+1)
		b, ok2 := evalConst(in.Args[1], lang, defs, counts, depth+1)
		if ok1 && ok2 {
			if res, ok := constcmp.Fold(lang, a, op, b); ok {
				return constant.MakeBool(res), true
			}
		}
	}
	return nil, false
}
