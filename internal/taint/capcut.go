package taint

import (
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/yagihash/rivus/internal/ir"
)

// A write that a callee makes through a closure, deep in a field of a field, is cut at depth -k, and the step of the captured
// object that tells where it goes is below the cut (capCutMirror). The cut loses what was below it, so a state remembers the
// name of the last field that the cut dropped (cutNames), the output of the summary carries it (OutElem.CutNames), and
// capCutMirror writes only to the captured objects whose class has a field of that name: `st.last = msg` in a closure is not
// a write to the `limit` of the guard that was captured next to it.
//
// A name says which closure's write it came from when the part the cut dropped went through the step of one (qualifyName): the
// write of a summary that is applied to a call that may reach several closures (`h(m)` of a route table) carries the names of all
// of them, and `name` written by one closure must not narrow what another captured. capCutMirror takes the names of the closure whose
// objects it writes to (namesOfClosure). A cut of an element that a callee had cut already (the summary of a caller above) keeps the
// names of the callee's cut (inCutNames): they are below what the second cut drops, and a cut that drops only `*` or `[]` would
// otherwise turn them into "", which narrows nothing.
//
// An empty name stands for a cut that dropped no field to name (an element, a captured variable, a path that is not a
// field): the write may be to anything that was captured, as before the names were kept.

// cutName is the name of the last field among the steps that a cut dropped (full is the path before the cut, kept the path after it). It
// is "" when there is none.
func cutName(full, kept string) string {
	if len(full) <= len(kept) {
		return ""
	}
	// no strings.Split: this runs for every cut write, and the last field is found from the end
	rest := full[len(kept):]
	for {
		i := strings.LastIndexByte(rest, '/')
		if seg := rest[i+1:]; isFieldSeg(seg) {
			return seg
		}
		if i < 0 {
			return ""
		}
		rest = rest[:i]
	}
}

// closureOfCut is the closure whose captured values the dropped part is in, as capBase writes it ("cap:<hash>"): the one whose step
// ("cap:<hash>:<i>") the dropped part goes through, or, when it goes through none, the last one of the kept path (the steps of captured
// values do not count in the depth, so a cut may fall below them). It is "" when there is none, and when the dropped part goes
// through two (a closure inside the closure: the field belongs to what the inner one captured, and says nothing of the outer one).
func closureOfCut(full, kept string) string {
	if len(full) <= len(kept) {
		return ""
	}
	// no strings.Split and no slice: only the first closure and whether there is a second are needed
	var first string
	n := 0
	for rest := full[len(kept):]; ; {
		i := strings.IndexByte(rest, '/')
		seg := rest
		if i >= 0 {
			seg = rest[:i]
		}
		if b, ok := capBaseOfStep(seg); ok {
			if n == 0 {
				first = b
			}
			n++
		}
		if i < 0 {
			break
		}
		rest = rest[i+1:]
	}
	if n == 0 {
		// the last captured step of the kept path
		for rest := kept; n == 0; {
			i := strings.LastIndexByte(rest, '/')
			if b, ok := capBaseOfStep(rest[i+1:]); ok {
				first, n = b, 1
			}
			if i < 0 {
				break
			}
			rest = rest[:i]
		}
	}
	if n != 1 {
		return ""
	}
	return first
}

// capBaseOfStep is the closure that the step seg names, when it is a step of a captured value ("cap:<hash>:<i>").
func capBaseOfStep(seg string) (string, bool) {
	if !strings.HasPrefix(seg, "cap:") {
		return "", false
	}
	if j := strings.LastIndex(seg, ":"); j > len("cap:") {
		return seg[:j], true
	}
	return "", false
}

// closureSep joins a field name and the closure that the write came from; a field name has no "@".
const closureSep = "@"

// qualifyName is the name of a field of a write that went through the closure (a base made by capBase). Without a field or without a
// closure the name is the field's.
func qualifyName(field, closure string) string {
	if field == "" || closure == "" {
		return field
	}
	return field + closureSep + closure
}

// splitName undoes qualifyName.
func splitName(n string) (field, closure string) {
	if i := strings.Index(n, closureSep); i >= 0 {
		return n[:i], n[i+1:]
	}
	return n, ""
}

