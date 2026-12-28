package taint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

// The walk is asked directly, with the source of the line marked "// @walk" and the sink of one function: some of these
// pairs are ones that the analysis does not report, where the walk must not say that the value reaches either.
func TestRecheckDoesNotJoinWhatNoRunJoins(t *testing.T) {
	const pkg = "example.com/cases/cases/recheckwalk."
	dir := testutil.Testdata()
	lines := map[string][]string{}
	for _, name := range []string{"walk.go", "rules.go"} {
		src, err := os.ReadFile(filepath.Join(dir, "cases", "recheckwalk", name))
		if err != nil {
			t.Fatal(err)
		}
		lines[name] = strings.Split(string(src), "\n")
	}
	prog := loadIR(t, dir, "./cases/recheckwalk")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	opts := DefaultOptions()
	opts.K = 2
	eng := prog.engine(st, rules, opts)
	eng.Run() // the sites that a label can arrive at are those of a run

	show, do := "("+pkg+"show).do", "("+pkg+"keep).do"
	for _, tc := range []struct {
		name    string
		sink    string // the function of the sink; the one of the source when empty
		path    []string
		reaches bool
	}{
		{name: "NotBothImplementations", sink: show, path: []string{do, show}},
		{name: "NotBothClosures", path: []string{pkg + "keepFn", pkg + "showFn"}, sink: pkg + "showFn"},
		{name: "RealOneAfterTheOther", sink: show, path: []string{do, show}, reaches: true},
		{name: "NotOverwrittenBelow"},
		{name: "RealBesideTheOverwritten", reaches: true},
		// one of the two runs writes over it: the walk says unknown rather than tell them apart
		{name: "RealOverwrittenOnOneSide"},
		{name: "NotTaintedPointerOverwritten"},
		{name: "RealTaintedPointerOtherField", reaches: true},
		{name: "RealFilledAgain", reaches: true},
		{name: "NotThePointerItself"},
		{name: "RealThroughPropagator", reaches: true},
		{name: "RealThroughCallback", sink: pkg + "RealThroughCallback$1", reaches: true},
		{name: "RealThroughImplicit", path: []string{"(" + pkg + "shown).String"}, reaches: true},
		{name: "RealBoxOfEachRound", path: []string{pkg + "fresh", pkg + "clean"}, reaches: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := pkg + tc.name
			sink := tc.sink
			if sink == "" {
				sink = source
			}
			var sourceID, sinkID []string
			for _, s := range st.Sites {
				switch {
				case s.Role == sites.RoleSource && s.Func == source && strings.Contains(lines[filepath.Base(s.Position.File)][s.Position.Line-1], "// @walk"):
					sourceID = append(sourceID, s.ID)
				case s.Role == sites.RoleSink && s.Func == sink:
					sinkID = append(sinkID, s.ID)
				}
			}
			if len(sourceID) != 1 || len(sinkID) != 1 {
				var all []string
				for _, s := range st.Sites {
					all = append(all, s.Func)
				}
				t.Fatalf("sources %v and sinks %v, want one of each in %v", sourceID, sinkID, all)
			}
			var steps []Step
			for _, fn := range slices.Concat([]string{source}, tc.path, []string{sink}) {
				steps = append(steps, Step{Func: fn})
			}
			got := eng.recheck(&Finding{
				Source: SiteRef{ID: sourceID[0], Func: source},
				Sink:   SiteRef{ID: sinkID[0], Func: sink},
				Paths:  []Path{NewPath(steps, 0)},
			})
			if got.reaches != tc.reaches {
				t.Errorf("reaches = %v (%s: %s), want %v", got.reaches, got.reason, got.detail, tc.reaches)
			}
		})
	}
}
