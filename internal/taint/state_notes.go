package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// withCutNote is the hop with the access_path_truncated note added (a copy: the hop may be shared with the other
// destinations of a write). Only the hop that goes through a cut path has it: the part below the cut is taken to be
// tainted as well, so a flow that goes on from here may be there only because of the cut. The note says where (the
// function, the root, the path kept: the first levels before the cut), at which depth, and how deep the path was.
// verb is "stored" (the element was put into the cell at the cut path) or "read" (the element was read below it).
func (s *state) withCutNote(w *why, root Root, kept string, fullDepth int, verb string) *why {
	if w == nil || s.fn == nil || hasKind(w.notes(), KindAccessPathTruncated) {
		return w
	}
	c := *w
	c.rare = w.copyRare()
	c.setNotes(appendNote(c.notes(), s.cutNote(root, kept, fullDepth, verb, w.pos.pos())))
	return &c
}

// cutNote is the access_path_truncated note of the hop at pos (withCutNote says what it tells).
func (s *state) cutNote(root Root, kept string, fullDepth int, verb string, pos ir.Pos) *Uncertainty {
	scope := "project"
	if s.fn.Dep {
		scope = "dependency"
	}
	rn := "?"
	if root.V != nil {
		rn = root.V.Name
	}
	if len(kept) > 80 {
		kept = kept[:80] + "..."
	}
	return s.pathNote(KindAccessPathTruncated,
		"an access path was cut at depth "+itoa(s.k())+s.dartDepthNote()+" ("+scope+" function "+s.eng.funcID(s.fn)+"): the value was "+verb+" at "+rn+kept+
			" from "+deepText(fullDepth)+"; what is below the cut is taken to be tainted as well, so the flow from here "+
			"may exist only because of the cut (more flows than there are, never fewer)", pos)
}

// cellWidenedDetail is the note on a hop that put an element into a cell that already held more than maxCellElems
// symbolic elements (targetOf): the part of the parameter it stood for is dropped, and the whole of it is stored.
var cellWidenedDetail = "cell_widened: a place held more than " + itoa(maxCellElems) + " parts of parameters, so the part the value came from was dropped and the whole of the parameter is taken to be there: the flow from here may exist only because of the merge (more flows than there are; the part of a captured value is not in the whole, so flows can be lost too)"

// withCellWidenedNote is the hop with the depth_limit note of cellWidenedDetail added (a copy, as withCutNote). Only a
// hop whose element was widened has it; the flows that go on from the cell go through that hop.
func (s *state) withCellWidenedNote(w *why) *why {
	if w == nil || s.fn == nil || slices.ContainsFunc(w.notes(), func(u *Uncertainty) bool { return u.Detail == cellWidenedDetail }) {
		return w
	}
	c := *w
	c.rare = w.copyRare()
	c.setNotes(appendNote(c.notes(), s.pathNote(KindDepthLimit, cellWidenedDetail, w.pos.pos())))
	return &c
}

// saysWidened says whether the note says that the value was widened where it is: the flow may exist only because of
// that. It is what markWidened is on a path that is read.
func saysWidened(u *Uncertainty) bool {
	return u.Kind == KindAccessPathTruncated || u.Kind == KindDepthLimit && (u.Detail == outWidenedDetail || u.Detail == cellWidenedDetail)
}

func deepText(n int) string {
	if n > 0 {
		return "a path " + itoa(n) + " levels deep"
	}
	return "a longer path"
}

// pathNote is an uncertainty that belongs to one hop of a path. It is shown
// with the findings whose path contains the hop, not in the program-level
// list: "container_element_imprecision" only matters where it influenced a
// result.
func (s *state) pathNote(kind, detail string, pos ir.Pos) *Uncertainty {
	u := newUncertainty(kind, detail, "")
	u.Func = s.eng.funcID(s.fn)
	u.pos = pos
	return u
}

func hasKind(notes []*Uncertainty, kind string) bool {
	for _, n := range notes {
		if n.Kind == kind {
			return true
		}
	}
	return false
}

// appendNote adds a note without touching the slice other hops share.
func appendNote(notes []*Uncertainty, u *Uncertainty) []*Uncertainty {
	if u == nil {
		return notes
	}
	return append(append([]*Uncertainty(nil), notes...), u)
}

// hasElementSegment reports whether the path goes through an element that is not told apart: "[]" (any element), a map key cell
// or a channel. A constant index "[k]" is not one: the cell of the element k is its own (elemidx.go).
func hasElementSegment(p string) bool {
	p = untagged(p) // a kind tag says which value, and the struct is one object (kindtag.go)
	// a cell of a constant key of a map (mapkeycells.go) says which key, not that no other write is over it: it keeps the note
	return strings.Contains(p, "/[]") || strings.HasSuffix(p, "/[k]") || strings.Contains(p, "/[k]/") || strings.Contains(p, "/"+keySegPrefix)
}

