package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
)

// placeType is the type of what the cell l holds, by the declared types of the program, as peelType gives it: the steps
// that stand before a field of what it holds ("*" for a reference, "[]" for the elements) and the type that is left.
// ok is false where the types do not tell: a root without a type, a field of a type that is not listed, and a step that
// the type walked to does not have (an interface, a type parameter, a named map, or a path that was cut and then went on).
// steps and base are then those of the last place that the types tell, which l is below. Go only.
func (s *state) placeType(l Loc) (steps []string, base string, ok bool) {
	e := s.eng
	if !s.isGo || e.prog == nil || e.prog.IR == nil || l.Root.V == nil || l.Root.V.Type == "" {
		return nil, "", false
	}
	decls, canon := e.allDeclarations(), e.elemCanon()
	steps, base = peelType(canon.Canon(string(l.Root.V.Type)))
	if len(steps) > 0 && steps[0] == "*" {
		steps = steps[1:] // the location of a reference is what it refers to
	}
	for i := 0; i < len(l.Path); {
		seg, end := segAt(l.Path, i)
		i = end
		switch {
		case seg == "*" && len(steps) > 0 && steps[0] == "*":
			steps = steps[1:]
		case (seg == "[]" || isCellSeg(seg)) && len(pastRefs(steps)) > 0 && pastRefs(steps)[0] == "[]":
			steps = pastRefs(steps)[1:]
		case isFieldSeg(seg) && len(pastRefs(steps)) == 0:
			next, d := decls.Field(base, seg)
			if d != ir.DeclYes {
				return steps, base, false
			}
			steps, base = peelType(canon.Canon(string(next)))
		default:
			return steps, base, false
		}
	}
	return steps, base, true
}

// pastRefs are the steps behind the references that a path need not say: it names a field, or an element, of what a
// pointer points to with or without the "*".
func pastRefs(steps []string) []string {
	for len(steps) > 0 && steps[0] == "*" {
		steps = steps[1:]
	}
	return steps
}

// mayHoldInterface says whether an interface value can be what the cell holds. It cannot where the declared type of the
// cell is a pointer, a slice, a map or an array, nor below a struct that no interface value can be in at any depth (which
// holds for a path that was cut and then went on too: it stays below what the types told). Where the types do not tell, and
// in a captured variable of a closure, it can.
func (s *state) mayHoldInterface(l Loc) bool {
	if strings.Contains(l.Path, "cap:") {
		return true
	}
	steps, base, ok := s.placeType(l)
	if ok && len(steps) > 0 {
		return false
	}
	t := s.eng.allDeclarations()[base]
	return t == nil || !t.NoInterface
}
