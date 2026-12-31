package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A slot (an element, a field, a variable kept in a cell) holds an object behind "*" and a value in the slot itself, by the
// static type of what was written. In Dart the type at the read may be another one: an object put in a `Map<String, It>`
// is read through a `Map<String, dynamic>`, and what `dynamic` put there is read through the narrow view again. A value of
// no class (dynamic, Object, a type variable without a bound) holds its object in itself, so a read into one takes the
// object behind the slot as well. A write of one puts it behind the slot too when the function shows that it is a copy of
// an object; a parameter or a result of no class does not show it (writing every one of those twice costs work at each
// store of an `Object`), and a typed read does not find it. A typed reference reads as ever.

// dartSlots reports whether the slots of the function are read in both places (see above).
func (s *state) dartSlots() bool { return ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart }

// noClass reports whether v may hold an object though its type names no class of it: its type is dynamic or Object (a
// type variable has its bound's). The other values that the engine has no class for (a Future, a StreamController, an
// enum) say what they are.
func (s *state) noClass(v *sg.Value) bool {
	return (v.Type == "dynamic" || v.Type == "dart:core#Object") && s.dartSlots()
}

// elemSrc is what a read of the element slots into dst takes.
func (s *state) elemSrc(dst *sg.Value, slots []Loc) []Loc {
	if !s.noClass(dst) {
		return slots
	}
	return append(slots, s.elemRefLocs(slots)...)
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

// holdsObject reports whether v is a copy of an object: an upcast to a type of no class leaves the value as it was.
func holdsObject(v *sg.Value) bool {
	seen := map[*sg.Value]bool{}
	var walk func(v *sg.Value) bool
	walk = func(v *sg.Value) bool {
		if v == nil || seen[v] {
			return false
		}
		seen[v] = true
		if pointerLike(v) {
			return true
		}
		in := v.Instr
		return in != nil && (in.Op == ir.OpCopy || in.Op == sg.OpPhi) && slices.ContainsFunc(in.Args, walk)
	}
	return walk(v)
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
		case ir.OpIndexLoad:
			if s.noClass(v) {
				out = append(out, s.elemRefLocs(suffix(s.locs(in.Args[0]), "[]"))...)
			}
		case ir.OpFieldLoad:
			if s.noClass(v) {
				slots := suffix(s.locs(in.Args[0]), in.IR.Field)
				out = append(append(out, suffix(slots, "*")...), s.pointees(slots)...)
			}
		case ir.OpCall:
			if len(in.Dsts) == 3 && in.Dsts[2] == v && in.Callee != nil && in.Callee.Symbol == symRangeNext && len(in.Args) == 1 && s.noClass(v) {
				out = append(out, s.elemRefLocs(suffix(s.locs(in.Args[0]), "[]"))...)
			}
		}
	}
	walk(v, false)
	return out
}
