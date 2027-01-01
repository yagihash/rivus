package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A slot (an element, a field, a variable kept in a cell) holds an object behind "*" and a value in the slot itself, by the
// static type of what was written. In Dart the type at the read may be another one: an object put in a `Map<String, It>`
// is read through a `Map<String, dynamic>`, and what `dynamic` put there is read through the narrow view again. A value of
// no class (dynamic, Object, a type variable without a bound) holds its object in itself, so a read into one takes the
// object behind the slot as well, and a write of one puts it behind the slot too, where a typed read finds it: whether it
// is an object cannot be told from a parameter or a result of no class. A typed reference reads as ever: reading the slot
// itself would take everything that was put there, objects or not.

// dartSlots reports whether the slots of the function are read in both places (see above).
func (s *state) dartSlots() bool { return ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart }

// noClass reports whether v may hold an object though its type names no class of it: its type is dynamic or Object (a
// type variable has its bound's), or it is a Future or a FutureOr whose class is "other" (await is transparent, so a
// Future is what it is of, and this one is of nothing that names a class). The other values that the engine has no class
// for (a StreamController, an enum) say what they are.
func (s *state) noClass(v *sg.Value) bool {
	switch v.Type {
	case "dynamic", "dart:core#Object":
	case "dart:async#Future", "dart:async#FutureOr":
		if v.Class != ir.ClassOther {
			return false
		}
	default:
		return false
	}
	return s.dartSlots()
}

// elemSrc is what a read of the element slots into dst takes.
func (s *state) elemSrc(dst *sg.Value, slots []Loc) []Loc {
	if !s.noClass(dst) {
		return slots
	}
	return append(slots, s.elemRefLocs(slots)...)
}

// entryFields say, for a member of the library that makes a MapEntry (or a collection of them), where the object behind
// each operand of a move of its row (`from`) lands: behind the field of the entry that holds it. An entry is a reference,
// so its fields are behind "*".
var entryFields = map[string]map[string]string{
	"dart:core#Map.entries":  {"recv[k]": "/[]/*/key", "recv[]": "/[]/*/value"},
	"dart:core#MapEntry.new": {"arg0": "/key", "arg1": "/value"},
}

// behindAt says where in the result v of the member sym the object behind what its row moves from `from` lands, when the
// result may hand it out: the field of an entry (entryFields); else, for a move of the cells of a collection, the result
// itself when it names no class, and the elements of the collection that it is.
func (s *state) behindAt(sym, from string, cell bool, v *sg.Value) (string, bool) {
	if at, ok := entryFields[sym][from]; ok {
		return at, s.dartSlots()
	}
	switch {
	case !cell:
		return "", false
	case s.noClass(v):
		return "", true
	}
	return "/[]", s.dartSlots() && v.Class == ir.ClassContainer
}

// handsOutElem are the members with no model row that hand out an element of their receiver. A row for one would stand for
// every implementation of the member, the project's own too (an Iterator of its own), and would read any element where the
// call alone keeps them apart, so only the object behind the element is added to what the unmodeled call gives.
var handsOutElem = map[string]bool{"dart:core#Iterator.current": true}

// behindUnmodeled adds the object behind the element that an unmodeled member of handsOutElem hands out.
func (s *state) behindUnmodeled(cc *callCtx, note *Uncertainty) {
	if !handsOutElem[cc.sym] || cc.recv == nil || len(cc.roots) != 1 {
		return
	}
	if at, ok := s.behindAt(cc.sym, "recv", true, cc.roots[0].V); ok {
		s.readBehind(cc, suffix(s.locs(cc.recv), "[]"), Loc{cc.roots[0], at}, unmodeledDesc(cc), nil, []*Uncertainty{note}, nil)
	}
}

// readBehind is the other half of elemSrc for a model that hands out what slots hold (`l.first`, a call of `removeLast`):
// the move of the row takes what is in the slot itself, mixed into the result, and this copies the object behind the slot
// to dst, field by field (see behindAt). notes are what the row says of the move; skip is what the read of the slots by a
// key leaves out.
func (s *state) readBehind(cc *callCtx, slots []Loc, dst Loc, desc string, mref *ModelRef, notes []*Uncertainty, skip func(f found) bool) {
	base := s.whyFn(cc.in, desc)
	hop := func(f found) *why {
		w := base(f)
		w.setModel(mref)
		w.mk().keepsShape = true
		if notes != nil {
			w.setNotes(append(append([]*Uncertainty(nil), w.notes()...), notes...))
		}
		return w
	}
	for _, sl := range s.elemRefLocs(slots) {
		s.copyLocSkipping(sl, dst, hop, true, skip, skip != nil)
	}
}

