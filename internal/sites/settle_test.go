package sites

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// Two sinks of one category at a call stand together: the call is a sink when any one of them is left, and only a call
// that conditions took every one of them from is counted as suppressed.
func TestSinksOfOneCategoryWithDifferentConditions(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod": "module app\n\ngo 1.27\n",
		"main.go": `package main

func write(kind, body string) {}

func both(b string)  { write("json", b) }
func first(b string) { write("xml", b) }
func other(b string) { write("html", b) }
func main()          {}
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sink := func(safe ...string) model.Sink {
		return model.Sink{Symbol: "app.write", Category: "xss", Args: []int{1}, Unless: model.Facts{ArgValue: &model.ArgValueCond{Arg: 0, Values: safe}}}
	}
	res := enumerateGo(t, dir, []string{"./..."}, model.Merge(&model.RuleSet{Sinks: []model.Sink{sink("json", "xml"), sink("json")}}))
	for fn, want := range map[string]bool{"app.both": false, "app.first": true, "app.other": true} {
		if got := find(res, fn, RoleSink, "app.write", 1) != nil; got != want {
			t.Errorf("%s: a sink = %v, want %v", fn, got, want)
		}
	}
	want := []Suppressed{{Lang: "go", Category: "xss", Reason: "arg_value", Count: 1}}
	if !reflect.DeepEqual(res.SuppressedByCondition, want) {
		t.Errorf("suppressed = %+v, want %+v", res.SuppressedByCondition, want)
	}
}

// What one sink alone says of a call is not said where another one reads the same operands.
func TestSettle(t *testing.T) {
	sink := func(arg int, unread bool) model.Sink {
		return model.Sink{Category: "xss", Args: []int{arg}, HeaderUnread: unread}
	}
	for _, tc := range []struct {
		name       string
		out        []model.Sink
		suppressed model.Sink
		unread     bool // of out[0]
		counted    int
	}{
		{"another reads the same operand", []model.Sink{sink(1, true), sink(1, false)}, sink(1, false), false, 0},
		{"another reads another operand", []model.Sink{sink(1, true), sink(0, false)}, sink(2, false), true, 1},
	} {
		e := &entryEnv{}
		e.settle(&ir.Func{ID: "a.F"}, &IRRef{}, ir.Instr{}, CallShape{N: 3}, tc.out, []suppressedSink{{tc.suppressed, "arg_value"}})
		if got := tc.out[0].HeaderUnread; got != tc.unread {
			t.Errorf("%s: header unread = %v, want %v", tc.name, got, tc.unread)
		}
		if got := len(e.suppressedCounts()); got != tc.counted {
			t.Errorf("%s: %d rows of suppressed, want %d", tc.name, got, tc.counted)
		}
	}
}

// Sinks that read parts of one operand read the same places only where the part is the same, or the other one reads the
// operand whole.
func TestSettleComparesParts(t *testing.T) {
	zero := 0
	part := func(field string) model.Sink {
		return model.Sink{Category: "xss", Args: model.NoArgs(), Parts: []model.SinkPart{{Arg: &zero, Field: field}}}
	}
	whole := model.Sink{Category: "xss", Args: []int{0}}
	recv := model.Sink{Category: "xss", Args: model.NoArgs(), Recv: true}
	recvPart := model.Sink{Category: "xss", Args: model.NoArgs(), Parts: []model.SinkPart{{Recv: true, Field: "A"}}}
	// the variadic elements of the last operand, which arg0 of this call is as a whole
	vararg := func(i int) model.Sink {
		return model.Sink{Category: "xss", Args: model.NoArgs(), Varargs: model.VarargSet{Index: []int{i}}}
	}
	every := model.Sink{Category: "xss", Args: model.NoArgs(), Varargs: model.VarargSet{All: true}}
	for _, tc := range []struct {
		name       string
		left, gone model.Sink
		counted    int
	}{
		{"the same variadic element", vararg(0), vararg(0), 0},
		{"another variadic element", vararg(1), vararg(0), 1},
		{"every variadic element over one", every, vararg(0), 0},
		{"one variadic element under every one", vararg(0), every, 1},
		{"the whole slice over an element", whole, vararg(0), 0},
		{"every element over the whole slice", every, whole, 0},
		{"one element under the whole slice", vararg(0), whole, 1},
		{"another part", part("B"), part("A"), 1},
		{"the same part", part("A"), part("A"), 0},
		{"the whole over a part", whole, part("A"), 0},
		{"a part under the whole", part("A"), whole, 1},
		{"the whole receiver over a part", recv, recvPart, 0},
		{"a part of the receiver under the whole", recvPart, recv, 1},
	} {
		e := &entryEnv{}
		e.settle(&ir.Func{ID: "a.F"}, &IRRef{}, ir.Instr{}, CallShape{N: 2, HasRecv: true}, []model.Sink{tc.left}, []suppressedSink{{tc.gone, "arg_value"}})
		if got := len(e.suppressedCounts()); got != tc.counted {
			t.Errorf("%s: %d rows of suppressed, want %d", tc.name, got, tc.counted)
		}
	}
}
