// Package taint implements the taint analysis: a function-local solver whose
// results double as function summaries, and the bottom-up propagation of
// those summaries through the call graph (the functional approach).
//
// The engine reads no language's own syntax tree or SSA: it runs on the SSA graph (internal/sg) built from the
// neutral IR (internal/ir) that the extractor of each language produces.
package taint

import (
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// ElemKind distinguishes concrete labels from symbolic parameter taint.
type ElemKind uint8

const (
	// Real is a concrete label that came from a source site.
	Real ElemKind = iota
	// Param is symbolic: "whatever the caller passes in parameter Param,
	// below Path". It turns the analysis of a function into its summary.
	Param
)

// Elem is one unit of taint.
//
// It is small and comparable: the strings it is made of (the label, the
// origin, the path, the sanitizer operations) are kept once in a table and the
// element holds their numbers. An analysis makes and copies and hashes
// millions of elements, and as a struct of strings each of them was 80 bytes.
// The numbers say nothing about order: elements are sorted by their strings.
type Elem struct {
	Kind ElemKind
	// char: the data was read as one character of a text (a byte, a rune, a code unit: -char-taint). Only an element
	// that has it enters a number (numericRoot); a length, an index, a comparison and a conversion to another number
	// do not give it. Always false without the flag.
	char bool // placed beside Kind: it takes the padding, and the size of an Elem stays what it was
	// whole: Param, put into a cell by a step that collects (a model's flow, applyFlows, and state.put): the cell holds all of what the
	// parameter has below path, so the steps that only wrap the value (wrapperStep, the ControlFlow of `?`) do not make the path longer
	// when the cell is read (extendBy); the other steps (a field, `[]`, `*`, `Some.0`) still do. A summary passes it on to its
	// caller only where a field is said to be no source (markedBy). Beside char for the same reason.
	whole bool
	// bare: Param, read by a flow that does not read the named parts (`bare: true` of a model's flow): the cells that have a part step
	// (`#value`) below the place that the parameter names are not read when the element is expanded at a call, and what is found
	// without them is bare too, so a function that hands the value on keeps it. Beside whole for the same reason.
	bare   bool
	Param  int32 // Param: parameter index (receiver first, then free variables)
	label  strID // Real: the label name
	origin strID // Real: ID of the source site that introduced it
	path   strID // Param: access path inside the parameter object. Real: the type of the value it is a source as a whole (wholesource.go), or 0
	// mods is, for a Param element, the checkID of the sanitizer operations applied since; for a Real element, the label it had before a sanitizer with neutralises replaced it (0: none did, or another sanitizer
	// replaced that one's label after it). See sanitize.
	mods strID
}

// Label is, for a Real element, the label name.
func (e Elem) Label() string { return e.label.str() }

// Origin is, for a Real element, the ID of the source site that introduced it.
func (e Elem) Origin() string { return e.origin.str() }

// Path is, for a Param element, the access path inside the parameter object.
func (e Elem) Path() string { return e.path.str() }

// Mods is, for a Param element, the pair of the sanitizer operations applied since (see checkPair), as a text.
func (e Elem) Mods() string {
	if e.Kind != Param {
		return ""
	}
	return e.mods.str()
}

func (e Elem) checks() checkID {
	if e.Kind != Param {
		return 0
	}
	return e.mods
}

// markedFrom is, for a Real element, the label it was marked from.
func (e Elem) markedFrom() string { return e.mods.str() }

// WithPath is the element with another path.
func (e Elem) WithPath(p string) Elem { e.path = intern(p); return e }

// Char says whether the element was read as one character of a text (-char-taint).
func (e Elem) Char() bool { return e.char }

// WithChar is the element with the character mark set or cleared.
func (e Elem) WithChar(c bool) Elem { e.char = c; return e }

// WithWhole is the element made whole: what a step that collects gives, which is no longer the value itself (a parameter's
// element keeps that in whole, for the caller; a source's element forgets its type: anyType).
func (e Elem) WithWhole() Elem {
	if e.Kind == Param {
		e.whole = true
	}
	return e.anyType()
}

// WithBare is the element made bare (only a parameter's element is): see Elem.bare.
func (e Elem) WithBare() Elem {
	if e.Kind == Param {
		e.bare = true
	}
	return e
}

// withChecks is the Param element with other sanitizer operations.
func (e Elem) withChecks(c checkID) Elem { e.mods = c; return e }

// RealElem makes a concrete label that came from a source site.
func RealElem(label, origin string) Elem {
	return Elem{Kind: Real, label: intern(label), origin: intern(origin)}
}

// ParamElem makes the symbolic taint of a parameter, below path.
func ParamElem(idx int, path string) Elem {
	return Elem{Kind: Param, Param: int32(idx), path: intern(path)}
}

// Set is a set of taint elements. Each element carries the reason it first
// got into the set, which is nil for an element that was not produced by
// the analysis of the function (one read from the global state).
type Set map[Elem]*why

func (s Set) sorted() []Elem {
	out := make([]Elem, 0, len(s))
	for e := range s {
		out = append(out, e)
	}
	sortElems(out)
	return out
}

func sortElems(elems []Elem) {
	sort.Slice(elems, func(i, j int) bool { return lessElem(elems[i], elems[j]) })
}

func lessElem(a, b Elem) bool {
	if a.Kind != b.Kind {
		return a.Kind < b.Kind
	}
	if a.label != b.label {
		if x, y := a.Label(), b.Label(); x != y {
			return x < y
		}
	}
	if a.origin != b.origin {
		if x, y := a.Origin(), b.Origin(); x != y {
			return x < y
		}
	}
	if a.Param != b.Param {
		return a.Param < b.Param
	}
	if a.path != b.path {
		if x, y := a.Path(), b.Path(); x != y {
			return x < y
		}
	}
	if a.mods != b.mods {
		if x, y := a.mods.str(), b.mods.str(); x != y {
			return x < y
		}
	}
	if a.char != b.char {
		return !a.char && b.char
	}
	if a.whole != b.whole {
		return !a.whole && b.whole
	}
	return !a.bare && b.bare
}

func (e Elem) String() string {
	c := ""
	if e.char {
		c = "#c" // only with -char-taint: the strings of the other runs are what they were
	}
	if e.Kind == Real {
		if e.path != 0 {
			c += "#of " + e.path.str() // only with a field rule of a field's own (wholesource.go)
		}
		return "real(" + e.Label() + "@" + e.Origin() + ")" + c
	}
	if e.whole {
		c += "#w"
	}
	if e.bare {
		c += "#b"
	}
	return "param" + strconv.Itoa(int(e.Param)) + e.Path() + "[" + checkText(e.checks()) + "]" + c
}

// --- sanitizer operations ---

// sanitize applies a sanitizer to the elements: concrete labels are dropped
// (and replaced by the added ones), symbolic ones remember the operation so
// that it can be applied once the caller's actual labels are known.
//
// A sanitizer that drops a label and adds none, and has no neutralises, hides the value also when the label it
// drops is the one the value was marked from: it goes through, whatever marks other sanitizers gave the value.
func sanitize(in []Elem, o op, rules *model.Rules) []Elem {
	var out []Elem
	for _, e := range in {
		if e.Kind == Param {
			out = append(out, e.withChecks(thenCheck(e.checks(), checkOfOp(o, rules), rules)))
			continue
		}
		for _, x := range o.step(labelState{e.Label(), e.markedFrom()}, rules) {
			out = append(out, x.elem(e))
		}
	}
	return out
}

// --- access paths ---
//
// A path is "" (the whole object) or a sequence of "/segment" strings:
// "/Name" for a field, "/[]" for any element of a slice, array, map or
// channel, "[k]" for map keys, and "/*" for "what the pointer stored here
// points to".

func pathJoin(p, seg string) string { return p + "/" + seg }

func pathDepth(p string) int { return strings.Count(p, "/") }

// pathTruncFree cuts p to its first k steps. The steps of the values that closures captured (/cap:, capcells.go) do not count,
// up to maxCapSegs of them, and only those among the steps that are kept: a /cap: step below the k-th step does not let
// one more other step stay (capTrunc). A path of more than k+maxCapSegs steps is cut at k, as before.
//
// The steps "*" (what a pointer or a reference points to) and "[]" (any element) are not fields: a layered value
// (`s.files` a slice of pointers to structs, `h.in` a pointer to a slice) spends two or three steps on them before the
// first field it is read for, and the limit was meant to bound how far down the fields go. They do not count either, up
// to maxElemSegs of them (elemTrunc; only in Go, see freeElemSegs), so that a path of the fields that is within k is not cut for the steps it takes
// to get to them. The allowance is bounded, so a recursive structure (a list, a tree) is still cut.
//
// The tag of a kind (kindtag.go) never counts where there is this allowance: it says what the value below it is, not how deep
// it lies, and counted it would cut a path before the field below it, mixing the fields of one kind.
//
// elems is how many "*" and "[]" steps do not count (0: they count, as the other steps do). At depth 0 (a coarsened
// function, -dep-k 0) none does: everything below the object is cut.
func pathTruncFree(p string, k, elems int) (string, bool) {
	if cut, ok := capRepeatCut(p); ok {
		q, _ := pathTruncFree(cut, k, elems)
		return q, true
	}
	d := pathDepth(p)
	if d <= k {
		return p, false
	}
	if k == 0 {
		elems = 0
	}
	if elems > 0 && (hasElemStep(p) || hasKindTag(p)) {
		return elemTrunc(p, k, elems)
	}
	if d <= k+maxCapSegs && capAllowance(p) > 0 {
		return capTrunc(p, k)
	}
	idx := 0
	for i := 0; i < k; i++ {
		j := strings.Index(p[idx+1:], "/")
		if j < 0 {
			return p, false
		}
		idx += j + 1
	}
	return p[:idx], true
}

// capRepeatCut cuts p before the second step of a captured value of the same closure (capSeg, "cap:<closure>:<i>"; the step of
// the closure itself, capBase, goes before its values and is not one) when p holds two: a closure that captures the
// closure it wraps, built by a fold over a list of decorators, is reached through any sequence of the closures of the list, and
// every sequence is a path of its own (b^5 for b closures at the depth the limit allows). The repeat of a closure is the loop of
// that fold, not a structure of its own, so the path stops where it comes back, as a recursive structure stops at the depth.
func capRepeatCut(p string) (string, bool) {
	first := strings.Index(p, "/cap:")
	if first < 0 || !strings.Contains(p[first+1:], "/cap:") {
		return p, false
	}
	var seen [maxCapSegs + 4]string
	n := 0
	for i := 0; i < len(p); {
		end := len(p)
		if j := strings.IndexByte(p[i+1:], '/'); j >= 0 {
			end = i + 1 + j
		}
		if seg := p[i+1 : end]; strings.HasPrefix(seg, "cap:") {
			c := strings.LastIndexByte(seg, ':')
			if c <= len("cap:") {
				i = end
				continue
			}
			base := seg[:c]
			for _, b := range seen[:n] {
				if b == base {
					return p[:i], true
				}
			}
			if n < len(seen) {
				seen[n] = base
				n++
			}
		}
		i = end
	}
	return p, false
}

// maxElemSegs is how many "*" and "[]" steps of a path do not count in its depth (pathTruncFree).
const maxElemSegs = 3

func hasElemStep(p string) bool {
	return strings.Contains(p, "/*") || strings.Contains(p, "/[]")
}

// elemTrunc is pathTruncFree of a path that has "*", "[]" or kind tag steps: it keeps the steps up to the (k+1)-th one that counts, the
// first maxElemSegs of the "*" and "[]" steps, the first maxCapSegs /cap: steps and the kind tags not counting.
//
// The /cap: steps do not count under the condition they have without "*" and "[]" (pathTruncFree): the path without the
// steps that do not count is not longer than k+maxCapSegs. Else they count as the other steps do.
func elemTrunc(p string, k, maxElems int) (string, bool) {
	rest, free := pathDepth(p)-strings.Count(p, "/"+kindTagPrefix), maxElems
	// No strings.Split: it allocated a slice per call, and this runs for every path that applySummary truncates.
	for i := 0; i < len(p) && free > 0; {
		end := len(p)
		if j := strings.IndexByte(p[i+1:], '/'); j >= 0 {
			end = i + 1 + j
		}
		if seg := p[i+1 : end]; seg == "*" || seg == "[]" {
			free--
			rest--
		}
		i = end
	}
	capsFree := rest <= k+maxCapSegs
	caps, elems, n := 0, 0, 0
	for i := 0; i < len(p); {
		end := len(p)
		if j := strings.IndexByte(p[i+1:], '/'); j >= 0 {
			end = i + 1 + j
		}
		seg := p[i+1 : end]
		switch {
		case isKindTag(seg): // not a step of the depth
		case capsFree && strings.HasPrefix(seg, "cap:") && caps < maxCapSegs:
			caps++
		case (seg == "*" || seg == "[]") && elems < maxElems:
			elems++
		default:
			if n++; n > k {
				return p[:i], true
			}
		}
		i = end
	}
	return p, false
}

// capTrunc is pathTruncFree of a path that has /cap: steps: it keeps the steps up to the (k+1)-th one that counts, the first
// maxCapSegs /cap: steps not counting.
func capTrunc(p string, k int) (string, bool) {
	free, n := 0, 0
	for i := 0; i < len(p); {
		end := len(p)
		if j := strings.IndexByte(p[i+1:], '/'); j >= 0 {
			end = i + 1 + j
		}
		if strings.HasPrefix(p[i:end], "/cap:") && free < maxCapSegs {
			free++
		} else if n++; n > k {
			return p[:i], true
		}
		i = end
	}
	return p, false
}

// pathHasPrefix reports whether prefix is a (non-strict) path prefix of p.
func pathHasPrefix(p, prefix string) bool {
	if prefix == "" || p == prefix {
		return true
	}
	// no concatenation: this runs in the staleness check of collect, once for each entry of the add log
	return len(p) > len(prefix) && p[len(prefix)] == '/' && strings.HasPrefix(p, prefix)
}

// freeElemSegs is how many "*" and "[]" steps of a path of the function do not count in its depth. Only Go has the allowance:
//   - Rust: the copies of a container's elements (`iter().cloned().collect()`) are not told apart from the elements they were
//     copied from, and a write that is kept whole at its deep cell reaches a read of the original (false positives of
//     elem-write and of the collections of the standard library).
//   - Dart: see dartTrunc; the allowance there is only for the paths without /cap: steps.
func (s *state) freeElemSegs() int {
	if s.isGo {
		return maxElemSegs
	}
	return 0
}

// trunc is pathTruncFree at the depth k of this function. root is the root that p is below, unknownRoot where that is not
// known; the cut does not depend on it.
//
// In a Dart function of the project, when -k was not given, a path without /cap: steps is cut one step deeper than k
// and its "*" steps (maxElemSegs of them) do not count (dartTrunc): the objects of Dart are pointers, so each field
// that is read from a field has a "*" before it (`o.x.x.a` is `/x/*/x/*/a`), and at depth 3 it was cut at the second
// field. A path with a /cap: step is cut as before: a flow through a stage that holds closures that capture closures
// (the pipeline of the programs of rivus-bench) is found only through the cut cell, and is lost when the path is kept
// (match_caveat falls to uncertain_miss).
func (s *state) trunc(root Root, p string, k int) (string, bool) {
	if i := unknownPartAt(p); i >= 0 {
		// the part that the types do not have is one step below the value, whatever is written after it, and does not count
		if q, cut := s.trunc(root, p[:i], k); cut {
			return q, true
		}
		end := i + len("/"+unknownPart)
		return p[:end], end < len(p)
	}
	if s.dartDeep() && !strings.Contains(p, "/cap:") {
		return dartTrunc(p, k+1, maxElemSegs)
	}
	if s.optionPayloadFree(p) {
		k++
		// the element that `iter_mut` hands out: the pointer in the payload is followed to the element (and the box around it), which is
		// no deeper than the element of `v[0]`
		for rest, n := p[len("/Some.0"):], 0; n < 2 && strings.HasPrefix(rest, "/*"); n++ {
			k++
			rest = rest[len("/*"):]
		}
	}
	return pathTruncFree(p, k, s.freeElemSegs())
}

// optionPayloadFree says whether the "Some.0" step that opens p does not count in its depth. A Rust loop over a map's iter_mut
// holds the item as `Some.0` (the Option that next returns), and below it the pair's value, the pointer and a field of the
// value: `for (_, (_, b)) in m.iter_mut()` writes "/Some.0/1/*/1". Counted, that is one step more than the default k allows, and
// the cut keeps the write at "/Some.0/1/*": the whole value, so a read of the other field of the pair finds it too.
// The test is only the prefix, not the iter_mut shape: it holds for every path of a Rust function that opens with "Some.0",
// that is, for the payload of any Option, and the iter_mut pair above is one example of it.
// An explicit -k is taken as it is.
func (s *state) optionPayloadFree(p string) bool {
	return strings.HasPrefix(p, "/Some.0/") && s.fn != nil && s.eng.prog.HasEnv && !s.eng.opts.KGiven && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart
}

// dartDeep says whether the paths of this function get the depth of dartTrunc: it is a function of the project in
// Dart, and the depth is the default one (an explicit -k is taken as it is).
func (s *state) dartDeep() bool {
	return s.fn != nil && !s.fn.Dep && !s.eng.opts.KGiven && ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart
}

// dartTrunc cuts p to its first k steps, the first maxStars "*" steps not counting. "[]" counts.
func dartTrunc(p string, k, maxStars int) (string, bool) {
	stars, n := 0, 0
	for i := 0; i < len(p); {
		end := len(p)
		if j := strings.IndexByte(p[i+1:], '/'); j >= 0 {
			end = i + 1 + j
		}
		if p[i+1:end] == "*" && stars < maxStars {
			stars++
		} else if n++; n > k {
			return p[:i], true
		}
		i = end
	}
	return p, false
}

// elemHeld is the path that a read below a whole cell has when the cell holds the elements of a container, not a copy of it.
// A model that puts what is added to a container (a list, a stream controller) into the container as a whole writes the element p
// (`/[]/*`: the object that an element of a parameter's list points to) at the cell of the container, so the container's own step
// `[]` of a read (`/[]/topic`, the elements of a stream; `/[]/*/topic`, the elements of a list, which the `*` follows) is the step that
// p is already below. Joining the two (`/[]/*/[]/topic`) makes a path that no cell of the caller has; at depth 3 the limit cuts it to a
// path that the caller's cell covers, and at a deeper limit it is not cut at all and the read would miss the object's fields. So the
// held path is added whether or not the join was cut: the path as it is joined stays too, as before. Reports false
// when p is not the element of a container or the read does not start with the step of one.
func elemHeld(p, rest string) (string, bool) {
	if !strings.HasSuffix(p, "/[]") && !strings.HasSuffix(p, "/[]/*") {
		return "", false
	}
	if !strings.HasPrefix(rest, "/[]") || (len(rest) > 3 && rest[3] != '/') {
		return "", false
	}
	rest = rest[len("/[]"):]
	if strings.HasSuffix(p, "/*") && (rest == "/*" || strings.HasPrefix(rest, "/*/")) {
		rest = rest[len("/*"):]
	}
	return p + rest, true
}

// extendBy is the part of a read path (below the cell the element is in) that a Param element's path is made longer by. A whole element
// (Elem.whole) holds all of what the parameter has below its path, in whatever shape: the steps that the `?` operator adds when it wraps
// the value in a ControlFlow (wrapperStep) are not the parameter's, so they are left out, and a field that is read below them still makes
// the path longer. Other steps (a pointer, an element, the payload of an Option) stay: what a model that does not keep the shape took out of
// them is still found at the path that the caller's cells have.
func extendBy(e Elem, rest string) string {
	if !e.whole || rest == "" {
		return rest
	}
	out := ""
	for i := 0; i < len(rest); {
		seg, end := segAt(rest, i)
		if !wrapperStep(seg) {
			out += rest[i:end]
		}
		i = end
	}
	return out
}

// wrapperStep says that a step of a path only wraps a value: the payload of the ControlFlow that `?` makes of an Option or a Result.
func wrapperStep(seg string) bool {
	return seg == "Continue.0" || seg == "Break.0"
}
