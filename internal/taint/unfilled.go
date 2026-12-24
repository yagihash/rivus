package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A callee reads a cell below one of its parameters and reaches a sink with it (its summary has a SinkReach of that
// parameter). When the caller passes an object that it made itself, and no cell of it holds anything where the callee reads,
// the read finds nothing and the sink is dropped: a summary can only say "what comes in at a parameter", so it cannot say "what
// somebody puts in this object later". That is how a constructor that starts a reader of the object it builds (a goroutine that
// ranges over its channel, a callback that listens to its stream) loses the flow that the caller of the constructor fills in.
//
// The sink is not lost silently: once the cells of the function are final, a read that still found nothing is said, at the
// place of the sink (the place that a path of a flow names), as concurrency (the order of what fills the cell and what reads it
// is not modelled). A read that found something by then (the function fills the cell itself, in any order) says nothing, and nor
// does a function that keeps the object to itself (nobody else can fill it).

// unfilledRead is a sink read that the cells of the caller had nothing for: the cell that was read, and the sink.
type unfilledRead struct {
	site string
	cell Loc
}

// pendUnfilled keeps the cells of an object made in this function that the sink reach sr of a callee reads below the object.
// A parameter, a global and the value of a variable itself (no path below it) are not kept: a parameter carries the read to the
// callers in its own summary, and a value that carries nothing is the plain case of a call that has no taint to pass.
func (s *state) pendUnfilled(sr *SinkReach, argv []*sg.Value) {
	ep := sr.Elem.Path()
	var locs []Loc
	given, viaResult := false, false
	if i, ok := resultIndex(sr.Elem.Param); ok {
		// the callee's own sink read of what its result holds (resultseed.go): the same call, one function up
		if i >= len(s.resBind) {
			return
		}
		locs, viaResult = []Loc{{s.resBind[i], ""}}, true
	} else {
		if int(sr.Elem.Param) >= len(argv) || sr.Elem.Param < 0 {
			return
		}
		arg := argv[sr.Elem.Param]
		given = slices.Contains(s.rowWith, arg)
		locs = s.locs(arg)
	}
	for _, l := range locs {
		cell := Loc{l.Root, l.Path + ep}
		switch rp, _ := normPath(cell.Path); {
		case (madeHere(l.Root) || viaResult && madeValue(l.Root)) && rp != "":
		case given && madeValue(l.Root):
			// a callback is handed a value of the call (the stream it listens to, the list it runs over): it is run on what is put
			// into that value, which may be later
		default:
			continue
		}
		p := unfilledRead{sr.Site, cell}
		if !s.unfilledSeen[p] {
			if s.unfilledSeen == nil {
				s.unfilledSeen = map[unfilledRead]bool{}
			}
			s.unfilledSeen[p] = true
			s.unfilled = append(s.unfilled, p)
		}
	}
}

// madeHere reports whether the root is an object allocated by an instruction of the function.
func madeHere(r Root) bool {
	return r.V != nil && r.V.Kind == sg.KResult && r.V.Instr != nil && r.V.Instr.Op == ir.OpAlloc
}

// madeValue reports whether the root is a value that an instruction of the function made (not a parameter or a global).
func madeValue(r Root) bool {
	return r.V != nil && r.V.Kind == sg.KResult && r.V.Instr != nil
}

// handedOut is the set of roots that the function hands out: the roots of a returned value, the roots that a store puts into a
// cell of a parameter or a global (the caller, or any other function, reaches that cell after the call and can put into the
// object at once or later, as it can into a returned one), and what a store puts into a cell of one of those roots (a pair that
// keeps a made object in a field). Only an object in it can have its cell filled by somebody else: an object that stays in the
// function is filled here, in any order, or not at all.
// A returned object itself is carried by the summary (resultseed.go), so the note is left for what is reached through a field of
// the result, through an argument or through a global, which the result element does not name.
func (s *state) handedOut() map[Root]bool {
	out := map[Root]bool{}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn && in.Op != ir.OpGlobalStore {
				continue
			}
			for _, r := range in.Args {
				for _, l := range s.locs(r) {
					out[l.Root] = true
				}
			}
		}
	}
	for grown := true; grown; {
		grown = false
		for _, b := range s.fn.Blocks {
			for _, in := range b.Instrs {
				n := len(in.Args)
				if (in.Op != ir.OpStore && in.Op != ir.OpFieldStore && in.Op != ir.OpIndexStore) || n < 2 {
					continue
				}
				held := false
				for _, a := range in.Args[:n-1] {
					for _, l := range s.locs(a) {
						held = held || out[l.Root] || l.Root.V != nil && !madeValue(l.Root)
					}
				}
				if !held {
					continue
				}
				for _, l := range s.locs(in.Args[n-1]) {
					if !out[l.Root] {
						out[l.Root] = true
						grown = true
					}
				}
			}
		}
	}
	return out
}

// unfilledReads says the reads that pendUnfilled kept and that nothing filled, once the cells are final.
func (s *state) unfilledReads() {
	if s.inDep() || len(s.unfilled) == 0 {
		s.unfilled, s.unfilledSeen = nil, nil
		return
	}
	out := s.handedOut()
	for _, p := range s.unfilled {
		if !out[p.cell.Root] || len(s.collect(p.cell)) > 0 {
			continue
		}
		s.unfilledLeft = append(s.unfilledLeft, p)
		site := s.eng.sites.ByID[p.site]
		if site == nil {
			continue
		}
		u := newUncertainty(KindConcurrency, "a sink here reads a cell of an object that this function made and that holds nothing yet (a reader that was started here, a goroutine or a callback, may be given what a later caller puts in it): the summary cannot carry the sink back to that caller, so the flow that fills the cell is not followed to it", "")
		u.Func = site.Func
		if u.Func == "" {
			u.Func = s.eng.funcID(s.fn)
		}
		u.pos = site.Pos()
		s.uncertain = append(s.uncertain, u)
	}
	s.unfilled, s.unfilledSeen = nil, nil
}
