package taint

import (
	"encoding/binary"
	"slices"

	"github.com/yagihash/rivus/internal/sg"
)

// A function that walks a tree applies the summary of its callee to the same destinations with the same elements over
// and over, and nearly every time addsNothing says there is nothing to add. That answer, and only true, is remembered.
//
// What addsNothing reads of a cell only grows: a cell and its element stay, a hop that is plain stays plain, a hop that
// is unguarded stays so, a mark only gets lower (so lowering it again does nothing), the flags it sets stay set, and the
// writer it records for the order of the writes is recorded once for the instruction, which is in the key. So a true
// answer can turn false in two ways only:
//
//   - a cell of the list passes maxCellElems: targetOf widens the parts of parameters that go there from then on, to an
//     element that may not be there (widen);
//   - the answer compared the guards of two chains, and a chain changed (guardEpoch).
//
// Elements that lose their guards need nothing more. Those of the cells of the list have none to lose, as a true answer
// needs their hops plain. Those further up a chain change what the chain gives, and that moves guardEpoch; an answer that
// walked no chain rests on a hop that is unguarded, or on where the hop came from, and neither is taken back. (Where a
// hop comes from changes in writeOverFuncSeed only, of an element that addsNothing never says true of.)
type nothingMemo struct {
	// the guardEpoch at which the answer read the chains; noChain: it read none
	seen  map[nothingKey]int
	lists map[string]int // destination lists by content
	roots map[Root]uint32
	gen   []int         // by list: how many times one of its cells began to widen
	byLoc map[Loc][]int // the lists a cell is in
	buf   []byte
}

const noChain = -1

// nothingKey is all that addsNothing takes, and what it reads of the state that may differ between two questions.
type nothingKey struct {
	list, gen       int
	e               Elem
	from            ref
	mark            flowMark // as it gets to the place: targetMark adds only what the target says (placeMark)
	hasFrom, cutToo bool
	in              *sg.Instr // the writer that noteWrite records; nil where the order of the writes is not followed
}

// addsNothingTo is addsNothing for the targets of a list, with the true answers remembered. (targetOf also reads
// markChar, which applySummary turns off.)
func (s *state) addsNothingTo(list *dstList, e Elem, from ref, hasFrom, cutToo bool, m flowMark) bool {
	dsts := list.targets(s)
	if len(dsts) < 2 {
		return s.addsNothing(dsts, e, from, hasFrom, cutToo, m) // the memo would cost more than the look
	}
	if s.nothing == nil {
		s.nothing = &nothingMemo{seen: map[nothingKey]int{}, lists: map[string]int{}, roots: map[Root]uint32{}, byLoc: map[Loc][]int{}}
	}
	memo := s.nothing
	id := memo.id(list, dsts)
	k := nothingKey{list: id, gen: memo.gen[id], e: e, from: from, mark: s.placeMark(m), hasFrom: hasFrom, cutToo: cutToo}
	if s.order != nil {
		k.in = s.order.cur
	}
	if epoch, ok := memo.seen[k]; ok && (epoch == noChain || epoch == s.guardEpoch) {
		return true
	}
	walks := s.chainWalks
	if !s.addsNothing(dsts, e, from, hasFrom, cutToo, m) {
		return false
	}
	if s.chainWalks == walks {
		memo.seen[k] = noChain
	} else {
		memo.seen[k] = s.guardEpoch
	}
	return true
}

// id is a number that the lists with the same targets share: each application makes its lists anew. The order is not
// part of it, as a true answer does not depend on it.
func (m *nothingMemo) id(list *dstList, dsts []place) int {
	if list.id != 0 {
		return list.id - 1
	}
	each := make([]string, len(dsts))
	for i, p := range dsts {
		root, ok := m.roots[p.loc.Root]
		if !ok {
			root = uint32(len(m.roots))
			m.roots[p.loc.Root] = root
		}
		var flags byte
		if p.trunc {
			flags |= 1
		}
		if p.numeric {
			flags |= 2
		}
		b := append(binary.AppendUvarint(m.buf[:0], uint64(root)), flags)
		for _, path := range [...]string{p.loc.Path, p.norm} {
			b = append(binary.AppendUvarint(b, uint64(len(path))), path...)
		}
		m.buf = b
		each[i] = string(b)
	}
	slices.Sort(each)
	all := m.buf[:0]
	for _, c := range each {
		all = append(all, c...) // each says where it ends
	}
	m.buf = all
	id, ok := m.lists[string(all)]
	if !ok {
		id = len(m.gen)
		m.lists[string(all)] = id
		m.gen = append(m.gen, 0)
		for _, p := range dsts {
			m.byLoc[p.loc] = append(m.byLoc[p.loc], id)
		}
	}
	list.id = id + 1
	return id
}

// widen drops the answers of the lists that the cell at l is in: it has just passed maxCellElems. A list that is first
// seen after this has no answer from before.
func (m *nothingMemo) widen(l Loc) {
	if m == nil {
		return
	}
	for _, id := range m.byLoc[l] {
		m.gen[id]++
	}
}
