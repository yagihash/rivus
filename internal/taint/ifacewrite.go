package taint

import (
	"fmt"
	"os"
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
	if len(direct) == 0 && len(alias) == 0 {
		return out
	}
	return append(append(append([]Loc(nil), out...), direct...), alias...)
}

// writeAlias is ptrAliasLocs with the places that writeLocs adds only because of ptrAlias.
func (s *state) writeAlias(v *sg.Value) map[Loc]bool {
	out := s.ptrAliasLocs(v)
	_, alias := s.assertedPointees(v)
	for _, l := range alias {
		if out == nil {
			out = map[Loc]bool{}
		}
		out[l] = true
	}
	return out
}

// assertedPointees is where v points to when it is a pointer asserted out of an interface that was loaded from a
// container or a struct, through copies, conversions and φ: the cells of the slot, and what ptrAlias says of the slot.
func (s *state) assertedPointees(v *sg.Value) (direct, alias []Loc) {
	var seen map[*sg.Value]bool
	var walk func(v *sg.Value, depth int)
	walk = func(v *sg.Value, depth int) {
		if v == nil || (v.Kind != sg.KResult && v.Kind != sg.KPhi) || v.Instr == nil || depth > 8 || !pointerLike(v) || seen[v] {
			return
		}
		in := v.Instr
		switch in.Op {
		case ir.OpTypeAssert:
			slots := s.ifaceSlots(in.Args[0])
			direct = append(direct, suffix(slots, "*")...)
			alias = append(alias, s.elemPointees(slots)...)
		case ir.OpCopy, ir.OpConvert, sg.OpPhi:
			if seen == nil {
				seen = map[*sg.Value]bool{}
			}
			seen[v] = true
			for _, a := range in.Args {
				walk(a, depth+1)
			}
		}
	}
	walk(v, 0)
	return direct, alias
}

// loadedPointees is where the pointers point to that an interface value was loaded with, out of an element of a container,
// or out of a struct field whose type is a writer or `any` (the two that a model writes through: fmt.Fprint(p.out, x),
// json.Unmarshal(b, h.d)). A field of another interface type is left out: it costs much work in a large program.
func (s *state) loadedPointees(v *sg.Value) []Loc {
	var slots, fields []Loc
	for _, l := range s.ifaceSlots(v) {
		if n := len(l.Path); n > 0 && l.Path[n-1] == ']' {
			slots = append(slots, l)
		} else if fieldPointeesWanted(string(v.Type)) {
			if os.Getenv("RIVUS_EXP_LOG") != "" {
				fmt.Fprintf(os.Stderr, "EXP\t%s\t%s\t%s\n", s.fn.ID, v.Type, l.Path)
			}
			fields = append(fields, l)
		}
	}
	if os.Getenv("RIVUS_EXP") != "local" {
		slots = append(slots, fields...)
		fields = nil
	}
	out := append(suffix(slots, "*"), s.elemPointees(slots)...)
	return append(out, s.elemPointees(fields)...)
}

// fieldPointeesWanted says whether a model's write through an interface loaded from a field of the type typ reaches what
// the pointer in it points to. RIVUS_EXP is temporary: it chooses the variant to measure.
func fieldPointeesWanted(typ string) bool {
	writer := strings.HasSuffix(typ, "Writer") || strings.HasSuffix(typ, "WriteCloser")
	empty := typ == "any" || typ == "interface{}" || typ == "interface {}"
	switch os.Getenv("RIVUS_EXP") {
	case "none":
		return false
	case "all":
		return true
	case "writer":
		return writer
	case "any":
		return empty
	}
	return writer || empty
}

// sliceElemDests are the places that writing through the elements of the slice v writes: the pointers that were stored in
// it here, or, for a slice of interfaces that is not made here (a parameter, the result of append), what its slots point to.
func (s *state) sliceElemDests(v *sg.Value) []Loc {
	var out []Loc
	elems := s.variadicElems(v)
	for _, e := range elems {
		out = append(out, s.locs(e)...)
		out = append(out, s.pointeeOfInterface(e)...)
		out = append(out, s.loadedPointees(e)...)
	}
	if len(elems) == 0 && v != nil && interfaceSlice(string(v.Type)) {
		slots := suffix(s.locs(v), "[]")
		out = append(out, suffix(slots, "*")...)
		out = append(out, s.elemPointees(slots)...)
	}
	return out
}

func interfaceSlice(typ string) bool {
	return typ == "[]any" || typ == "[]interface{}" || typ == "[]interface {}"
}
