package taint

import (
	"maps"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Values of different kinds that go into one container (frames, messages) are told apart by the constant in their kind field,
// also through the functions that put them in and take them out (summary_apply.go: fieldPrefix keeps the tags):
//
//	in = append(in, F{K: 1, T: src()})  // T is written below "[=t:i:1]", the tag of the kind
//	in = append(in, F{K: 2, T: "x"})
//	f := in[pos]
//	switch f.K {
//	case 2: snk(f.T)                    // reads "T" and "[=t:i:2]/T": not the value of the kind 1
//	}
//	snk(f.T)                            // outside a branch: reads "T" and the tag of every kind
//
// The tag is part of the path, so it goes with the value wherever the value is copied. What has no constant kind is written
// with no tag, which every read sees. A kind that a parameter gives (a constructor, `newFrame(1, s)`) is tagged where a
// caller passes a constant that the field is compared with.
//
// A type has tags only where a tag can never be wrong (a wrong tag is a flow lost without a note):
//   - it is a Go struct whose fields no code that is not seen writes one by one (ir.TypeInfo.Writes is not WritesUnseen:
//     unsafe, conversions, to another struct type too, bodies not read and an interface from which reflection reaches the
//     type without passing an unexported field give the type up; an interface that reaches it only behind one does not, as
//     a copy of a whole value keeps the kind with the rest), or a Dart class that no other type of the program extends or implements, whose kind field is `final`
//     and not `late` (kindtag_lang.go). A value of an enum is not a constant, so a field compared with them has no tags;
//   - one field is compared by `==` with two constants or more, and that field is written only where the object is made
//     (kindCreation);
//   - no address of a field of it is taken (a read through the address would not see the tags);
//   - the cells of keyed elements (keyedelem.go) are not for it: the two would name one element by two cells.
//
// Only fields of a string, a number or a bool are tagged: what a reference holds is followed by the aliases, which know
// nothing of tags. Only the value that a literal or a variable of the function holds is tagged and narrowed: an object
// whose address is handed on is written with no tag.
//
// A branch narrows the read of a string or a bool, never of a number: the ways a number takes on its own (through sums,
// counts and conversions) are not all followed yet, so a number that is found only by way of the mixing would be lost. A
// read of a number takes every kind in the arm too.

const kindTagPrefix = keySegPrefix + "t:"

// kindTags is what the tags change: the path that a field_store writes to and the one a field_load reads besides the field
// itself, below the object. An instruction that is not here is as without tags.
type kindTags struct {
	stores map[*sg.Instr]kindStore
	reads  map[*sg.Instr][]string // "[=t:i:1]/T" where a branch decided the kind, one for each kind of the type elsewhere
}

// kindStore is a field_store to an object whose kind is a constant or a parameter of the function.
type kindStore struct {
	kind *sg.Value
	tags map[string]bool // the tags that the reads of the type take: no other one may be written
}

// storedField is the path below the object that the field_store writes to. A kind that a parameter gives is known where
// the function is analysed again with the constant of a caller (Summary.KeyParams, funcspec_const.go).
func (s *state) storedField(in *sg.Instr) string {
	st, ok := s.eng.kindTags().stores[in]
	if !ok {
		return in.IR.Field
	}
	seg := s.keySegOf(st.kind)
	if seg == "" {
		s.noteKeyParam(st.kind)
		return in.IR.Field
	}
	if tag := kindTag(seg); st.tags[tag] {
		return tag + "/" + in.IR.Field
	}
	return in.IR.Field
}

// loadedFields are the paths below the object that the field_load reads.
func (t *kindTags) loadedFields(in *sg.Instr) []string {
	return append([]string{in.IR.Field}, t.reads[in]...)
}

// untagged is the path without its tags: a tag is no step that makes a place one of several.
func untagged(path string) string {
	for {
		i := strings.Index(path, "/"+kindTagPrefix)
		if i < 0 {
			return path
		}
		j := strings.IndexByte(path[i+1:], '/')
		if j < 0 {
			return path[:i]
		}
		path = path[:i] + path[i+1+j:]
	}
}

func (e *Engine) kindTags() *kindTags {
	e.kindOnce.Do(func() { e.kinds = e.findKindTags() })
	return e.kinds
}

// kindType is what the program does with one struct type.
type kindType struct {
	compared map[string]map[string]bool // field -> the segments of the constants it is compared with
}

func (e *Engine) findKindTags() *kindTags {
	out := &kindTags{stores: map[*sg.Instr]kindStore{}, reads: map[*sg.Instr][]string{}}
	byLang := map[ir.Lang][]*sg.Func{}
	for _, fn := range e.prog.Funcs {
		if l := ir.LangOf(ir.FuncID(fn.ID)); (l == ir.LangGo || l == ir.LangDart) && len(fn.Blocks) > 0 {
			byLang[l] = append(byLang[l], fn)
		}
	}
	if fns := byLang[ir.LangGo]; len(fns) > 0 {
		e.tagKinds(out, fns, goKinds(e.fieldConsts()))
	}
	if fns := byLang[ir.LangDart]; len(fns) > 0 {
		e.tagKinds(out, fns, dartKinds(e.fieldConsts()))
	}
	return out
}

// tagKinds adds to out the tags of the types of the functions of one language.
func (e *Engine) tagKinds(out *kindTags, fns []*sg.Func, l kindLang) {
	types := map[string]*kindType{}
	of := func(t string) *kindType {
		if types[t] == nil {
			types[t] = &kindType{compared: map[string]map[string]bool{}}
		}
		return types[t]
	}
	for _, fn := range fns {
		for _, b := range fn.Blocks {
			if load, seg, ok := kindCompare(b); ok {
				kt := of(l.typeOf(load.Args[0]))
				if kt.compared[load.IR.Field] == nil {
					kt.compared[load.IR.Field] = map[string]bool{}
				}
				kt.compared[load.IR.Field][seg] = true
			}
		}
	}
	keys := map[string]string{} // the type -> its kind field
	for t, kt := range types {
		var fields []string
		for f, segs := range kt.compared {
			if len(segs) > 1 && l.mayTag(t, f) {
				fields = append(fields, f)
			}
		}
		if len(fields) == 1 {
			keys[t] = fields[0]
		}
	}
	if len(keys) == 0 {
		return
	}
	if ke := e.keyedElemsOf(); ke != nil {
		for t := range ke.fields {
			delete(keys, strings.TrimPrefix(e.prog.IR.CanonType().Canon(string(t)), "*"))
		}
	}
	dropWrittenKinds(keys, fns, l)
	for _, k := range l.addressed() { // a read through the address would not see the tags
		delete(keys, k.typ)
	}
	if len(keys) == 0 {
		return
	}
	tags := map[string]map[string]bool{}   // the type -> the tags that may be written
	fields := map[string]map[string]bool{} // a field that is written with a tag -> the types it is of
	var stored []*sg.Instr
	for _, fn := range fns {
		uses := usesOf(fn)
		made := map[*sg.Value]*sg.Value{} // the object -> the kind it is made with
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpFieldStore || len(in.Args) != 2 || keys[l.typeOf(in.Args[0])] != in.IR.Field {
					continue
				}
				if o := throughCopies(in.Args[0]); l.made(o, uses) {
					made[o] = throughCopies(in.Args[1])
				}
			}
		}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpFieldStore || len(in.Args) != 2 || !scalar(in.Args[1]) {
					continue
				}
				t := l.typeOf(in.Args[0])
				kind := made[throughCopies(in.Args[0])]
				if kind == nil || keys[t] == in.IR.Field {
					continue
				}
				seg := constKeySeg(kind)
				param := kind.Kind == sg.KParam && kind.Func == fn
				if seg == "" && !param {
					continue
				}
				if tags[t] == nil {
					tags[t] = map[string]bool{}
				}
				if fields[in.IR.Field] == nil {
					fields[in.IR.Field] = map[string]bool{}
				}
				fields[in.IR.Field][t] = true
				if param {
					// the constants that callers give are not known here: only those that the field is compared with
					for seg := range of(t).compared[keys[t]] {
						tags[t][kindTag(seg)] = true
					}
				} else {
					tags[t][kindTag(seg)] = true
				}
				out.stores[in] = kindStore{kind: kind}
				stored = append(stored, in)
			}
		}
	}
	for _, in := range stored {
		st := out.stores[in]
		st.tags = tags[l.typeOf(in.Args[0])]
		out.stores[in] = st
	}
	every := map[string][]string{}
	for t, set := range tags {
		every[t] = slices.Sorted(maps.Keys(set))
	}
	for _, fn := range fns {
		uses := usesOf(fn)
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpFieldLoad || len(in.Args) != 1 || len(in.Dsts) != 1 {
					continue
				}
				for _, tag := range l.readTags(in, keys, every, fields[in.IR.Field]) {
					out.reads[in] = append(out.reads[in], tag+"/"+in.IR.Field)
				}
			}
		}
		for _, b := range fn.Blocks {
			load, seg, ok := kindCompare(b)
			if !ok || keys[l.typeOf(load.Args[0])] != load.IR.Field {
				continue
			}
			obj := throughCopies(load.Args[0])
			to := trueArm(b)
			if to == nil || !l.sameKind(obj, load, b, to, uses) {
				continue
			}
			for _, rb := range fn.Blocks {
				if !to.Dominates(rb) {
					continue
				}
				for _, in := range rb.Instrs {
					if _, ok := out.reads[in]; ok && throughCopies(in.Args[0]) == obj && in.Dsts[0].Class != ir.ClassNumber {
						out.reads[in] = []string{kindTag(seg) + "/" + in.IR.Field}
					}
				}
			}
		}
	}
}

