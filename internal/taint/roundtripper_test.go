package taint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/testutil"
)

// A call of http.Client in a program with its own RoundTripper is noted at the line, once (testdata/go/cases/roundtripper),
// and no call is in a program that has none (testdata/go/cases/roundtripperstd).
func TestOwnRoundTripperIsNoted(t *testing.T) {
	res, _ := runCase(t, "roundtripper")
	src, err := os.ReadFile(testutil.Testdata() + "/cases/roundtripper/roundtripper.go")
	if err != nil {
		t.Fatal(err)
	}
	var want, got []int
	for i, l := range strings.Split(string(src), "\n") {
		if strings.Contains(l, "// @note(") {
			want = append(want, i+1)
		}
	}
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported && strings.Contains(u.Detail, "(*example.com/cases/cases/roundtripper.rec).RoundTrip") &&
			strings.Contains(u.Detail, "roundtripper.val).RoundTrip") && strings.Contains(u.Detail, "roundtripper.gen[T]).RoundTrip") {
			got = append(got, u.Position.Line)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("noted lines %v, want %v (%d uncertainties)", got, want, len(res.Uncertainties))
	}
}

// A signature written with type aliases is the same one (testdata/go/cases/roundtripperalias).
func TestRoundTripperDeclaredWithAliasesIsNoted(t *testing.T) {
	res, _ := runCase(t, "roundtripperalias")
	if !slices.ContainsFunc(res.Uncertainties, func(u *Uncertainty) bool {
		return u.Kind == KindUnsupported && strings.Contains(u.Detail, "roundtripperalias.aliased).RoundTrip")
	}) {
		t.Errorf("not noted: %d uncertainties", len(res.Uncertainties))
	}
}

func TestNoOwnRoundTripperIsNotNoted(t *testing.T) {
	res, _ := runCase(t, "roundtripperstd")
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported {
			t.Errorf("noted: %s: %s", u.Func, u.Detail)
		}
	}
}

// A RoundTripper that only a dependency has (testdata/go-dep-roundtripper) is not the program's. Read without the
// dependency's source, the program has the wrappers that the compiler made for its method; with it, the method itself.
func TestRoundTripperOfADependencyIsNotNoted(t *testing.T) {
	for name, tc := range map[string]struct {
		opts gossa.Options
		dep  bool // the Dep mark of the RoundTrip that is read
	}{
		"wrappers": {gossa.Options{}, false},
		"body":     {gossa.Options{Deps: true, DepDirs: []string{"../lib"}}, true},
	} {
		t.Run(name, func(t *testing.T) {
			prog := loadIRWith(t, tc.opts, filepath.Join(testutil.Testdata(), "..", "go-dep-roundtripper", "app"), "./...")
			if !slices.ContainsFunc(prog.ir.Funcs, func(f *ir.Func) bool {
				return f.Dep == tc.dep && strings.HasSuffix(f.Symbol, ".Transport).RoundTrip")
			}) {
				t.Fatal("the RoundTrip of the dependency is not read: the case checks nothing")
			}
			rules := testutil.Rules(t)
			rules.Expand(prog.gossa, 0)
			res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
			for _, u := range res.Uncertainties {
				if u.Kind == KindUnsupported {
					t.Errorf("noted: %s: %s", u.Func, u.Detail)
				}
			}
		})
	}
}
