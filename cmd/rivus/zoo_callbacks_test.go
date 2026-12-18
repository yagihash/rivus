package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
)

// The rows of calls of the built-in model, called. A row says that a library function calls a function it is
// given, with what, and where its result goes. The check calls the function with a closure that records what it
// was given, and holds the row to it. The answer is the run (what the standard library does), not the model:
// a row that disagrees is a mistake of the model, and is corrected (not marked as a miss).

// cbObserved is what a harness wrote for one function (the same in the three languages).
type cbObserved struct {
	Symbol string `json:"symbol"`
	// Markers: the markers of the arguments that carry one, by position (recv, arg0 ...; as the model names them).
	Markers map[string]string `json:"markers"`
	// Calls: how many times the closure was called. Params: what it was called with, the first time (printed).
	Calls  int      `json:"calls"`
	Params []string `json:"params"`
	// Result: what the call returned, printed; for a row that writes a cell (`ret: recv[]`) the harness prints that cell instead.
	Result string `json:"result"`
	// Fn: which closure of the call the observation is of (`arg1`), when the call has more than one that a run calls
	// one of (`Map.update`: update, or ifAbsent). Empty: the call has one, and the observation holds every row of the symbol.
	Fn string `json:"fn"`
	// Row: the index of the row of the symbol that the observation is of, when rows of one function differ by the form
	// of the call that they stand for (`Function.apply`: positional, named). Nil: it holds every row.
	Row *int `json:"row"`
}

// cbRet is what the closures return, when they return something that can carry it (a string).
const cbRet = "Ж"

// uncheckedCalls are the rows that no harness calls, with the reason. A row of the model that is neither
// called nor here fails the test: it is a claim nobody holds to the run.
var uncheckedCalls = map[string]string{
	"std::sync::LazyLock::new": "the closure is called by the static's first read, in the initializer the loader synthesises; no harness reads a static through a marker. The flow is held by the zoo cell static_lazylock (TestZooRust)",
	"std::thread::scope":       "the row has `with: [arg0]` only for the loader (a closure that is not known needs the flow it stands for); the closure of the real call takes the Scope, which carries no marker a harness can read. The result is held by the cell and testdata/rust-flow (scope_ret)",
}

// checkCallbackRows holds the rows of calls of the rule sets (of one language: pick) to the observations.
func checkCallbackRows(t *testing.T, pick func(*model.RuleSet) bool, obs []cbObserved) {
	t.Helper()
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	bySym := map[string][]cbObserved{}
	for _, o := range obs {
		bySym[o.Symbol] = append(bySym[o.Symbol], o)
	}
	seen := map[string]bool{}
	declaredCell := map[string]bool{}
	rows := 0
	for _, rs := range sets {
		if !pick(rs) {
			continue
		}
		for _, p := range rs.Propagators {
			if len(p.Calls) == 0 {
				continue
			}
			if p.CallsCheckedByCell() {
				declaredCell[p.Symbol] = true
				// a row of a package: a cell holds it (TestCallsRowsAreHeldByCells), a harness does not run it
				if isStdlibSymbol(p.Symbol) {
					t.Errorf("%s: checked_by: cell is for a package; a row of the standard library is held by a harness", p.Symbol)
				}
				if len(bySym[p.Symbol]) > 0 {
					t.Errorf("%s: a harness calls a row that says checked_by: cell (a package of a third party is not run)", p.Symbol)
				}
				continue
			}
			if why, ok := uncheckedCalls[p.Symbol]; ok {
				_ = why
				continue
			}
			os := bySym[p.Symbol]
			if len(os) == 0 {
				t.Errorf("%s: a row of calls that no harness calls (call it, or write it in uncheckedCalls with the reason)", p.Symbol)
				continue
			}
			seen[p.Symbol] = true
			for i, row := range p.Calls {
				rows++
				held := false
				for _, o := range os {
					if o.Fn != "" && o.Fn != row.Fn {
						continue // the observation is of another closure of the call
					}
					if o.Row != nil && *o.Row != i {
						continue // the observation is of another row
					}
					held = true
					if msg := cbCheck(row, o); msg != "" {
						t.Errorf("%s calls[%d] (%s): %s", p.Symbol, i, fmt.Sprintf("fn: %s with: %v ret: %q", row.Fn, row.With, row.Ret), msg)
					}
				}
				if !held {
					t.Errorf("%s calls[%d] (fn: %s): no observation of its closure", p.Symbol, i, row.Fn)
				}
			}
		}
	}
	for sym := range bySym {
		if !seen[sym] && !declaredCell[sym] && uncheckedCalls[sym] == "" {
			t.Errorf("%s: called, but the model has no row of calls for it", sym)
		}
	}
	t.Logf("callbacks: %d rows of calls checked against the run (%d functions called)", rows, len(seen))
}