// dropWrittenKinds deletes from keys (a type -> its kind field) the types whose field a store writes elsewhere than where the
// object is made.
func dropWrittenKinds(keys map[string]string, fns []*sg.Func, l kindLang) {
	written := map[string]bool{}
	for _, fn := range fns {
		uses := usesOf(fn)
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op != ir.OpFieldStore || len(in.Args) != 2 {
					continue
				}
				if t := l.typeOf(in.Args[0]); keys[t] == in.IR.Field && !kindCreation(in, uses) {
					written[t] = true
				}
			}
		}
	}
	for t := range written {
		delete(keys, t)
	}
}

// isKindTag reports whether the segment is the tag of a kind. It has the form of a cell (isCellSeg), so that a read that names
// no kind, which reads any element, sees every one.
func isKindTag(seg string) bool { return strings.HasPrefix(seg, kindTagPrefix) }

// hasKindTag reports whether a step of the path is the tag of a kind.
func hasKindTag(p string) bool { return strings.Contains(p, "/"+kindTagPrefix) }

// kindTag is the tag of the kind whose constant has the segment seg.
func kindTag(seg string) string { return kindTagPrefix + strings.TrimPrefix(seg, keySegPrefix) }

// kindCompare is the field_load that the branch at the end of b compares with a constant by `==`, and the constant's segment.
func kindCompare(b *sg.Block) (load *sg.Instr, seg string, ok bool) {
	load, k, ok := comparedField(b, func(v *sg.Value) bool { return constKeySeg(v) != "" })
	if !ok {
		return nil, "", false
	}
	return load, constKeySeg(k), true
}