// withContainerNote marks a hop that moves data in or out of the elements of
// a slice, array, map or channel that are not told apart, and writes through
// aliases of the container are not followed. read is the place the hop reads
// ("" when there is none): a read of any element ("[]") that finds the cell of
// a "[k]" is a union of the elements, so it has the note, while a read of "[k]"
// that finds the cell "[k]" (the same element) and a copy of the whole container
// that keeps its "[k]" have none.
func (s *state) withContainerNote(w *why, read, from, to string) *why {
	if strings.Contains(s.fn.ID, "::") {
		// the cell of a constant key of a Rust map holds what one key is (mapkeycells.go): a hop that moves a value in or out of it is exact
		return s.withContainerNoteBy(w, read, from, to, rustElementSegment)
	}
	return s.withContainerNoteBy(w, read, from, to, hasElementSegment)
}

// rustElementSegment is hasElementSegment without the cells of constant keys (mapkeycells.go).
func rustElementSegment(p string) bool {
	return strings.Contains(p, "/[]") || strings.HasSuffix(p, "/[k]") || strings.Contains(p, "/[k]/")
}

// withMapCellNote is withContainerNote for a hop of a model's cell of a map (argN[k], argN[argM], argN[]). In Rust those cells are told
// apart as the model says (mapkeycells.go, modelCell): the cell of a constant key and the cell of the keys hold what one key or all
// the keys are, so a hop that moves a value in or out of them is exact; only "[]" (any key: a key that is not a constant) is a place
// where the elements are not told apart.
func (s *state) withMapCellNote(w *why, read, from, to string) *why {
	if strings.Contains(s.fn.ID, "::") {
		return s.withContainerNoteBy(w, read, from, to, func(p string) bool { return strings.Contains(p, "/[]") })
	}
	return s.withContainerNote(w, read, from, to)
}

func (s *state) withContainerNoteBy(w *why, read, from, to string, isElem func(string) bool) *why {
	if w == nil || hasKind(w.notes(), KindContainerImprecision) || !(isElem(read) || isElem(from) || isElem(to)) {
		return w
	}
	w.setNotes(appendNote(w.notes(), s.pathNote(KindContainerImprecision,
		"the elements of the container are not told apart, and writes through other references to it are not followed", w.pos.pos())))
	return w
}

// indexModelReadNote is the note of a load through the result of an index call that a model stands for (Rust's
// std::ops::Index::index and IndexMut::index_mut, which a project's own container type and a map are read through). The model says
// that the result is the storage of the container it was given, whole: which element the index names is not known, so what is read
// is any element of it. Where the cells below hold the elements apart ("[k]", elemidx.go), that is a read of any element that finds
// them: a union of the elements, which has the container_element_imprecision note (withContainerNote has it for a read of "[]").
// A Vec is read through the model too, and is written whole (`push`, `vec![..]`) as well as by element, so whatever is found for it
// has the note.
func (s *state) indexModelReadNote(in *sg.Instr, src []Loc) *Uncertainty {
	call := indexModelCall(in.Args[0])
	if call == nil {
		return nil
	}
	isVec := indexOfVec(call)
	for _, l := range src {
		for _, f := range s.collect(l) {
			// A Vec is written whole (`push`, `vec![..]`) as well as by element, and the index names one element of it: whatever
			// the read finds is of any element, so it has the note. (A project's own container over an array keeps the rule of
			// elements: its writes are by element, and an exact read of the one it wrote is not a union.)
			if isVec || foundIsElementOfIndex(call, f) {
				return s.pathNote(KindContainerImprecision, indexModelDetail, in.Pos)
			}
		}
	}
	return nil
}

// indexOfVec reports whether the index call is on a Vec. A Vec is written whole as well as by element, so a model that reads the
// result of the index call (`xs[i].clone()`: String::clone of the reference) reads any element of it, with the note, as the load does.
func indexOfVec(call *sg.Instr) bool {
	return len(call.Args) > 0 && isVecType(call.Args[0].Type)
}

// mapMadeOfElements reports whether the call makes a map (Rust's `HashMap::from([(k, v), ..])`) of what it found in the cells of
// the elements of an array: the map holds them in one place, so the elements are not told apart from here on
// (fixed case: testdata/rust-flow/src/container_note.rs, map_from_elements).
func mapMadeOfElements(in *sg.Instr, f found) bool {
	return in.Callee != nil && in.Callee.Symbol == "std::convert::From::from" && len(in.Dsts) > 0 && isMapType(in.Dsts[0].Type) && isPairArray(in.Args) && foundIsElementOfIndex(nil, f)
}

