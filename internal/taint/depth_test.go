package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/testutil"
)

// The fields of a Go project stay apart down to the fifth step, except in a recursive component and its callers
// (testdata/go/cases/fielddepth).
func TestGoFieldDepth(t *testing.T) {
	checkCase(t, "fielddepth")
}

// The records of a cut say the depth that was used, the result does not depend on the number of workers, and a depth that
// was given is taken as it is.
func TestGoFieldDepthOptions(t *testing.T) {
	rules := testutil.Rules(t)
	prog := loadIR(t, testutil.Testdata(), "./cases/fielddepth/...")
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	run := func(mod func(*Options)) (pairs []string, limits []string) {
		opts := DefaultOptions()
		mod(&opts)
		res := prog.engine(st, rules, opts).Run()
		for _, f := range res.Findings {
			pairs = append(pairs, pairKey(line{f.Source.Position.File, f.Source.Position.Line}, line{f.Sink.Position.File, f.Sink.Position.Line}))
		}
		for _, u := range res.Uncertainties {
			if strings.HasPrefix(u.Detail, "path_limit:") {
				limits = append(limits, u.Detail)
			}
		}
		slices.Sort(pairs)
		return pairs, limits
	}
	one, limits := run(func(o *Options) { o.Workers = 1 })
	eight, _ := run(func(o *Options) { o.Workers = 8 })
	if !slices.Equal(one, eight) {
		t.Errorf("findings depend on the workers:\n%v\n%v", one, eight)
	}
	if want := "at depth 5 (at depth 3 in "; len(limits) != 1 || !strings.Contains(limits[0], want) {
		t.Errorf("path_limit records = %q, want one with %q", limits, want)
	}
	given, limits := run(func(o *Options) { o.KGiven = true })
	// the reads of the other field in Four, Five, Call and Self
	if len(given) != len(one)+4 {
		t.Errorf("with -k 3 given: %d findings, want %d", len(given), len(one)+4)
	}
	if len(limits) != 1 || strings.Contains(limits[0], "cycle") || !strings.Contains(limits[0], "at depth 3 (in ") {
		t.Errorf("path_limit records with -k 3 given = %q", limits)
	}
}

// Only a function of a Go project outside the cycles gets the deeper paths, and only while -k is not given.
func TestProjectDepth(t *testing.T) {
	fn := func(id string, dep bool) *sg.Func { return &sg.Func{ID: id, Dep: dep} }
	cycle := fn("example.com/p.ping", false)
	for _, c := range []struct {
		name  string
		fn    *sg.Func
		given bool
		k     int
		want  int
	}{
		{"go project", fn("example.com/p.f", false), false, 3, 5},
		{"go dependency", fn("example.com/d.f", true), false, 3, 3},
		{"in or calling a cycle", cycle, false, 3, 3},
		{"-k given", fn("example.com/p.f", false), true, 3, 3},
		{"a default over the deep one", fn("example.com/p.f", false), false, 7, 7},
		{"dart project", fn("package:p/p.dart#f", false), false, 3, 3},
		{"rust project", fn("p::f", false), false, 3, 3},
		{"no function", nil, false, 3, 3},
	} {
		e := &Engine{opts: Options{K: c.k, KGiven: c.given}, shallow: map[*sg.Func]bool{cycle: true}}
		if got := e.projectDepth(c.fn); got != c.want {
			t.Errorf("%s: depth %d, want %d", c.name, got, c.want)
		}
	}
}

// The places of a read that is split between a pointer and its aliases are cut at the depth of the function, not at
// Options.K: cut at 3, the fields below would mix again.
func TestAddSplitDepth(t *testing.T) {
	s := &state{eng: &Engine{opts: Options{K: 3}}, fn: &sg.Func{ID: "example.com/p.f"}, isGo: true}
	got := map[Loc]bool{}
	s.addSplit(got, []Loc{{Path: "/a/b/c/d/e"}})
	if !got[Loc{Path: "/a/b/c/d/e"}] || len(got) != 1 {
		t.Errorf("got %v, want the path as it is", got)
	}
}