// kindCreation says whether the store of the kind field is the making of the object: an alloc of the same block that nothing
// but field stores has used yet, and the only store of that field to it.
func kindCreation(st *sg.Instr, uses map[*sg.Value][]*sg.Instr) bool {
	o := throughCopies(st.Args[0])
	if o.Instr == nil || o.Instr.Op != ir.OpAlloc || o.Instr.Block != st.Block {
		return false
	}
	for _, u := range uses[o] {
		if u.Op == ir.OpFieldStore && len(u.Args) == 2 && u.Args[0] == o && u.Args[1] != o {
			if u != st && u.IR.Field == st.IR.Field {
				return false
			}
			continue
		}
		if u.Block == st.Block && u.Index < st.Index {
			return false
		}
	}
	return true
}

// privateVar says whether the value is a variable of the function whose address goes nowhere: only its fields and its whole
// value are read and written.
func privateVar(o *sg.Value, uses map[*sg.Value][]*sg.Instr) bool {
	if o.Instr == nil || o.Instr.Op != ir.OpAlloc {
		return false
	}
	for _, u := range uses[o] {
		switch u.Op {
		case ir.OpFieldStore, ir.OpStore:
			if len(u.Args) == 2 && u.Args[0] == o && u.Args[1] != o {
				continue
			}
		case ir.OpFieldLoad, ir.OpLoad:
			continue
		}
		return false
	}
	return true
}

// sameKindIn says whether obj is still the value whose kind was read by load wherever the arm `to` of the branch of `at`
// reads it: a value that cannot change, or a private variable that nothing writes as a whole between the load and the
// branch, or in the arm.
func sameKindIn(obj *sg.Value, load *sg.Instr, at, to *sg.Block, uses map[*sg.Value][]*sg.Instr) bool {
	if !pointerLike(obj) {
		return true
	}
	if !privateVar(obj, uses) {
		return false
	}
	// the blocks on the ways from the load to the branch
	between := map[*sg.Block]bool{at: true}
	for work := []*sg.Block{at}; len(work) > 0; {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		if b == load.Block {
			continue
		}
		for _, p := range b.Preds {
			if !between[p] {
				between[p] = true
				work = append(work, p)
			}
		}
	}
	for _, u := range uses[obj] {
		if u.Op != ir.OpStore {
			continue
		}
		if to.Dominates(u.Block) || between[u.Block] && (u.Block != load.Block || u.Index > load.Index) {
			return false
		}
	}
	return true
}

// scalar says whether the value is a string, a number or a bool.
func scalar(v *sg.Value) bool {
	return v != nil && (v.Class == ir.ClassString || v.Class == ir.ClassNumber || v.Class == ir.ClassBool)
}
