package taint

import (
	"slices"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A rule that makes a whole value a source (a type row, the result of a call, a field) does not speak for the fields of
// its type that have a `field: T.F` rule of their own (Engine.namedFields). The element that such a rule puts on the
// value remembers the type (Elem.path, which a Real element does not use otherwise), and a read below the value drops it
// at a named field. The type is forgotten, and the element is a source everywhere, as soon as the data is no longer the
// value itself: another field or an element of it, what a model or a call that is not read made of it, a cut path.

// sourceElem is the element of a source that makes the whole of a value of type typ one. A type that is not known, or has
// no field of its own rule, gives the plain element.
func (s *state) sourceElem(label, origin string, typ ir.TypeID) Elem {
	e := RealElem(label, origin)
	if len(s.eng.namedFields) == 0 && len(s.eng.rules.OwnResults) == 0 || typ == "" {
		return e
	}
	name := string(typ)
	if s.eng.sites.Canon != nil {
		name = s.eng.sites.Canon.Canon(name)
	}
	if key := sites.TypeKey(name); s.eng.namedFields[key] != nil || len(s.eng.rules.OwnResults) > 0 {
		e.path = intern(key)
	}
	return e
}

// typeOf is the type of v, "" for no value.
func typeOf(v *sg.Value) ir.TypeID {
	if v == nil {
		return ""
	}
	return v.Type
}

// anyType is a Real element that no longer stands for a value of one type: it is a source wherever it goes.
func (e Elem) anyType() Elem {
	if e.Kind == Real {
		e.path = 0
	}
	return e
}

// below is the element e of a cell as a read of the path rest below the cell finds it; false: the read does not find it.
func (s *state) below(e Elem, rest string) (Elem, bool) {
	if e.Kind != Real || e.path == 0 {
		return e, true
	}
	for rest != "" {
		step, end := segAt(rest, 0)
		if step != "*" { // what a pointer points to is the same value
			return e.anyType(), !s.eng.namedFields[e.path.str()][step]
		}
		rest = rest[end:]
	}
	return e, true
}

// A method whose row says by itself where a result comes from (model.OwnResult) does not give that result the labels of a
// receiver that is a source as a whole. They are the elements that the receiver itself holds (not one of its fields, where
// the program may have written another source) and that still stand for a value of one type. Arguments are not the
// receiver, so what comes from them is followed as before. A symbolic element of a parameter is marked (Elem.own), to
// be judged when the caller's labels are known.

// ownHeld says of an element found in the receiver, whose places are locs, whether the receiver itself holds it
// (held: a Param element, to be marked), and whether it is a source of the receiver as a whole (left: it is left out).
func ownHeld(f found, locs []Loc) (held, left bool) {
	at := func(l Loc) bool {
		// the cell of the receiver, of what points to it (a load through a pointer reads below the cell) or of what
		// captured it: those steps make no other value
		return f.Cell.Root == l.Root && ownPath(f.Cell.Path) == ownPath(l.Path)
	}
	switch {
	case !slices.ContainsFunc(locs, at):
		return false, false
	case f.Orig.Kind == Real:
		return false, f.Orig.path != 0
	}
	return f.Orig.Kind == Param && ownPath(f.Orig.Path()) == "", false
}

// ownPath is path without the steps below which there is still the same value: "*" (what a pointer points to) and the
// step of a value that a closure captured (capcells.go).
func ownPath(path string) string {
	if path == "" {
		return ""
	}
	out := ""
	for i := 0; i < len(path); {
		seg, end := segAt(path, i)
		if seg != "*" && !strings.HasPrefix(seg, "cap:") {
			out += path[i:end]
		}
		i = end
	}
	return out
}

// receiverOf is the receiver of the call of sym, nil when there is none; fn is the function that is applied or that the call
// names, nil when there is none. A language whose calls of methods do not say which operand is the receiver (Rust) passes
// it first. Where fn has a body, its parameter says it: `self` is a receiver, of an inherent method or of a trait's, and
// any other name is an argument. Without a body only the symbol is left, and the first operand is the receiver when its
// type is the one that sym is a method of. So a method of a trait of a dependency that has no body keeps the labels of a
// receiver of a concrete type.
func (s *state) receiverOf(cc *callCtx, sym string, fn *sg.Func) *sg.Value {
	if cc.recv != nil {
		return cc.recv
	}
	i := strings.LastIndex(sym, "::")
	if i < 0 || len(cc.args) == 0 || cc.args[0] == nil {
		return nil
	}
	if fn != nil && len(fn.Blocks) > 0 {
		if len(fn.IR.Params) == 0 || fn.IR.Params[0].Name != "self" {
			return nil
		}
		return cc.args[0]
	}
	name := string(cc.args[0].Type)
	if s.eng.sites.Canon != nil {
		name = s.eng.sites.Canon.Canon(name)
	}
	if sites.TypeKey(name) != sym[:i] {
		return nil
	}
	return cc.args[0]
}

// ownReceiver is the receiver whose labels result idx of the call does not take, nil when it takes them: the rows of
// the symbol of the call, and of the function that is applied (fn, nil when none is), say which.
func (s *state) ownReceiver(cc *callCtx, fn *sg.Func, idx int) *sg.Value {
	if len(s.eng.rules.OwnResults) == 0 {
		return nil
	}
	syms := []string{cc.sym}
	if fn != nil {
		syms = append(syms, fn.Symbol)
	} else {
		fn = cc.in.Static
	}
	for _, sym := range syms {
		if !s.eng.rules.ReceiverDropped(sym, idx) {
			continue
		}
		if v := s.receiverOf(cc, sym, fn); v != nil {
			return v
		}
	}
	return nil
}

// isOwnOperand says whether from names the receiver at the operand i of what it selects, by position: an argument may be
// the same value as the receiver, and is followed as any argument.
func isOwnOperand(cc *callCtx, from model.Selector, i int) bool {
	if from.Kind == model.SelRecv {
		return true
	}
	// where the call has no receiver of its own, the receiver is the first argument
	return cc.recv == nil && from.Kind == model.SelArg && i == 0 && (from.All || from.Index == 0)
}

// ownFounds is what of the elements found in the receiver v reaches a result that does not take its labels.
func (s *state) ownFounds(fs []found, v *sg.Value) []found {
	locs := s.locs(v)
	out := fs[:0:0]
	for _, f := range fs {
		held, left := ownHeld(f, locs)
		if left {
			continue
		}
		if held {
			f.E.own = true
		}
		out = append(out, f)
	}
	return out
}

// seededReceiver is the source sites that broad rules make of the receiver of fn: what a result that is the row's own
// does not take, though the function reads it from its receiver.
func (s *state) seededReceiver(fn *sg.Func) map[string]bool {
	out := map[string]bool{}
	for _, site := range s.eng.sites.ByIRParam[sites.IRParam{Func: fn.IR.ID, Index: 0}] {
		if !slices.ContainsFunc(site.Src, func(r model.Source) bool { return !r.Overridden() }) {
			out[site.ID] = true
		}
	}
	return out
}

// splitOwnResults writes a flow to every result (`result`) once for each result, where some of them are a row's own and
// some are not.
func (s *state) splitOwnResults(cc *callCtx, flows []model.Flow) []model.Flow {
	if len(s.eng.rules.OwnResults) == 0 || len(cc.roots) < 2 {
		return flows
	}
	var out []model.Flow
	for _, fl := range flows {
		if fl.To != "result" {
			out = append(out, fl)
			continue
		}
		for i := range cc.roots {
			x := fl
			x.To = "result" + strconv.Itoa(i)
			out = append(out, x)
		}
	}
	return out
}
