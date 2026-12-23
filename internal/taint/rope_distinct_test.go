package taint

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// The reads of a rope that visit a shared part once are compared here with the reads of the path written out step by step,
// on ropes small enough to write out.

// sharedRope joins the records, and then the parts it has made with one another, so that parts are there many times.
func sharedRope(r *rand.Rand, recs []stepRec, joins, limit int) *rope {
	var parts []*rope
	for _, rec := range recs {
		parts = append(parts, leaf(rec))
	}
	top := parts[r.IntN(len(parts))]
	for range joins {
		a, b := parts[r.IntN(len(parts))], parts[r.IntN(len(parts))]
		// often the latest part is one of the two, so that the parts nest deeply
		switch r.IntN(3) {
		case 0:
			a = top
		case 1:
			b = top
		}
		if a.len()+b.len() > limit {
			continue
		}
		top = cat(a, b)
		parts = append(parts, top)
	}
	return top
}

func pickRecs(r *rand.Rand, pool []stepRec, n int) []stepRec {
	out := make([]stepRec, n)
	for i := range out {
		out[i] = pool[r.IntN(len(pool))]
	}
	return out
}

func written(r *rope) []Step {
	var out []Step
	r.each(func(s Step) bool { out = append(out, s); return true })
	return out
}

// walkState is all that a walk leaves behind.
func walkState(w *pathWalk) string {
	var b strings.Builder
	for _, pf := range w.order {
		var seeds []string
		for v := range maps.Keys(pf.seeds) {
			seeds = append(seeds, fmt.Sprintf("%p", v))
		}
		slices.Sort(seeds)
		fmt.Fprintf(&b, "%s seeds=%v returned=%v last, lastSeed:", pf.fn.ID, seeds, pf.returned)
		for _, v := range pf.lastSeed {
			fmt.Fprintf(&b, " %p", v)
		}
		for _, in := range pf.last {
			fmt.Fprintf(&b, " %p", in)
		}
		b.WriteString("\n")
	}
	if w.prev != nil {
		fmt.Fprintf(&b, "prev=%s\n", w.prev.fn.ID)
	}
	return b.String()
}

func TestTheWalkOfARopeForGuardedByIsTheWalkOfItsSteps(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/guardedby/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	e := prog.engine(st, rules, DefaultOptions())
	res := e.Run()

	var sources []*sites.Site
	for _, f := range res.Findings {
		if s := st.ByID[f.Source.ID]; s != nil {
			sources = append(sources, s)
		}
	}
	if len(sources) == 0 {
		t.Fatal("no source")
	}
	// the steps that a path can have: the places of the instructions of the fixture, in their functions
	var pool []stepRec
	for _, id := range slices.Sorted(maps.Keys(e.prog.ByID)) {
		if !strings.Contains(id, "cases/guardedby") {
			continue
		}
		for _, b := range e.prog.ByID[id].Blocks {
			for _, in := range b.Instrs {
				if !in.Pos.IsZero() && len(in.Dsts) > 0 {
					pool = append(pool, stepRec{Func: id, pos: packPos(in.Pos), kind: stepKind(len(pool) % 3)})
				}
			}
		}
	}
	// a step with no place, and one in a function that the program does not have
	pool = append(pool, stepRec{Func: pool[0].Func}, stepRec{Func: "none", pos: pool[0].pos})

	r := rand.New(rand.NewPCG(1, 2))
	checked := 0
	for trial := range 3000 {
		// a few functions and places, so that the parts of a path come back to where it has been
		first := r.IntN(len(pool) - 12)
		recs := pickRecs(r, pool[first:first+12], 2+r.IntN(6))
		recs = append(recs, pickRecs(r, pool, r.IntN(3))...)
		path := sharedRope(r, recs, 30, 2000)
		src := sources[r.IntN(len(sources))]

		flat, shared := e.newPathWalk(src), e.newPathWalk(src)
		for _, s := range written(path) {
			flat.step(s.Func, s.pos, s.kind)
		}
		shared.rope(path)
		if want, got := walkState(flat), walkState(shared); got != want {
			t.Fatalf("trial %d, %d steps: the walk differs\nwritten out:\n%s\nshared:\n%s", trial, path.len(), want, got)
		}
		want := e.guardedBy(src, written(path), nil)
		if got := e.guardedBy(src, nil, path); !slices.Equal(got, want) {
			t.Fatalf("trial %d: guarded_by = %v, want %v", trial, got, want)
		}
		checked += len(want)
	}
	if checked == 0 {
		t.Error("no path had a check")
	}
}