// fieldNames are the field names of names, without the closures, sorted and without repeats.
func fieldNames(names []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range names {
		f, _ := splitName(n)
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out
}

// namesOfClosure are the field names that apply to the objects that the closure (a base made by capBase) captured: the names of its
// own writes and the ones that came through no closure. applies is false when names has some and none of them is for the closure: a
// write that went only through other closures says nothing about this one's objects.
func namesOfClosure(names []string, closure string) (fields []string, applies bool) {
	if len(names) == 0 {
		return nil, true
	}
	for _, n := range names {
		f, c := splitName(n)
		if c == "" || c == closure {
			fields = append(fields, f)
		}
	}
	return fieldNames(fields), len(fields) > 0
}

// isFieldSeg says whether a step names a field: not an element ("*", "[]", "[k]"), not a captured value (/cap:), not a view.
func isFieldSeg(seg string) bool {
	if seg == "" || seg == "*" || seg == "[]" || strings.HasPrefix(seg, "cap:") || strings.HasPrefix(seg, "[") {
		return false
	}
	c := seg[0]
	return c >= utf8.RuneSelf || c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// noteCut records the name that the cut of the write at full to kept dropped (Dart only: the captured objects of the closures that
// capCutMirror writes to are the ones of its function values).
func (s *state) noteCut(full, kept string, root Root, e Elem) {
	if s.fn == nil || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart {
		return
	}
	if s.cutNames == nil {
		s.cutNames = map[cutKey]map[string]bool{}
		s.cutCells = map[Loc]bool{}
	}
	l := Loc{root, kept}
	s.cutCells[l] = true
	k := cutKey{l, e}
	m := s.cutNames[k]
	if m == nil {
		m = map[string]bool{}
		s.cutNames[k] = m
	}
	if _, names := splitCut(s.inCutNames); len(names) > 0 {
		// the element was cut before it came here: what that cut dropped is below what this one drops, and is the last field
		for _, n := range names {
			m[n] = true
		}
		return
	}
	m[qualifyName(cutName(full, kept), closureOfCut(full, kept))] = true
}

// passedOn stands among the names of a write (OutElem.CutNames) for "a callee cut this write". It names no field and narrows
// nothing (splitCut): it is there because a function that passes such a write on does not keep the names at every depth, and
// capCutMirror must not take the write for one that nothing cut.
const passedOn = "!"

// splitCut says whether the names of a write say that it was cut, and gives the names that narrow where it goes (nil: none).
func splitCut(names []string) (cut bool, fields []string) {
	if !slices.Contains(names, passedOn) {
		return len(names) > 0, names
	}
	for _, n := range names {
		if n != passedOn {
			fields = append(fields, n)
		}
	}
	return true, fields
}

// noteWritten records how the write of t, asked for at l, was cut: here, by the callee whose summary is applied, or not at all.
func (s *state) noteWritten(l Loc, t target) {
	_, names := splitCut(s.inCutNames)
	switch {
	case t.trunc:
		s.noteCut(l.Path, t.loc.Path, l.Root, t.e)
	case len(names) > 0 && s.dartDeep():
		// the callee cut the write and this function keeps it (its depth is deeper: dartTrunc): the cell carries the names
		// that the callee's cut dropped, as when this function cuts it too (capCutMirror narrows by them)
		s.noteCut(t.loc.Path, t.loc.Path, l.Root, t.e)
	default:
		s.noteUncut(t.loc, t.e)
	}
	if len(s.inCutNames) > 0 {
		if s.passedCut == nil {
			s.passedCut = map[cutKey]bool{}
		}
		s.passedCut[cutKey{t.loc, t.e}] = true
	}
}

// noteUncut records that e was written to l whole (not cut), when l is as deep as a cut path: a cut write of the same element to the
// same cell must not narrow this one, so the names of the cell carry "" (cutNamesOf).
func (s *state) noteUncut(l Loc, e Elem) {
	if s.fn == nil || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart || pathDepth(l.Path) < s.k() {
		return
	}
	if s.uncutKeys == nil {
		s.uncutKeys = map[Loc]*uncutElems{}
	}
	u := s.uncutKeys[l]
	if u == nil {
		u = &uncutElems{}
		s.uncutKeys[l] = u
	}
	u.add(e)
}

// uncutElems are the elements written whole to one cell. A cell holds a few of them: they are kept in a slice, and in a set only
// when they are many, so that the many cells of a wide value make one small record each, not one map entry for each element.
type uncutElems struct {
	few  []Elem
	many map[Elem]struct{}
}

const uncutFew = 8

func (u *uncutElems) has(e Elem) bool {
	if u == nil {
		return false
	}
	if u.many != nil {
		_, ok := u.many[e]
		return ok
	}
	for _, x := range u.few {
		if x == e {
			return true
		}
	}
	return false
}

func (u *uncutElems) add(e Elem) {
	if u.has(e) {
		return
	}
	if u.many != nil {
		u.many[e] = struct{}{}
		return
	}
	if len(u.few) < uncutFew {
		u.few = append(u.few, e)
		return
	}
	u.many = make(map[Elem]struct{}, 2*uncutFew)
	for _, x := range u.few {
		u.many[x] = struct{}{}
	}
	u.many[e] = struct{}{}
	u.few = nil
}

// cutKey is an element at a cell that a write was cut to.
type cutKey struct {
	l Loc
	e Elem
}

// cutNamesOf are the names of the cut writes of the element e to the cell l, sorted: "" among them says that one of them named no
// field. Nothing says the write was not cut. An element that is not found although its cell was cut (it is made of another one: see
// elemsOf) is given "": it may be anywhere.
func (s *state) cutNamesOf(l Loc, e Elem) []string {
	names := s.namesCutAt(l, e)
	if s.passedCut[cutKey{l, e}] {
		return unionNames(names, []string{passedOn})
	}
	return names
}

// namesCutAt are the names that the cuts of the write of e to l in this function give it (cutNamesOf).
func (s *state) namesCutAt(l Loc, e Elem) []string {
	m := s.cutNames[cutKey{l, e}]
	if len(m) > 0 && s.uncutKeys[l].has(e) {
		m = map[string]bool{"": true}
	}
	if len(m) == 0 {
		if s.cutCells[l] {
			return []string{""}
		}
		return nil
	}
	out := make([]string, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// unionNames is the sorted union of two sets of names.
func unionNames(a, b []string) []string {
	if len(b) == 0 {
		return a
	}
	if len(a) == 0 {
		return b
	}
	m := map[string]bool{}
	for _, n := range a {
		m[n] = true
	}
	for _, n := range b {
		m[n] = true
	}
	out := make([]string, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// fieldIndex is the fields that the instructions of the program use on a value of each type.
type fieldIndex struct {
	once   sync.Once
	byType map[ir.TypeID]map[string]bool
	mu     sync.Mutex
	// related: for a type, the field names of the types related to it (itself, subtypes, supertypes); nil when there are none.
	related map[ir.TypeID]map[string]bool
	known   map[ir.TypeID]bool
}

// relatedFields are the names of the fields that the instructions use on a value of ty or a related type, and whether there is such
// a type. Each answer is kept: IsSubtype over every type is not asked again.
func (e *Engine) relatedFields(ty ir.TypeID) (map[string]bool, bool) {
	f := &e.fields
	f.mu.Lock()
	defer f.mu.Unlock()
	if k, ok := f.known[ty]; ok {
		return f.related[ty], k
	}
	if f.known == nil {
		f.known = map[ir.TypeID]bool{}
		f.related = map[ir.TypeID]map[string]bool{}
	}
	var names map[string]bool
	known := false
	for t, fs := range f.byType {
		if t != ty && !e.prog.IR.IsSubtype(t, ty) && !e.prog.IR.IsSubtype(ty, t) {
			continue
		}
		known = true
		if names == nil {
			names = map[string]bool{}
		}
		for n := range fs {
			names[n] = true
		}
	}
	f.known[ty] = known
	f.related[ty] = names
	return names, known
}

// hasField says whether the object at t may have a field named one of names: it does when there is no name (the write was not cut),
// when a name is "", when the root is not a
// value of a type that the instructions read or write a field of (or one of its related types), or when t is below the root.
func (s *state) hasField(t Loc, names []string) bool {
	if len(names) == 0 || t.Path != "" || t.Root.V == nil || t.Root.V.Type == "" {
		return true
	}
	for _, n := range names {
		if n == "" {
			return true
		}
	}
	e := s.eng
	e.fields.once.Do(func() {
		e.fields.byType = map[ir.TypeID]map[string]bool{}
		for _, fn := range e.prog.Funcs {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					if in.IR == nil || in.IR.Field == "" || (in.Op != ir.OpFieldLoad && in.Op != ir.OpFieldStore) || len(in.Args) == 0 || in.Args[0] == nil {
						continue
					}
					ty := in.Args[0].Type
					if e.fields.byType[ty] == nil {
						e.fields.byType[ty] = map[string]bool{}
					}
					e.fields.byType[ty][in.IR.Field] = true
				}
			}
		}
	})
	fs, known := e.relatedFields(t.Root.V.Type)
	if !known {
		return true
	}
	for _, n := range names {
		if fs[n] {
			return true
		}
	}
	return false
}
