package probe

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/taint"
)

func TestBodiesWithoutTheRowsOfTheirPackage(t *testing.T) {
	r, err := Run(context.Background(), Config{
		Dir:       "testdata/own",
		Load:      []string{"./..."},
		Packages:  []string{"example.com/own"},
		RuleFiles: []string{"testdata/own.rows.yaml"},
		shipped:   []string{"testdata/own.shipped.yaml"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]FuncReport{}
	for _, f := range r.Funcs {
		got[f.Symbol] = f
	}
	for name, want := range map[string][]string{
		// the row of Inner, a function of the same package, does not stand for its body: its second argument is lost there
		"example.com/own.Outer": {"arg0>result0: match", "arg1>: match"},
		"example.com/own.Inner": {"arg0>result0: match", "arg1>result0: not in the body"},
		// the row of a function of another package stands for it as before
		"example.com/own.Across": {"arg0>result0: match", "arg1>result0: not in the row"},
		// an instance of generic code has the rows of its origin, which are dropped with its body
		"example.com/own.OuterGen": {"arg0>result0: match", "arg1>: match"},
		"example.com/own.OuterBox": {"arg0>result0: match", "arg1>: match"},
		// an interface has no body: its row stays, also where the compiler makes a function of its method
		"example.com/own.ThroughBound": {"arg0>: match", "arg1>result0: match"},
		// a function without a body has its row alone to say what it does
		"example.com/own.ThroughAsm": {"arg0>result0: match"},
		// a flow that the bodies show only with a row of the package is not held against the row that says it
		"(*example.com/own.Reg).Var": {"recv>result0: cannot confirm"},
	} {
		f := got[name]
		if have := lines(f); !slices.Equal(have, want) {
			t.Errorf("%s (%s): got %q, want %q", name, f.Why, have, want)
		}
	}
	for _, e := range got["(*example.com/own.Reg).Var"].Entries {
		if e.Reason != onlyWithOwnRows {
			t.Errorf("Var: reason %q, want %q", e.Reason, onlyWithOwnRows)
		}
	}
	if !slices.Contains(r.NoBody, "example.com/own.Asm") {
		t.Errorf("the function whose row stays is not listed: %q", r.NoBody)
	}
}

// The origin of a generic function is converted when its package is probed, which is not so when only its callers are
// asked about: the row of an instance is dropped all the same.
func TestTheRowsOfInstancesAreDroppedFromTheirCallers(t *testing.T) {
	r, err := Run(context.Background(), Config{
		Dir:       "testdata/own",
		Load:      []string{"./..."},
		Funcs:     []string{"example.com/own.OuterGen", "example.com/own.OuterBox"},
		RuleFiles: []string{"testdata/own.rows.yaml"},
		shipped:   []string{"testdata/own.shipped.yaml"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Funcs) != 2 {
		t.Fatalf("got %d functions, want 2", len(r.Funcs))
	}
	for _, f := range r.Funcs {
		if have, want := lines(f), []string{"arg0>result0: match", "arg1>: match"}; !slices.Equal(have, want) {
			t.Errorf("%s (%s): got %q, want %q", f.Symbol, f.Why, have, want)
		}
	}
}

// A run with the rows of the package that was stopped did not look: what it did not find is not held against a row.
func TestAStoppedRunWithTheRowsOfThePackageDeniesNothing(t *testing.T) {
	seen := map[*sg.Program]bool{}
	r, err := Run(context.Background(), Config{
		Dir:       "testdata/own",
		Load:      []string{"./..."},
		Funcs:     []string{"example.com/own.Inner"},
		RuleFiles: []string{"testdata/own.rows.yaml"},
		shipped:   []string{"testdata/own.shipped.yaml"},
		tune: func(o *taint.Options, part *sg.Program) {
			// the second run on a part is the one with the rows
			if seen[part] {
				o.Timeout = time.Nanosecond
			}
			seen[part] = true
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	f := r.Funcs[0]
	want := []string{"arg0>result0: match", "arg1>result0: cannot confirm"}
	if have := lines(f); !slices.Equal(have, want) || f.Entries[1].Reason != ownRowsUnknown {
		t.Errorf("got %q %+v, want %q", have, f.Entries, want)
	}
}
