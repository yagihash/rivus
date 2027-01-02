package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
)

// Where a function writes while it walks down a tree, a copy reads the same element in very many cells below the source,
// and they land in one cell of the destination: its path is cut, or the cell widens, and what told them apart is gone.
// What a copy does with an element it read depends only on four things:
//
//   - the cell of the destination, after the cut (copyCellKey);
//   - the element as it is put there: without its type where the path is cut, without its path where the cell widens;
//   - the mark it arrives with;
//   - the guards of the chain it comes by.
//
// An element that has all four the same as an earlier one of this copy finds the cell as that one left it, and is not
// looked at again. Only where the path is cut or the cell widens: elsewhere nothing that told the elements apart is
// gone, and nearly every element is its own. The first of the four is known only to the copy (copyOnce); the other three are numbered for each
// answer of collect (copyClasses), so that the copies of one source, one to each alias of the destination at each visit,
// only look a number up.

// collected is one answer of collect, with what is worked out about it. It goes when the cache lets go of the answer,
// so that nothing is kept longer or for more answers than collect keeps them.
type collected struct {
	found   []found
	classes *copyClasses
}

// copyMin is how many elements an answer holds before it is worth numbering them.
const copyMin = 64

// maxCopyGuards is how many different pairs of a mark and guards are told apart in one answer: the elements of a pair
// above them are all looked at.
const maxCopyGuards = 32

// The cases that the number of an element depends on: the place is cut, and the cell takes it widened.
const (
	classCut = 1 << iota
	classWidened
)

// copyClasses numbers the elements of an answer of collect. The numbers stand while nothing that they were made from
// changes (stands).
type copyClasses struct {
	stamp copyStamp
	// mg is the mark and the guards of each found, numbered by pairs (-1: too many to be told apart); made with the
	// first numbers
	mg    []int8
	pairs []copyPair
	// ids are the numbers of the elements in each case, made when a copy first meets the case
	ids [classCut + classWidened + 1][]int32
}

type copyPair struct {
	mark   flowMark
	guards []Guard
}

// copyStamp is what of the state the numbers were made from: the guards of the chains, the marks, and what a copy does to
// the elements that it reads (state.carried). That a copy may forget their types (copyAnyType) is not in it: where
// elements are compared, either the path is cut, which forgets them too, or they are symbolic, which have none.
type copyStamp struct {
	epoch, lowers int
	noChar        bool
}

func (s *state) copyStamp() copyStamp {
	return copyStamp{epoch: s.guardEpoch, lowers: s.lowers, noChar: s.noChar}
}

// stands says whether nothing that the numbers were made from changed.
func (c *copyClasses) stands(s *state) bool {
	return c.stamp == s.copyStamp()
}

// classesOf are the numbers of the elements of the answer c (nil: its elements are all looked at). A seeded function
// value may be written over by a later element, and an order of reads and writes counts each write.
func (s *state) classesOf(c *collected) *copyClasses {
	if len(c.found) < copyMin || s.spec != nil || s.order != nil {
		return nil
	}
	if c.classes != nil && c.classes.stands(s) {
		return c.classes
	}
	c.classes = &copyClasses{stamp: s.copyStamp()}
	return c.classes
}

func (c *copyClasses) pair(s *state, f found) int8 {
	gs, over := s.guardsOfChain(f.Cell, f.Orig)
	if over {
		return -1
	}
	m := s.markOf(f)
	if i := slices.IndexFunc(c.pairs, func(p copyPair) bool { return p.mark == m && sameGuards(p.guards, gs) }); i >= 0 {
		return int8(i)
	}
	if len(c.pairs) == maxCopyGuards {
		return -1
	}
	c.pairs = append(c.pairs, copyPair{m, gs})
	return int8(len(c.pairs) - 1)
}

type copyClassKey struct {
	e    Elem
	mg   int8
	lost bool
}