// isPairArray says whether the first argument is an array of pairs (`[(K, V); N]`): `HashMap::from(m)` of a map is the identity
// conversion, which makes no map of pairs.
func isPairArray(args []*sg.Value) bool {
	return len(args) > 0 && strings.HasPrefix(string(args[0].Type), "[(")
}

// mapMadeOfPairs reports whether the flow is the one of a call that makes a map of a sequence of pairs (Rust's `HashMap::from([(k, v)])`,
// `.collect::<HashMap<_, _>>()`, `HashMap::from_iter`): what the pairs carry goes to the whole map ("[]" and "[k]", whichever of them
// is read), as the models of the iterators say only that the result is made of the argument and a read of the keys or of the values
// finds nothing at the root of the map. The key and the value of a pair are not told apart (an over-approximation, with the note).
func mapMadeOfPairs(in *sg.Instr, from model.Selector, to model.Selector) bool {
	if in.Callee == nil || len(in.Dsts) == 0 || !isMapType(in.Dsts[0].Type) || to.Kind != model.SelResult || to.Cell != "" || to.Field != "" || from.Cell != "" {
		return false
	}
	switch in.Callee.Symbol {
	case "std::convert::From::from":
		return isPairArray(in.Args)
	case "std::iter::Iterator::collect", "std::iter::FromIterator::from_iter":
		return true
	}
	return false
}

// isVecType reports whether the type is Rust's Vec, or a reference to one.
func isVecType(t ir.TypeID) bool {
	return strings.HasSuffix(string(t), "vec::Vec")
}

// isMapType reports whether the type is a map of Rust's std (HashMap, BTreeMap), or a reference to one.
func isMapType(t ir.TypeID) bool {
	return strings.HasSuffix(string(t), "collections::HashMap") || strings.HasSuffix(string(t), "collections::BTreeMap")
}

// foundIsElement reports whether the element was found in the cell of one element of a container ("[k]"), or is one.
func foundIsElement(f found) bool {
	return hasIdxSeg(f.Cell.Path) || hasIdxSeg(f.E.Path())
}

// foundIsElementOfIndex is foundIsElement for what an index call (nil: none) handed back. The cell of a constant key of a map is the one
// element that a lookup by that same constant names, so it is not a union of the elements (mapkeycells.go): only the cells of an
// array's elements ("[k]") are, and the cells of a map's keys where the lookup is by a key that is not a constant.
func foundIsElementOfIndex(call *sg.Instr, f found) bool {
	if call != nil && len(call.Args) > 1 && constKeySeg(throughCopies(call.Args[1])) != "" && len(call.Args[0].Type) > 0 && isMapType(call.Args[0].Type) {
		return hasNumericIdxSeg(f.Cell.Path) || hasNumericIdxSeg(f.E.Path())
	}
	return foundIsElement(f)
}

// hasNumericIdxSeg reports whether the path has the "[k]" of an array's element (not a cell of a key of a map).
func hasNumericIdxSeg(p string) bool {
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		if isIdxSeg(seg) {
			return true
		}
		i = end
	}
	return false
}

// indexModelCall is the call of an index that a model stands for whose result the value is (through copies, and through the fields of
// the element it refers to: `xs[i].f`), or nil. A constant index is not an exception: a Vec has no cell per "[k]", so the cell a field
// read finds cannot be told to belong to the element the index names.
func indexModelCall(v *sg.Value) *sg.Instr {
	for i := 0; i < 8 && v != nil && v.Instr != nil; i++ {
		c := v.Instr
		switch {
		case c.Op == ir.OpCopy && len(c.Args) == 1:
			v = c.Args[0]
		case c.Op == ir.OpAddrOf && len(c.Args) == 1 && onlyFieldSteps(c.IR.Path):
			// `xs[i].v`: the field of the element that the index call hands back a reference to
			v = c.Args[0]
		case c.Op == ir.OpCall && c.Callee != nil && (c.Callee.Symbol == symIndexModel || c.Callee.Symbol == symIndexMutModel):
			return c
		default:
			return nil
		}
	}
	return nil
}

// onlyFieldSteps reports whether a path names fields only (it has no index step, which would name another element).
func onlyFieldSteps(path []ir.Step) bool {
	for _, st := range path {
		if st.Kind != ir.StepField {
			return false
		}
	}
	return len(path) > 0
}

const (
	symIndexModel    = "std::ops::Index::index"
	symIndexMutModel = "std::ops::IndexMut::index_mut"

	indexModelDetail = "the elements of the container are not told apart, and writes through other references to it are not followed"
)

// dartDepthNote says what the depth of a Dart function of the project is besides s.k() (dartTrunc).
func (s *state) dartDepthNote() string {
	if s.dartDeep() {
		return " (4 where the path has no closure-captured step, not counting the pointer steps)"
	}
	return ""
}
