package taint

import (
	"hash/maphash"
	"slices"
	"sync"
)

// The ropes that stay in the summaries are made one of each: the analyses of a function with function values given
// (funcspec.go) and the summaries of like functions otherwise hold the same steps many times over. Two ropes are the same
// when their leaves have the same records, field by field, joined in the same shape (the same sequence joined another way
// stays apart: it costs memory, never the output).
//
// A rope in the table is never changed (but for the mark h, under the lock), and its parts are in the table too, so two
// joins are the same when their parts are the same nodes.

// ropeTable is the set of the ropes that the summaries hold: a hash table of the nodes themselves (open addressing), which
// costs a pointer for each slot.
type ropeTable struct {
	mu    sync.Mutex
	slots []*rope
	n     int
}

var ropeSeed = maphash.MakeSeed()

// share puts the ropes of the summary in the table, and has the summary hold the ones of the table. The summary is not read
// by another goroutine yet where it holds a rope that is not in the table: only such a field is written.
func (t *ropeTable) share(sum *Summary) {
	t.mu.Lock()
	defer t.mu.Unlock()
	// moved are the ropes that the table has another node for, so that a part used twice is walked once
	moved := map[*rope]*rope{}
	set := func(p **rope) {
		if r := t.node(*p, moved); r != *p {
			*p = r
		}
	}
	for i := range sum.Outputs {
		elems := sum.Outputs[i].Elems
		for j := range elems {
			set(&elems[j].Steps)
			set(&elems[j].Lead)
		}
	}
	for _, sr := range sum.Sinks {
		set(&sr.Steps)
	}
}

// drop forgets the table (the ropes stay where they are held): no summary is made after it.
func (t *ropeTable) drop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.slots, t.n = nil, 0
}

// node is the rope of the table that is the same as r, which r becomes when there is none.
func (t *ropeTable) node(r *rope, moved map[*rope]*rope) *rope {
	if r == nil || r.h != 0 {
		return r
	}
	if m := moved[r]; m != nil {
		return m
	}
	var (
		h    uint32
		l, q *rope
	)
	if r.s != nil {
		h = hashRec(r.s)
	} else {
		l, q = t.node(r.l, moved), t.node(r.r, moved)
		h = mixHash(l.h, q.h)
	}
	h |= 1 // 0 says "not in the table"
	if 4*(t.n+1) > 3*len(t.slots) {
		t.grow()
	}
	mask := uint32(len(t.slots) - 1)
	i := (h >> 1) & mask
	for ; t.slots[i] != nil; i = (i + 1) & mask {
		c := t.slots[i]
		if c.h != h {
			continue
		}
		if r.s != nil && c.s != nil && sameRec(r.s, c.s) || r.s == nil && c.s == nil && c.l == l && c.r == q {
			moved[r] = c
			return c
		}
	}
	out := r
	if r.s == nil && (l != r.l || q != r.r) {
		// another node: r may be held elsewhere, so its parts are not changed
		out = &rope{l: l, r: q, n: r.n}
		moved[r] = out
	}
	out.h = h
	t.slots[i] = out
	t.n++
	return out
}

func (t *ropeTable) grow() {
	old := t.slots
	t.slots = make([]*rope, max(2*len(old), 1<<10))
	mask := uint32(len(t.slots) - 1)
	for _, r := range old {
		if r == nil {
			continue
		}
		i := (r.h >> 1) & mask
		for t.slots[i] != nil {
			i = (i + 1) & mask
		}
		t.slots[i] = r
	}
}

// mixHash joins two hashes, in this order.
func mixHash(a, b uint32) uint32 {
	x := (uint64(a)<<32 | uint64(b)) * 0x9e3779b97f4a7c15
	return uint32(x >> 32)
}

// hashRec hashes the fields of a record that tell most records apart; sameRec compares all of them.
func hashRec(rec *stepRec) uint32 {
	h := uint32(maphash.Comparable(ropeSeed, recKey{rec.Func, rec.Desc, rec.pos, rec.kind}))
	for _, n := range rec.notes() {
		if n != nil {
			h = mixHash(h, uint32(maphash.String(ropeSeed, n.Detail)))
		}
	}
	return h
}

type recKey struct {
	fn, desc string
	pos      cpos
	kind     stepKind
}

func sameRec(a, b *stepRec) bool {
	if a.Func != b.Func || a.Desc != b.Desc || a.pos != b.pos || a.kind != b.kind {
		return false
	}
	if a.Model != b.Model && (a.Model == nil || b.Model == nil || *a.Model != *b.Model) {
		return false
	}
	if a.rare == b.rare {
		return true
	}
	return a.rare != nil && b.rare != nil && a.rare.flat == b.rare.flat && slices.EqualFunc(a.rare.notes, b.rare.notes, sameNote)
}

// sameList is slices.Equal, without going over two lists that are one (the notes of a call site share the list of its
// candidates).
func sameList(a, b []string) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0] || slices.Equal(a, b))
}

// sameNote compares the fields of two notes (the pointers it holds, by the pointer), but StopsFlow: it is set on the note a
// function made, after the fixpoint too, and read from the notes of the functions, never from a path (flowstops.go).
func sameNote(a, b *Uncertainty) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Kind == b.Kind && a.AttributableTo == b.AttributableTo && a.Detail == b.Detail && a.Symbol == b.Symbol &&
		a.CoarsenedSCC == b.CoarsenedSCC && a.NarrowedFrom == b.NarrowedFrom &&
		a.Basis == b.Basis && a.Func == b.Func && a.Dependency == b.Dependency && a.Position == b.Position &&
		a.Snippet == b.Snippet && a.Recv == b.Recv && slices.Equal(a.Operands, b.Operands) &&
		a.pos == b.pos && a.saysCallee == b.saysCallee && a.depCandidates == b.depCandidates && a.depCallers == b.depCallers && a.global == b.global && a.globalPath == b.globalPath && a.seq == b.seq &&
		sameList(a.Candidates, b.Candidates)
}