// takesElem says whether a move of a model row hands out, as the result, what a cell of an operand holds: the result may
// be the object behind the slot (readBehind), and a write through it is a write to that object (takenSlots).
func takesElem(from, to model.Selector) bool {
	return from.Cell != "" && to.Kind == model.SelResult && !to.All && to.Cell+to.Field+to.Part == ""
}

// takenSlots are the element slots that in may take v out of: by an index, by a loop, by a getter of a dynamic value
// (readsDynamicElem) or by a move of a model row (takesElem). It is what a read and a write through v share.
func (s *state) takenSlots(in *sg.Instr, v *sg.Value) []Loc {
	switch in.Op {
	case ir.OpIndexLoad:
		return suffix(s.locs(in.Args[0]), "[]")
	case ir.OpFieldLoad:
		if readsDynamicElem(in) {
			return suffix(s.locs(in.Args[0]), "[]")
		}
	case ir.OpCall:
		if len(in.Dsts) == 3 && in.Dsts[2] == v && in.Callee != nil && in.Callee.Symbol == symRangeNext && len(in.Args) == 1 {
			return suffix(s.locs(in.Args[0]), "[]")
		}
		return s.rowSlots(s.callOf(in), v)
	}
	return nil
}

// rowSlots are the cells that the rows of the callee of cc move into its result v as it is (takesElem).
func (s *state) rowSlots(cc *callCtx, v *sg.Value) []Loc {
	var out []Loc
	for _, p := range s.eng.rules.Propagators[cc.sym] {
		for _, fl := range p.Flows {
			from, err1 := model.ParseSource(fl.From)
			to, err2 := model.ParseDest(fl.To)
			if err1 != nil || err2 != nil || !takesElem(from, to) || to.Index >= len(cc.in.Dsts) || cc.in.Dsts[to.Index] != v {
				continue
			}
			for _, x := range s.selectVals(cc.ofMove(fl), from) {
				out = append(out, s.mapCellLocs(x, s.locs(x), from.Cell)...) // of any key, as a write by an index
			}
		}
	}
	return out
}

// cellSrc is elemSrc for the slots of a field or of a variable.
func (s *state) cellSrc(dst *sg.Value, slots []Loc) []Loc {
	if !s.noClass(dst) {
		return slots
	}
	return append(append(slots, suffix(slots, "*")...), s.pointees(slots)...)
}

// castLocs are the places that v, a cast of what a field of no class was read into, is besides its own: the object behind
// the field. The read of a field does not see what is written after it, so the copy the cast would be does not see a
// later write to that object, as a typed reference does.
func (s *state) castLocs(v *sg.Value) []Loc {
	if !s.dartSlots() || len(v.Instr.Args) != 1 {
		return nil
	}
	x := v.Instr.Args[0]
	if !s.noClass(x) || x.Instr == nil || x.Instr.Op != ir.OpFieldLoad {
		return nil
	}
	slots := suffix(s.locs(x.Instr.Args[0]), x.Instr.IR.Field)
	return append(suffix(slots, "*"), s.pointees(slots)...)
}

// widenedPointees are the places that writing through v writes besides its own: a value of no class is a copy of what
// was put in it or of what it was read from, so a write through it (`o['a'].v = x`), or through a cast of it
// (`(o['a'] as It).v = x`), is a write to that object too. They are added where something is written, never to the
// locations of the value.
func (s *state) widenedPointees(v *sg.Value) []Loc {
	if !s.dartSlots() {
		return nil
	}
	var out []Loc
	seen := map[*sg.Value]bool{}
	var walk func(v *sg.Value, widened bool)
	walk = func(v *sg.Value, widened bool) {
		if v == nil || seen[v] {
			return
		}
		seen[v] = true
		widened = widened || s.noClass(v)
		if pointerLike(v) && widened {
			out = append(out, s.locs(v)...)
		}
		in := v.Instr
		if in == nil {
			return
		}
		switch in.Op {
		case ir.OpCopy, sg.OpPhi:
			for _, a := range in.Args {
				walk(a, widened)
			}
		case ir.OpFieldLoad:
			if s.noClass(v) {
				slots := suffix(s.locs(in.Args[0]), in.IR.Field)
				out = append(append(out, suffix(slots, "*")...), s.pointees(slots)...)
			}
		}
		if s.noClass(v) {
			out = append(out, s.elemRefLocs(s.takenSlots(in, v))...)
		}
	}
	walk(v, false)
	return out
}
