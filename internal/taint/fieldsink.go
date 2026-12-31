package taint

import (
	"fmt"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A sink that names a part of its value (model.SinkPart) is reached by
// the taint that is in that part (a sure finding), and by the taint that may be in it but is not told
// apart from the rest of the value (a finding with the uncertainty field_imprecision). The taint that is
// in a field beside it is not a flow to the sink.

// partKind is how a cell of a value relates to the field a sink names.
type partKind int

const (
	partNone  partKind = iota // a field beside the one named (or below a name that is not the one)
	partBelow                 // the field named, or below it
	partAbove                 // the value as a whole, or a part that holds the field named: the field is not told
)

// transparentStep is a step of an access path that is no field name: the pointer behind a field, or
// that an interface holds, and an element of a container. The names a model writes are matched against
// the path with these steps left out.
func transparentStep(seg string) bool {
	return seg == "*" || strings.HasPrefix(seg, "[") || seg == model.ContentStep
}

// matchParts matches the names of a field (the part of a sink) against the path of a cell, relative to
// the value the sink reads (rel: "/Task/*/MessageType"). The names are a subsequence of the path: the
// steps that are no names may stand between them, the names of the path may not be left out. When the
// path is only the first names (or none), the cell holds more than the field: rest is the names left.
func matchParts(names []string, rel string) (kind partKind, rest []string) {
	i := 0
	for _, seg := range strings.Split(rel, "/") {
		if seg == "" {
			continue
		}
		if i == len(names) {
			return partBelow, nil
		}
		switch {
		case seg == names[i], names[i] == "[]" && isCellSeg(seg):
			// "[]" names any element, so each "[k]" (elemidx.go)
			i++
		case transparentStep(seg):
		default:
			return partNone, nil
		}
	}
	if i == len(names) {
		return partBelow, nil
	}
	return partAbove, names[i:]
}

// checkPart checks one part of a sink: the field named below the value of an argument or the receiver.
func (s *state) checkPart(cc *callCtx, site *sites.Site, p model.SinkPart) {
	var v *sg.Value
	switch {
	case p.Recv:
		v = cc.recv
	case p.Arg != nil && *p.Arg < len(cc.argv()):
		v = cc.argv()[*p.Arg] // a place among the operands (sites.SinkPartsAt)
	}
	if v == nil {
		return
	}
	r := fieldReader{symbol: site.Symbol, who: "the sink " + site.Symbol, what: "the sink", unusedIfDeclared: true}
	for _, h := range s.readField(cc.in, r, v, p.Field, model.FieldNames(p.Field)) {
		s.reach(site, h.found, cc.in, h.note, strings.Join(h.rest, "."))
	}
}

// fieldReader is who reads a field, as the notes of the read say it: a sink that names a part (checkPart) or a flow of a
// model that starts at a field (applyFlows).
type fieldReader struct {
	symbol, who, what string
	// byType: the names are also held to the fields that the type of the value declares (Engine.undeclaredField)
	byType bool
	// standard: the names are of a move of a standard library model of rivus (model.Flow.Standard), which are not looked
	// for in the program, as in fieldDests
	standard bool
	// declared: the names are held to the declared types alone, not to the names that the program uses (a sink of an
	// assignment)
	declared bool
	// unusedIfDeclared: a name that no instruction of the program uses is read as a field where the declared types have
	// the whole path (declaredField; a sink that names a part)
	unusedIfDeclared bool
}

// fieldHit is a value that a read of a field finds. note is the uncertainty of one that may not be in the field. rest are
// the names that are still to be read below the element: of a parameter, which only the caller can tell, and of a
// source, which is not told apart there.
type fieldHit struct {
	found
	note *Uncertainty
	rest []string
}

// readField is the one read of a field that a model names below a value (field as written, names its steps).
func (s *state) readField(in *sg.Instr, r fieldReader, v *sg.Value, field string, names []string) []fieldHit {
	var out []fieldHit
	locs := s.locs(v)
	why := ""
	switch {
	case r.standard:
	case r.declared:
		if typ, name, ok := s.eng.undeclaredField(v.Type, names); ok {
			why = fmt.Sprintf("but %s declares no field %s", typ, name)
		}
	case r.unusedIfDeclared && s.declaredField(v.Type, names):
	default:
		why = s.unresolvedField(v.Type, names, r.byType)
	}
	if why != "" {
		// A misspelling, a field that was renamed or one of another type. Nothing could be told apart by
		// it: the value is read whole, and the rule says so.
		note := s.newNote(in, KindFieldUnresolved,
			fmt.Sprintf("%s names the field %s, %s: %s reads the value whole", r.who, field, why, r.what), r.symbol)
		for _, f := range s.flatten(locs) {
			out = append(out, fieldHit{found: f, note: note})
		}
		return out
	}
	opaque := s.touchedByOpaque(v, in)
	for _, l := range locs {
		for _, f := range s.collect(l) {
			kind, rest := partAbove, names
			if lp, _ := normPath(l.Path); pathDepth(f.Cell.Path) >= pathDepth(lp) { // not a cell that holds the location whole
				kind, rest = matchParts(names, f.Rel)
			}
			switch kind {
			case partBelow:
				out = append(out, fieldHit{found: f})
			case partAbove:
				if f.E.Kind == Param {
					// the caller says what is in the field
					out = append(out, fieldHit{found: f, rest: rest})
				} else {
					out = append(out, fieldHit{found: f, rest: rest, note: s.fieldNote(in.Pos, r.what, field, s.whyUnsure(f.Cell.Path), f.Cell.Path)})
				}
			}
			if opaque && !(kind == partAbove && f.E.Kind != Param) {
				// a function that is not read had the value: it may have moved the taint into the field
				out = append(out, fieldHit{found: f, note: s.fieldNote(in.Pos, r.what, field, "opaque_callee", f.Cell.Path)})
			}
		}
	}
	return out
}

// whyUnsure says why the cell that holds a field the sink names does not tell it: the value is a
// container's element, the path was cut at K steps, or the value was tainted as a whole.
func (s *state) whyUnsure(cellPath string) string {
	switch {
	case hasElementSegment(cellPath) || hasIdxSeg(untagged(cellPath)):
		return "element"
	case strings.Count(cellPath, "/") >= s.k():
		return "path_limit"
	}
	return "whole_value"
}

// fieldNote is the uncertainty of a sink that read a field that is not told apart.
func (s *state) fieldNote(pos ir.Pos, reader, field, why, cell string) *Uncertainty {
	return s.pathNote(KindFieldImprecision,
		fmt.Sprintf("why: %s; %s reads the field %s of the value, and the taint is at %q, where the fields are not told apart", why, reader, field, cell), pos)
}

// touchedByOpaque reports whether the value (or what it points to) was given to a function that the
// analysis has neither the body nor a model of: it may have changed any part of it.
func (s *state) touchedByOpaque(v *sg.Value, self *sg.Instr) bool {
	if len(s.opaque) == 0 {
		return false
	}
	for _, l := range s.locs(v) {
		if s.markedByOther(l.Root, self) {
			return true
		}
	}
	for _, l := range s.pointeeOfInterface(v) {
		if s.markedByOther(l.Root, self) {
			return true
		}
	}
	return false
}

// multiMark is the marker of a root that was marked by more than one instruction (or by a read of a marked cell).
var multiMark = &sg.Instr{}

// markedByOther reports whether the root was marked by an instruction other than self. A call that is neither
// read nor modelled marks what it was given after it was looked at, as a sink: a sink does not see its own mark,
// or every sink of a function that is not read would be reported by what it was given.
func (s *state) markedByOther(r Root, self *sg.Instr) bool {
	return s.opaque[r] && s.opaqueBy[r] != self
}

// markSig is the part of the signature of a call that the marks make: a call is looked at again when a mark that
// it does not see as its own was made on a cell it reads, whatever order the instructions are looked at in.
func (s *state) markSig(v *sg.Value, self *sg.Instr) int {
	if len(s.opaque) == 0 {
		return 0
	}
	n := 0
	for _, l := range s.locs(v) {
		if s.markedByOther(l.Root, self) {
			n++
		}
	}
	for _, l := range s.pointeeOfInterface(v) {
		if s.markedByOther(l.Root, self) {
			n++
		}
	}
	return n
}

// setMark records that by marked the root; a second, different marker makes it multiMark. It reports a change.
func (s *state) setMark(r Root, by *sg.Instr) {
	if !s.opaque[r] {
		if s.opaque == nil {
			s.opaque = map[Root]bool{}
			s.opaqueBy = map[Root]*sg.Instr{}
		}
		s.opaque[r] = true
		s.opaqueBy[r] = by
		s.changed = true
		// what was read of the memory with "[k]" is read as any element from now on (collect). collectMemo is not cleared: it
		// lives for one application of a summary, and the marks of that application are made (markOpaque, over sum.Opaque)
		// before its first collect; no other path of an application marks (copyLocs and carryOpaque are not called there)
		for l := range s.collectCache {
			if l.Root == r && hasIdxSeg(l.Path) {
				delete(s.collectCache, l)
			}
		}
		return
	}
	if s.opaqueBy[r] != by && s.opaqueBy[r] != multiMark {
		s.opaqueBy[r] = multiMark
		s.changed = true
	}
}

// noteOpaque remembers the values that a call that is neither read nor modelled was given and that it
// may change: what they point to, an interface that holds a pointer, a struct that holds references. It
// adds no taint: the only thing that reads it is a sink that names a part (touchedByOpaque).
func (s *state) noteOpaque(cc *callCtx) {
	for _, v := range cc.argv() {
		s.markOpaque(v, cc.in)
		s.noteHad(v, cc.in)
	}
}

// markOpaque marks the memory that the value gives a function that is not read: see noteOpaque.
func (s *state) markOpaque(v *sg.Value, by *sg.Instr) {
	if v == nil {
		return
	}
	switch v.Class {
	case ir.ClassPointer, ir.ClassContainer, ir.ClassInterface, ir.ClassStruct:
	default:
		return
	}
	roots := append(append([]Loc(nil), s.locs(v)...), s.pointeeOfInterface(v)...)
	for _, l := range roots {
		s.setMark(l.Root, by)
	}
}

// opaqueParams are the parameters of the function whose memory a function that is not read had: the summary says
// it, and a caller marks what it passed (applySummary), as the call had been made there.
func (s *state) opaqueParams() []int {
	var out []int
	for r := range s.opaque {
		if idx, ok := s.paramRoot[r]; ok {
			out = append(out, idx)
		}
	}
	sort.Ints(out)
	return out
}

// carryOpaque makes a read of a memory cell that a function that is not read had (noteOpaque) carry the mark to
// the value that is made of it: the mark is on the cell (the variable, what the address points to), and a copy of
// the variable by value (the argument of a sink that takes the structure by value) is made of the same memory. A
// value that is not a structure (a string, a number) is no place for a part of a structure to be moved to, and a
// pointer is the same cell (locs), so only the values that hold fields are marked.
func (s *state) carryOpaque(src []Loc, dst []Loc) {
	var by *sg.Instr
	for _, l := range src {
		if s.opaque[l.Root] {
			if by == nil {
				by = s.opaqueBy[l.Root]
			} else if by != s.opaqueBy[l.Root] {
				by = multiMark
			}
		}
	}
	if by == nil {
		return
	}
	for _, d := range dst {
		if d.Path != "" || d.Root.V == nil || d.Root.Idx >= 0 {
			continue
		}
		switch d.Root.V.Class {
		case ir.ClassStruct, ir.ClassContainer, ir.ClassInterface:
			// the origin of the mark goes with it: a copy that was made for a sink that was the marker itself
			// is marked by another when the cell it was read from was
			s.setMark(d.Root, by)
		}
	}
}

// unknownFieldNames are the names (of the field a sink names) that no instruction of the program uses as
// a field: a field that is neither read nor written anywhere cannot be where taint is. "[]" is no name.
func (e *Engine) unknownFieldNames(names []string) []string {
	e.fieldNamesOnce.Do(func() {
		e.fieldNames = map[string]bool{}
		for _, fn := range e.prog.Funcs {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					if in.IR == nil {
						continue
					}
					if in.IR.Field != "" {
						e.fieldNames[in.IR.Field] = true
					}
					for _, st := range in.IR.Path {
						if st.Kind == ir.StepField {
							e.fieldNames[st.Field] = true
						}
					}
				}
			}
		}
	})
	var bad []string
	for _, n := range names {
		if n != "[]" && !e.fieldNames[n] {
			bad = append(bad, n)
		}
	}
	return bad
}