// cbCheck is what is wrong with the row, given what the run saw ("" when nothing is).
func cbCheck(row model.CallRow, o cbObserved) string {
	if o.Calls == 0 {
		return "the function did not call the closure"
	}
	markers := make([]string, 0, len(o.Markers))
	for _, m := range o.Markers {
		markers = append(markers, m)
	}
	sort.Strings(markers)
	contains := func(text, m string) bool { return strings.Contains(text, m) }
	// what the row says it is called with
	for k, sel := range row.With {
		if sel == "" {
			continue // the row leaves this parameter empty
		}
		m, ok := o.Markers[sel]
		if !ok {
			return fmt.Sprintf("with[%d] is %s, which the harness did not give a marker", k, sel)
		}
		if k >= len(o.Params) {
			return fmt.Sprintf("with[%d] is %s, and the closure was called with %d value(s)", k, sel, len(o.Params))
		}
		if !contains(o.Params[k], m) {
			return fmt.Sprintf("with[%d] is %s (marker %q), and the closure was called with %q", k, sel, m, o.Params[k])
		}
	}
	// what it is called with that the row does not say
	for k, p := range o.Params {
		for sel, m := range o.Markers {
			if k < len(row.With) && row.With[k] == sel {
				continue
			}
			if contains(p, m) {
				return fmt.Sprintf("the closure was called with the marker of %s as its parameter %d, and the row does not say so", sel, k)
			}
		}
	}
	// where the result goes
	toResult := strings.HasPrefix(row.Ret, "result") || strings.HasSuffix(row.Ret, "[]") || strings.HasSuffix(row.Ret, "[k]")
	if toResult && !contains(o.Result, cbRet) {
		return fmt.Sprintf("ret is %s, and what the closure returned (%q) is not in what the call returned or the cell it writes (%q)", row.Ret, cbRet, o.Result)
	}
	if row.Ret == "" && contains(o.Result, cbRet) {
		return fmt.Sprintf("the row drops what the closure returns, and it is in what the call returned (%q)", o.Result)
	}
	return ""
}

// TestZooCallbacksDart is the same for the core library of Dart (testdata/zoo-dart/callbacks/observe.dart).
func TestZooCallbacksDart(t *testing.T) {
	if os.Getenv("RIVUS_DART") == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "zoo-dart", "callbacks"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := zooDartCmd(t, dir, nil, "run", "observe.dart")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running it: %v\n%s", err, out)
	}
	var obs []cbObserved
	if err := json.Unmarshal(out, &obs); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	checkCallbackRows(t, func(rs *model.RuleSet) bool { return strings.HasPrefix(rs.Origin, "builtin:dart-") }, obs)
}

// TestZooCallbacksRust is the same for the standard library of Rust (testdata/zoo-rust/callbacks/observe.rs, std only,
// built by rustc).
func TestZooCallbacksRust(t *testing.T) {
	if os.Getenv("RIVUS_RUST") == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "zoo-rust", "callbacks"))
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(t.TempDir(), "observe")
	build := exec.Command("rustc", "+"+zooRustChannel(t), "--edition", "2021", "-o", exe, "observe.rs")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the harness: %v\n%s", err, out)
	}
	out, err := exec.Command(exe).Output()
	if err != nil {
		t.Fatalf("running it: %v\n%s", err, out)
	}
	var obs []cbObserved
	if err := json.Unmarshal(out, &obs); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	checkCallbackRows(t, func(rs *model.RuleSet) bool { return strings.HasPrefix(rs.Origin, "builtin:rust-") }, obs)
}

// TestZooCallbacksGo calls the functions of the standard library that the model has rows of calls for, with a
// closure that records what it was given (testdata/zoo-go/callbacks), and holds the rows to it.
func TestZooCallbacksGo(t *testing.T) {
	dir := zooRoot(t)
	exe := filepath.Join(filepath.Dir(binary), "zoo-callbacks")
	if out, err := zooCommand(dir, nil, "go", "build", "-tags", "zooexec", "-o", exe, "./cmd/callbacks").CombinedOutput(); err != nil {
		t.Fatalf("building the harness: %v\n%s", err, out)
	}
	out, err := zooCommand(dir, nil, exe).Output()
	if err != nil {
		t.Fatalf("running it: %v", err)
	}
	var obs []cbObserved
	if err := json.Unmarshal(out, &obs); err != nil {
		t.Fatal(err)
	}
	checkCallbackRows(t, func(rs *model.RuleSet) bool { return rs.Name == "rivus/go/callbacks@1" }, obs)
}
