package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The places that are written through a pointer which is held in a container of interfaces: what is in the container was
// put there as an interface, so where the pointer points to is known only at the slot it was loaded from
// (`*(v[0].(*string)) = s`, `json.Unmarshal(b, dst[0])`, `fmt.Sscanf(s, "%s", dst...)` with a dst that is not made here).
//
// They are added where something is written, never to the locations of the value (locs): a read through every asserted
// value would carry these cells into the summaries and cost much work for nothing that a write needs.

// writeLocs are the places that writing through the pointer v writes.
func (s *state) writeLocs(v *sg.Value) []Loc {
	out := s.locs(v)
	direct, alias := s.assertedPointees(v)
	alias = append(alias, s.widenedPointees(v)...)
	if len(direct) == 0 && len(alias) == 0 {
		return out
	}
	return append(append(append([]Loc(nil), out...), direct...), alias...)
}

// writeAlias is ptrAliasLocs with the places that writeLocs adds only because of ptrAlias.
func (s *state) writeAlias(v *sg.Value) map[Loc]bool {
	out := s.ptrAliasLocs(v)
	_, alias := s.assertedPointees(v)
	alias = append(alias, s.widenedPointees(v)...)
	for _, l := range alias {
		if out == nil {
			out = map[Loc]bool{}
		}
		out[l] = true
	}
	return out
}

// writeReach is how the places that writing through the pointer v writes are reached: writeAlias, and, for Go, the places
// that are made from a place reached only by an alias (onlyAlias). Only a write reads the latter: a read and a strong
// update take writeAlias.
func (s *state) writeReach(v *sg.Value) aliasedDsts {
	var out aliasedDsts
	for l := range s.writeAlias(v) {
		out = out.add(l, aliasCounted)
	}
	if v != nil && s.notesAliasWrites() {
		for l := range s.onlyAlias(v, map[*sg.Value]bool{}, true) {
			out = out.add(l, aliasTold)
		}
	}
	return out
}

// assertedPointees is where v points to when it is a pointer asserted out of an interface that was loaded from a
// container or a struct, through copies, conversions and φ: the cells of the slot, and what ptrAlias says of the slot.
func (s *state) assertedPointees(v *sg.Value) (direct, alias []Loc) {
	var w assertedWalk
	s.walkAsserted(v, &w)
	return w.direct, w.alias
}

// assertedWalk is what walkAsserted has found and where it has been.
type assertedWalk struct {
	seen          map[*sg.Value]bool
	direct, alias []Loc
}

// walkAsserted adds to w what assertedPointees says of v.
func (s *state) walkAsserted(v *sg.Value, w *assertedWalk) {
	if v == nil || (v.Kind != sg.KResult && v.Kind != sg.KPhi) || v.Instr == nil || !pointerLike(v) || w.seen[v] {
		return
	}
	in := v.Instr
	switch in.Op {
	case ir.OpTypeAssert:
		slots := s.ifaceSlots(in.Args[0])
		if loaded := loadedValue(in.Args[0]).Instr; loaded != nil && loaded.Op == ir.OpLoad {
			slots = s.followedSlots(slots)
		}
		w.direct = append(w.direct, suffix(slots, "*")...)
		w.alias = append(w.alias, s.elemPointees(slots)...)
	case ir.OpCopy, ir.OpConvert, sg.OpPhi:
		if w.seen == nil {
			w.seen = map[*sg.Value]bool{}
		}
		w.seen[v] = true
		for _, a := range in.Args {
			s.walkAsserted(a, w)
		}
	}
}

// followedSlots are the variables, of slots that a value was loaded from through an address, where a write below "/*" is
// followed to what the value refers to: a parameter's (the caller knows what it put there), and one that the function
// knows a pointer of. A write through a value of another one keeps its note (unknowndest.go).
func (s *state) followedSlots(slots []Loc) []Loc {
	var out []Loc
	for _, l := range slots {
		if _, param := s.paramRoot[l.Root]; param || s.knowsHeld(l) {
			out = append(out, l)
		}
	}
	return out
}

// loadedPointees is where the pointers point to that an interface value was loaded with, out of an element of a container,
// or out of a struct field whose type is `any` or a writer (the two that a model writes through: json.Unmarshal(b, h.d),
// fmt.Fprint(p.out, x)). A field of another interface type is left out. A field of a writer type is followed to what is
// known in this function and, when it is a field of a parameter, said to the callers below it (the "/*" of the slot); a
// variable of a writer type that is read through an address is followed only to what is known here.
//
// direct are the cells of the slot, alias what ptrAlias says the slot points to (assertedPointees).
func (s *state) loadedPointees(v *sg.Value) (direct, alias []Loc) {
	var slots, local []Loc
	for _, v := range s.writersPut(loadedValue(v), nil) {
		for _, l := range s.ifaceSlots(v) {
			switch typ := string(v.Type); {
			case isElemSlot(l) || isAny(v.Type):
				slots = append(slots, l)
			case isWriterType(typ):
				if s.isParamField(v, l) {
					slots = append(slots, l)
				} else {
					local = append(local, l)
				}
			}
		}
	}
	return suffix(slots, "*"), append(s.elemPointees(slots), s.elemPointees(local)...)
}

