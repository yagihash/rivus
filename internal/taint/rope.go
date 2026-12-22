package taint

import "strings"

// rope is an immutable sequence of steps with O(1) concatenation. Summaries
// hold one path per element; copying them at every call site made the memory
// grow with the square of the call depth. A rope shares the common parts.
type rope struct {
	l, r *rope
	s    *stepRec
	n    int32
	// h is the hash of a rope that is in the table of the engine (rope_share.go), 0 for one that is not
	h uint32
}

// stepRec is what a leaf of a rope keeps of a Step: 80 bytes (a leaf and its record are 112 with them, the same size class as with 72). A Step also has
// a position and a snippet (empty in a rope: they are made when a finding is
// made), a copy of the guards of the hop (read nowhere) and the position in
// 48 bytes. The notes are rare, so they are kept apart.
type stepRec struct {
	Func  string
	Desc  string
	pos   cpos
	Model *ModelRef
	rare  *stepRare
	kind  stepKind
}

// stepKind tells what a step is, for the ones that a reader needs told apart without reading Desc.
type stepKind uint8

const (
	_ stepKind = iota
	// stepCall: the hop of a caller into the callee whose summary it applies (a call that has a model or a body, not an
	// unmodeled one)
	stepCall
	// stepReturn: the return of a function
	stepReturn
)

type stepRare struct {
	notes []*Uncertainty
	// flat is why the hop did not keep the shape of what it read (flatcause.go); only with -pass-stats.
	flat flatCause
}

// newRec makes a record; notes may be nil or empty.
func newRec(fn, desc string, pos cpos, model *ModelRef, notes []*Uncertainty) stepRec {
	rec := stepRec{Func: fn, Desc: desc, pos: pos, Model: model}
	if len(notes) > 0 {
		rec.rare = &stepRare{notes: notes}
	}
	return rec
}

func (rec *stepRec) notes() []*Uncertainty {
	if rec.rare == nil {
		return nil
	}
	return rec.rare.notes
}

// step is the Step that the record stands for.
func (rec *stepRec) step() Step {
	st := Step{Func: rec.Func, Desc: rec.Desc, pos: rec.pos.pos(), Model: rec.Model, Notes: rec.notes(), kind: rec.kind}
	switch rec.kind {
	case stepCall:
		// a hop made by applying a summary is "call <callee>"; a model's hop is "call <symbol>", which is not a function of the program
		st.Call = strings.TrimPrefix(rec.Desc, "call ")
	case stepReturn:
		st.Returns = true
	}
	if rec.rare != nil {
		st.Flat = rec.rare.flat.String()
	}
	return st
}

// leafNode is a leaf and its record in one allocation.
type leafNode struct {
	rope
	rec stepRec
}

const maxRopeLen = 1 << 30

func leaf(rec stepRec) *rope {
	ln := &leafNode{rec: rec}
	ln.n = 1
	ln.s = &ln.rec
	return &ln.rope
}

func (r *rope) len() int {
	if r == nil {
		return 0
	}
	return int(r.n)
}

func cat(a, b *rope) *rope {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	n := int(a.n) + int(b.n)
	if n > maxRopeLen {
		n = maxRopeLen
	}
	return &rope{l: a, r: b, n: int32(n)}
}

// dropLead is the rope without its first part lead (the node itself, as it was given to cat), and whether it had it there. A rope
// that does not start with lead is returned as it is.
func (r *rope) dropLead(lead *rope) (*rope, bool) {
	if r == lead {
		return nil, r != nil
	}
	if r == nil || r.l == nil {
		return r, false
	}
	l, ok := r.l.dropLead(lead)
	if !ok {
		return r, false
	}
	return cat(l, r.r), true
}

// each calls f on the steps in order until f returns false.
func (r *rope) each(f func(Step) bool) {
	r.eachRec(func(rec *stepRec) bool { return f(rec.step()) })
}

// eachRec is each on the records.
func (r *rope) eachRec(f func(*stepRec) bool) {
	if r == nil {
		return
	}
	stack := []*rope{r}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if x.s != nil {
			if !f(x.s) {
				return
			}
			continue
		}
		stack = append(stack, x.r, x.l)
	}
}

// eachReverse calls f on the steps from the last to the first.
func (r *rope) eachReverse(f func(Step) bool) {
	r.eachRecReverse(func(rec *stepRec) bool { return f(rec.step()) })
}

func (r *rope) eachRecReverse(f func(*stepRec) bool) {
	if r == nil {
		return
	}
	stack := []*rope{r}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if x.s != nil {
			if !f(x.s) {
				return
			}
			continue
		}
		stack = append(stack, x.l, x.r)
	}
}

// flatten returns the steps. A path longer than max keeps both ends: where it
// started and where it arrived.
func (r *rope) flatten(max int) []Step {
	out, _ := r.flattenOmitted(max)
	return out
}

// flattenOmitted is flatten that also says how many steps it left out of the middle (0: none).
func (r *rope) flattenOmitted(max int) ([]Step, int) {
	if r == nil {
		return nil, 0
	}
	if r.len() <= max {
		out := make([]Step, 0, r.len())
		r.each(func(s Step) bool { out = append(out, s); return true })
		return out, 0
	}
	half := max / 2
	head := make([]Step, 0, half)
	r.each(func(s Step) bool { head = append(head, s); return len(head) < half })
	tail := make([]Step, 0, half)
	r.eachReverse(func(s Step) bool { tail = append(tail, s); return len(tail) < half })
	for i, j := 0, len(tail)-1; i < j; i, j = i+1, j-1 {
		tail[i], tail[j] = tail[j], tail[i]
	}
	return append(head, tail...), r.len() - len(head) - len(tail)
}