// number is the number of the found i in the case v (-1: it is not compared).
func (c *copyClasses) number(s *state, fs []found, v, i int) int32 {
	if c.mg == nil {
		c.mg = make([]int8, len(fs))
		for j, f := range fs {
			c.mg[j] = c.pair(s, f)
		}
	}
	if c.ids[v] == nil {
		ids, seen := make([]int32, len(fs)), map[copyClassKey]int32{}
		for j, f := range fs {
			if c.mg[j] < 0 {
				ids[j] = -1
				continue
			}
			k := copyClassKey{e: s.carried(f), mg: c.mg[j]}
			if v&classCut != 0 {
				k.e = k.e.anyType()
			}
			if v&classWidened != 0 && k.e.Kind == Param && k.e.path != 0 {
				// the widening drops the part, and add says so for a part of a captured value (capMerged)
				k.lost = k.e.path.captured()
				k.e.path = 0
			}
			id, ok := seen[k]
			if !ok {
				id = int32(len(seen))
				seen[k] = id
			}
			ids[j] = id
		}
		c.ids[v] = ids
	}
	return c.ids[v][i]
}

// copyOnce is what one copy has looked at. It grows with that, not with the cells of the destination times the elements
// of the source: a bit for each number that a cell has seen, in words that are kept only where a bit is set.
type copyOnce struct {
	s       *state
	fs      []found
	classes *copyClasses // nil: every element is looked at
	cells   map[copyCellKey]int32
	words   map[copyWord]uint64
	// the cell and the word that were asked for last: the elements of one cell, and numbers that follow each other, come
	// one after another
	key  copyCellKey
	cell int32 // 0: none yet
	last copyWord
	bits uint64
}

// copyCellKey is the cell of the destination (whether its path was cut is the case of the number). In a Dart function, a
// write whose path is cut also records the name that the cut dropped (noteCut), so the places of two paths are not one
// there (full).
type copyCellKey struct {
	loc  Loc
	full string
}

// copyWord holds the bits of 64 numbers of one case in one cell.
type copyWord struct {
	cell, word int32
	v          uint8
}

func (s *state) onceFor(c *collected) copyOnce {
	return copyOnce{s: s, fs: c.found, classes: s.classesOf(c)}
}

// copyMark is the bit of an element that a copy looked at (the zero mark: the element is not compared).
type copyMark struct {
	o    *copyOnce
	word copyWord
	bit  uint64
}

// again says whether the found i, which lands at p, is as one that this copy looked at already. If not, done marks it
// once it was looked at.
func (o *copyOnce) again(i int, p *place) (bool, copyMark) {
	s := o.s
	if o.classes == nil {
		return false, copyMark{}
	}
	if !o.classes.stands(s) {
		o.classes = nil // a chain or a mark changed while the copy went on: what was compared may not stand
		return false, copyMark{}
	}
	if p.numeric {
		return false, copyMark{} // each try is counted (numeric_stops)
	}
	v := 0
	if p.trunc {
		v = classCut
	}
	// whether the cell widens is asked at each element: it may start to while the copy fills it (targetAt)
	if e := o.fs[i].E; e.Kind == Param && e.path != 0 {
		if p.held == nil {
			p.held = s.paramElems[p.loc]
		}
		if p.held != nil && *p.held > maxCellElems {
			v |= classWidened
		}
	}
	if v == 0 {
		return false, copyMark{}
	}
	id := o.classes.number(s, o.fs, v, i)
	if id < 0 {
		return false, copyMark{}
	}
	// placeBelow works the place out anew, in the same memory, when the path below the source changes
	key := copyCellKey{loc: p.loc}
	if p.trunc && s.fn != nil && ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart {
		key.full = p.norm
	}
	if o.cell == 0 || key != o.key {
		cell := o.cells[key]
		if cell == 0 {
			if o.cells == nil {
				o.cells, o.words = map[copyCellKey]int32{}, map[copyWord]uint64{}
			}
			cell = int32(len(o.cells) + 1)
			o.cells[key] = cell
		}
		o.key, o.cell = key, cell
	}
	m := copyMark{o: o, word: copyWord{cell: o.cell, word: id / 64, v: uint8(v)}, bit: 1 << (id % 64)}
	if m.word != o.last {
		o.last, o.bits = m.word, o.words[m.word]
	}
	return o.bits&m.bit != 0, m
}

// done marks the element as looked at. Where a chain or a mark changed meanwhile, again finds it at the next element,
// before a bit is read.
func (m copyMark) done() {
	if m.o == nil {
		return
	}
	bits := m.o.words[m.word] | m.bit
	m.o.words[m.word] = bits
	if m.word == m.o.last {
		m.o.bits = bits
	}
}