// facts is what a finding takes from steps, each in the order of first appearance.
func facts(steps []Step) []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range steps {
		k := fmt.Sprintf("%s|%s|%v|%p|%s", s.Func, s.Desc, s.pos, s.Model, s.Flat)
		for _, n := range slices.Concat(s.Notes, s.ReferenceNotes) {
			k += fmt.Sprintf("|%p", n)
		}
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

// randomRecs are records of every sort that decides whether a step is shown: with and without a place, a note or a call.
func randomRecs(r *rand.Rand, n int) []stepRec {
	out := make([]stepRec, n)
	for i := range out {
		rec := stepRec{Func: []string{"f", "g", "h"}[r.IntN(3)], Desc: fmt.Sprint(r.IntN(4)), kind: stepKind(r.IntN(3))}
		if r.IntN(3) == 0 {
			rec.pos = packPos(ir.Pos{File: "a.go", Line: 1 + r.IntN(4)})
		}
		if r.IntN(8) == 0 {
			rec.rare = &stepRare{notes: []*Uncertainty{newUncertainty(KindDepthLimit, fmt.Sprint(r.IntN(3)), "")}}
		}
		out[i] = rec
	}
	return out
}

func TestTheFactsOfASharedPathAreThoseOfItsSteps(t *testing.T) {
	e := &Engine{}
	r := rand.New(rand.NewPCG(3, 4))
	for trial := range 3000 {
		path := sharedRope(r, randomRecs(r, 2+r.IntN(6)), 30, 2000)
		full := e.keepSeqNotes(written(path))
		var shown []Step
		for i, st := range full {
			if shownStep(st, full, i) {
				shown = append(shown, st)
			}
		}
		if got, want := facts(e.factSteps(path)), facts(shown); !slices.Equal(got, want) {
			t.Fatalf("trial %d, %d steps: the facts differ\n got %q\nwant %q", trial, path.len(), got, want)
		}

		var once []*stepRec
		path.eachDistinct(func(rec *stepRec) bool { once = append(once, rec); return true })
		var inOrder []*stepRec
		path.eachRec(func(rec *stepRec) bool {
			if !slices.Contains(inOrder, rec) {
				inOrder = append(inOrder, rec)
			}
			return true
		})
		if !slices.Equal(once, inOrder) {
			t.Fatalf("trial %d: eachDistinct is not in the order of first appearance", trial)
		}
	}
}

func TestSameStepsOfSharedPathsIsThatOfTheirSteps(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	same := 0
	for trial := range 3000 {
		// two records that differ, or not, and the same joins for both sides: ropes of one shape
		recs := randomRecs(r, 2)
		for i := range recs {
			recs[i].rare, recs[i].kind = nil, 0
		}
		seed := r.Uint64()
		a := sharedRope(rand.New(rand.NewPCG(seed, 0)), recs, 12, 500)
		other := slices.Clone(recs)
		if r.IntN(2) == 0 {
			other = slices.Clone(randomRecs(r, 2))
		}
		b := sharedRope(rand.New(rand.NewPCG(seed, uint64(r.IntN(2)))), other, 12, 500)
		// and of other shapes for the same steps: joined one after the other
		var chain *rope
		a.eachRec(func(rec *stepRec) bool { chain = cat(chain, leaf(*rec)); return true })
		for _, y := range []*rope{b, chain} {
			want := a.len() == y.len() && sameFlat(a, y)
			if got := sameSteps(a, y); got != want {
				t.Fatalf("trial %d: sameSteps = %v, want %v", trial, got, want)
			}
			if want {
				same++
			}
		}
	}
	if same == 0 {
		t.Error("no pair was the same")
	}
}

// A path of 2^40 steps, which cannot be written out, is read and compared at once.
func TestAPathThatDoublesAtEachStepIsReadByItsParts(t *testing.T) {
	a, b := leaf(stepRec{Func: "f", Desc: "x"}), leaf(stepRec{Func: "f", Desc: "x"})
	for range 40 {
		a, b = cat(a, a), cat(b, b)
	}
	if a.len() != maxRopeLen || !sameSteps(a, b) {
		t.Errorf("len = %d, or not the same", a.len())
	}
	if got := (&Engine{}).factSteps(a); len(got) != 0 {
		t.Errorf("a step with neither a place nor a note is not shown, got %d", len(got))
	}
}

// Two paths of the same steps built in different shapes are compared step by step, and only up to maxFlatCompare: a
// longer pair counts as not the same, so its output is left unfolded.
func TestLongPathsOfDifferentShapesAreNotCompared(t *testing.T) {
	x := leaf(stepRec{Func: "f", Desc: "x"})
	part := cat(x, x)
	if !sameSteps(cat(x, part), cat(part, x)) {
		t.Error("short paths of the same steps in different shapes: not the same")
	}
	for part.len() < maxFlatCompare {
		part = cat(part, part)
	}
	if a := cat(x, part); sameSteps(a, cat(part, x)) {
		t.Errorf("paths of %d steps in different shapes were compared", a.len())
	}
}
