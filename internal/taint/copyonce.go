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
// looked at again. The first of the four is known only to the copy (copyOnce); the other three are numbered for each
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
	// mg is the mark and the guards of each found, numbered by pairs (-1: too many to be told apart)
	mg    []int8
	pairs []copyPair
	// ids are the numbers of the elements in each case, made when a copy first meets the case; num how many they are
	ids [classCut + classWidened + 1][]int32
	num [classCut + classWidened + 1]int32
}

type copyPair struct {
	mark   flowMark
	guards []Guard
}

// copyStamp is what of the state the numbers were made from: the guards of the chains, the marks, and what a copy does to
// the elements that it reads (state.carried, copyAnyType).
type copyStamp struct {
	epoch, lowers   int
	anyType, noChar bool
}

func (s *state) copyStamp() copyStamp {
	return copyStamp{epoch: s.guardEpoch, lowers: s.lowers, anyType: s.copyAnyType, noChar: s.noChar}
}

// stands says whether nothing that the numbers were made from changed.
func (c *copyClasses) stands(s *state) bool {
	return c.stamp == s.copyStamp()
}

// copyElem is the element of f as a copy carries it.
func (s *state) copyElem(f found) Elem {
	if s.copyAnyType {
		f.E = f.E.anyType()
	}
	return s.carried(f)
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
	cl := &copyClasses{stamp: s.copyStamp(), mg: make([]int8, len(c.found))}
	for i, f := range c.found {
		cl.mg[i] = cl.pair(s, f)
	}
	c.classes = cl
	return cl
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
	if c.ids[v] == nil {
		ids, seen := make([]int32, len(fs)), map[copyClassKey]int32{}
		for j, f := range fs {
			if c.mg[j] < 0 {
				ids[j] = -1
				continue
			}
			k := copyClassKey{e: s.copyElem(f), mg: c.mg[j]}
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
		c.ids[v], c.num[v] = ids, int32(len(seen))
	}
	return c.ids[v][i]
}

// copyOnce is what one copy has looked at.
type copyOnce struct {
	s       *state
	fs      []found
	classes *copyClasses // nil: every element is looked at
	cells   map[copyCellKey]*copyCell
	// the cell of the place that was asked for last
	key  copyCellKey
	cell *copyCell
}

// copyCellKey is the cell of the destination (whether its path was cut is the case of the number). In a Dart function, a
// write whose path is cut also records the name that the cut dropped (noteCut), so the places of two paths are not one
// there (full).
type copyCellKey struct {
	loc  Loc
	full string
}

type copyCell struct {
	seen [classCut + classWidened + 1][]uint64
}

func (s *state) onceFor(c *collected) copyOnce {
	return copyOnce{s: s, fs: c.found, classes: s.classesOf(c)}
}

// mark is a bit of what a copy has looked at (the zero mark: the element is not compared).
type copyMark struct {
	word *uint64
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
	// placeBelow works the place out anew, in the same memory, when the path below the source changes
	key := copyCellKey{loc: p.loc}
	if p.trunc && s.fn != nil && ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart {
		key.full = p.norm
	}
	if o.cell == nil || key != o.key {
		cell := o.cells[key]
		if cell == nil {
			if o.cells == nil {
				o.cells = map[copyCellKey]*copyCell{}
			}
			cell = &copyCell{}
			o.cells[key] = cell
		}
		o.key, o.cell = key, cell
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
	id := o.classes.number(s, o.fs, v, i)
	if id < 0 {
		return false, copyMark{}
	}
	if o.cell.seen[v] == nil {
		o.cell.seen[v] = make([]uint64, (o.classes.num[v]+63)/64)
	}
	m := copyMark{&o.cell.seen[v][id/64], 1 << (id % 64)}
	return *m.word&m.bit != 0, m
}

// done marks the element as looked at. Where a chain or a mark changed meanwhile, again finds it at the next element,
// before a bit is read.
func (m copyMark) done() {
	if m.word != nil {
		*m.word |= m.bit
	}
}