// writersPut adds to out v and, where v is a writer read out of a field of a struct that the function made, the writers
// that it put there (`x := &box{p.out}; x.w`): what is written into x.w is written into p.out. seen ends the walk round a
// loop (nil: nothing seen yet).
func (s *state) writersPut(v *sg.Value, seen map[*sg.Value]bool) []*sg.Value {
	out := []*sg.Value{v}
	if v == nil || v.Instr == nil || v.Instr.Op != ir.OpFieldLoad || !isWriterType(string(v.Type)) || seen[v] {
		return out
	}
	if seen == nil {
		seen = map[*sg.Value]bool{}
	}
	seen[v] = true
	cells, met := s.ifaceSlots(v), map[Loc]bool{}
	for len(cells) > 0 {
		l := cells[len(cells)-1]
		cells = cells[:len(cells)-1]
		// cut as every access path is, so that `x = x.kids[0]` ends
		l.Path, _ = s.trunc(l.Root, l.Path, s.k())
		if _, given := s.paramRoot[l.Root]; given || met[l] {
			continue
		}
		met[l] = true
		for _, slot := range s.storedSlotsOf(l.Root) {
			// "[]", a constant index and a constant key may be the same element
			if r, _, _ := pathMatch(l.Path, slot.path); r == relSame {
				out = append(out, s.writersPut(loadedValue(slot.v), seen)...)
			}
		}
		cells = append(cells, s.copiedFrom(l)...) // a struct that was stored whole (`x := box{w}`)
	}
	return out
}

// isParamField says whether v, loaded out of the cell l, is a field of a parameter or of a receiver: what a caller put there
// is known to the callers only.
func (s *state) isParamField(v *sg.Value, l Loc) bool {
	_, param := s.paramRoot[l.Root]
	return param && v.Instr.Op == ir.OpFieldLoad
}

// knowsHeld says whether the function knows what the cell l holds: a write through what was loaded from it is followed to
// that, and has no note.
func (s *state) knowsHeld(l Loc) bool {
	return len(s.elemPointees([]Loc{l})) > 0
}

// noteUnfollowedWriter says that what is written at in, into a writer that was read out of what the caller gave, may not
// reach what the caller put there. A field of a parameter: the callers are told of the write (loadedPointees), but not all
// of them know what the field holds (a setter says nothing of an interface that it stored). A variable that is read through
// a pointer or was captured by a closure: the callers are not told. There is no note where the function knows what is there.
func (s *state) noteUnfollowedWriter(in *sg.Instr, symbol string, v *sg.Value) {
	for _, w := range s.writersPut(loadedValue(v), nil) {
		s.noteWriterSlots(in, symbol, w)
	}
}

// noteWriterSlots is noteUnfollowedWriter of one writer value.
func (s *state) noteWriterSlots(in *sg.Instr, symbol string, v *sg.Value) {
	// a pointer type (*bufio.Writer) is the object itself, which is followed: nothing is lost
	if typ := string(v.Type); !isWriterType(typ) || strings.HasPrefix(typ, "*") {
		return
	}
	for _, l := range s.ifaceSlots(v) {
		if _, given := s.paramRoot[l.Root]; !given || s.knowsHeld(l) {
			continue
		}
		switch {
		case s.isParamField(v, l):
			s.newNote(in, KindUnsupported, writerFieldDetail, symbol)
			return
		// a response is where the data leaves, which the sink at the write reports
		case v.Instr.Op == ir.OpLoad && v.Type != "net/http.ResponseWriter":
			s.newNote(in, KindUnsupported, writerVarDetail, symbol)
			return
		}
	}
}

// loadedValue is v without the conversions from one interface type to another (an io.ReadWriter passed as the io.Writer
// of fmt.Fprint): the slot it was loaded from, and the type of that slot, are those of the value before them.
func loadedValue(v *sg.Value) *sg.Value {
	for v != nil && v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpConvert && v.Instr.IR != nil &&
		v.Instr.IR.Operator == "change_interface" && len(v.Instr.Args) == 1 {
		v = v.Instr.Args[0]
	}
	return v
}

const writerVarDetail = "a write to a writer read through a pointer or from a captured variable: the write is not followed to what the caller put in the variable, so a later read of that object by another name may not have what was written"

const writerFieldDetail = "a write to a writer held in a field of a parameter or a receiver: the write is followed to the variable that a caller put in the field only where rivus sees what was put there (not after a setter, for one), so a later read of that variable may not have what was written"

func isAny(t ir.TypeID) bool { return t == "any" || t == "interface{}" || t == "interface {}" }

func isElemSlot(l Loc) bool { return len(l.Path) > 0 && l.Path[len(l.Path)-1] == ']' }

func isWriterType(typ string) bool {
	return strings.HasSuffix(typ, "Writer") || strings.HasSuffix(typ, "WriteCloser")
}

// sliceElemDests are the places that writing through the elements of the slice v writes: the pointers that were stored in
// it here, or, for a slice of interfaces that is not made here (a parameter, the result of append), what its slots point to.
// alias are the ones of out that are there only because of ptrAlias.
func (s *state) sliceElemDests(v *sg.Value) (out, alias []Loc) {
	elems := s.variadicElems(v)
	for _, e := range elems {
		o, a := s.elemDests(e)
		out, alias = append(out, o...), append(alias, a...)
	}
	if len(elems) == 0 && v != nil && interfaceSlice(string(v.Type)) {
		slots := suffix(s.locs(v), "[]")
		alias = s.elemPointees(slots)
		out = append(suffix(slots, "*"), alias...)
	}
	return out, alias
}

// elemDests are the places that writing through e, an element of a variadic slice, writes. alias are the ones of out that
// are there only because of ptrAlias (besides what writeAlias says of e).
func (s *state) elemDests(e *sg.Value) (out, alias []Loc) {
	out = append(append([]Loc(nil), s.locs(e)...), s.pointeeOfInterface(e)...)
	direct, alias := s.loadedPointees(e)
	return append(append(out, direct...), alias...), alias
}

func interfaceSlice(typ string) bool {
	return typ == "[]any" || typ == "[]interface{}" || typ == "[]interface {}"
}
