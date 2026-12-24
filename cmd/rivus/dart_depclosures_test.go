package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// The closures that a Dart dependency makes carry only a part of what they captured, and only when they are nothing
// but arguments of calls (internal/taint/capcells.go, capCarried): carrying all of it for the closures of testdata/dart/depclosures/dep.dart, the shape of the decoders of package:archive, does not come to
// an end. The work is bounded here, not the time. A function of app.dart that ends in F has a flow, one that ends in C
// has none, one that ends in M has a flow that is not followed for that reason.
func TestDartDependencyClosuresDoNotBlowUp(t *testing.T) {
	t.Parallel()
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dart", "depclosures", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	app := read("app.dart")
	rep := dartHostedDep(t, app, read("dep.dart"))
	// a run that gives up on functions of the dependency reads the code again without them, and its stats are of that
	// second reading
	if rep.Summary.Reanalysis != nil {
		t.Errorf("analysed again without functions of the dependency: %+v", rep.Summary.Reanalysis.Removed)
	}
	if !rep.Stats.Converged {
		t.Error("the analysis did not converge")
	}
	// about 10,000 when the closures that the dependency makes carry their part, millions (and not converged) when they carry all
	if rep.Stats.AddsTotal > 50_000 {
		t.Errorf("adds_total %d, want at most 50000", rep.Stats.AddsTotal)
	}
	// the flow of madeM is lost, and it is said
	if !slices.ContainsFunc(rep.Uncertainties, func(u *taint.Uncertainty) bool {
		return strings.HasPrefix(u.Detail, "capture_unbound: the closure that this call got back")
	}) {
		t.Error("no capture_unbound note on the closure that the dependency returns")
	}
	seen := sinkFuncs(rep)
	cases := regexp.MustCompile(`(?m)^void (\w+[FCM])\(`).FindAllStringSubmatch(app, -1)
	if len(cases) < 6 {
		t.Fatalf("only %d cases read from app.dart", len(cases))
	}
	for _, m := range cases {
		name := m[1]
		if want := name[len(name)-1] == 'F'; seen[name] != want {
			t.Errorf("%s: finding %v, want %v", name, seen[name], want)
		}
	}
}
