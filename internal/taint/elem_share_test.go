package taint

import (
	"reflect"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/testutil"
)

func sharedColumn(t *elemTable, col []OutElem) []OutElem {
	sum := &Summary{Outputs: []Output{{Kind: OutResult, Elems: col}}}
	t.share(sum)
	return sum.Outputs[0].Elems
}

// column is a column of an element with something in every list, built anew on each call, with room to spare.
func column() []OutElem {
	return append(make([]OutElem, 0, 4), OutElem{
		E:        Elem{}.WithPath("a"),
		Guards:   []Guard{{Func: "f", Params: []int{1}, Cond: "x", Call: &GuardCall{Caller: "g", Args: []GuardArg{{Param: 1}}}, disp: &dispatchSpec{recv: "T", all: []string{"T", "U"}}}},
		CutNames: []string{"n"},
	})
}

func TestElemTableMakesOneColumnOfEqualColumns(t *testing.T) {
	var table elemTable
	first := sharedColumn(&table, column())
	if len(first) != 1 || cap(first) != 1 {
		t.Errorf("held as %d of capacity %d, want exactly the length", len(first), cap(first))
	}
	if !reflect.DeepEqual(first, column()) {
		t.Errorf("column after sharing = %+v, want %+v", first, column())
	}
	if other := sharedColumn(&table, column()); &other[0] != &first[0] {
		t.Error("equal columns are not one")
	}
	differs := map[string]func(*OutElem){
		"E":                     func(o *OutElem) { o.E = o.E.WithPath("b") },
		"Steps":                 func(o *OutElem) { o.Steps = &rope{n: 1} },
		"Lead":                  func(o *OutElem) { o.Lead = &rope{n: 1} },
		"KeepShape":             func(o *OutElem) { o.KeepShape = true },
		"mark":                  func(o *OutElem) { o.mark = markGuessed },
		"Flat":                  func(o *OutElem) { o.Flat++ },
		"CutNames":              func(o *OutElem) { o.CutNames[0] = "m" },
		"no guard":              func(o *OutElem) { o.Guards = nil },
		"Guard.Polarity":        func(o *OutElem) { o.Guards[0].Polarity = true },
		"Guard.Params":          func(o *OutElem) { o.Guards[0].Params[0] = 2 },
		"Guard.k":               func(o *OutElem) { o.Guards[0].k = "k" },
		"Guard.Call":            func(o *OutElem) { o.Guards[0].Call = nil },
		"GuardCall.Args":        func(o *OutElem) { o.Guards[0].Call.Args[0].ArgIndex = 2 },
		"GuardCall.Snippet":     func(o *OutElem) { o.Guards[0].Call.Snippet = "s" },
		"dispatchSpec.all":      func(o *OutElem) { o.Guards[0].disp.all[1] = "V" },
		"dispatchSpec.heirs":    func(o *OutElem) { o.Guards[0].disp.heirs = []string{"W"} },
		"dispatchSpec.ids":      func(o *OutElem) { o.Guards[0].disp.ids = []string{"h"} },
		"a second element":      nil,
		"dispatchSpec.fnID":     func(o *OutElem) { o.Guards[0].disp.fnID = "h" },
		"Guard.Func":            func(o *OutElem) { o.Guards[0].Func = "h" },
		"Guard.Cond":            func(o *OutElem) { o.Guards[0].Cond = "y" },
		"Guard.fn":              func(o *OutElem) { o.Guards[0].fn = &sg.Func{} },
		"Guard.pos":             func(o *OutElem) { o.Guards[0].pos.Line = 2 },
		"Guard.block":           func(o *OutElem) { o.Guards[0].block = 2 },
		"Guard.cond":            func(o *OutElem) { o.Guards[0].cond = &sg.Value{} },
		"GuardCall.Caller":      func(o *OutElem) { o.Guards[0].Call.Caller = "h" },
		"GuardCall.fn":          func(o *OutElem) { o.Guards[0].Call.fn = &sg.Func{} },
		"GuardCall.instr":       func(o *OutElem) { o.Guards[0].Call.instr = &sg.Instr{} },
		"GuardCall.pos":         func(o *OutElem) { o.Guards[0].Call.pos.Line = 2 },
		"dispatchSpec.recv":     func(o *OutElem) { o.Guards[0].disp.recv = "V" },
		"dispatchSpec.field":    func(o *OutElem) { o.Guards[0].disp.field = "f" },
		"dispatchSpec.env":      func(o *OutElem) { o.Guards[0].disp.env = "e" },
		"dispatchSpec.captured": func(o *OutElem) { o.Guards[0].disp.captured = true },
		"dispatchSpec.boundBy":  func(o *OutElem) { o.Guards[0].disp.boundBy = "w" },
		"dispatchSpec.bound":    func(o *OutElem) { o.Guards[0].disp.bound = 1 },
	}
	for name, change := range differs {
		col := column()
		if change == nil {
			col = append(col, col[0])
		} else {
			change(&col[0])
		}
		// The hash of the first column is given, so that the comparison alone keeps them apart, also for a hashed field.
		if got := table.column(col, hashColumn(first)); &got[0] == &first[0] {
			t.Errorf("%s: columns that differ are one", name)
		}
	}
}

// The fields of an element and of its guards are listed, so that a field added later is not merged away unseen. That
// each one is compared is checked by the rows of differs in TestElemTableMakesOneColumnOfEqualColumns.
func TestElemTableComparesEveryField(t *testing.T) {
	for _, c := range []struct {
		typ    reflect.Type
		fields []string
	}{
		{reflect.TypeFor[OutElem](), []string{"E", "Steps", "Lead", "Guards", "CutNames", "KeepShape", "mark", "Flat"}},
		{reflect.TypeFor[Guard](), []string{"Func", "Params", "Cond", "Polarity", "Call", "disp", "fn", "pos", "block", "cond", "k"}},
		{reflect.TypeFor[GuardCall](), []string{"Caller", "Snippet", "Args", "fn", "instr", "pos"}},
		{reflect.TypeFor[dispatchSpec](), []string{"recv", "all", "field", "captured", "boundBy", "bound", "heirs", "fnID", "env", "ids"}},
	} {
		var got []string
		for i := range c.typ.NumField() {
			got = append(got, c.typ.Field(i).Name)
		}
		if !reflect.DeepEqual(got, c.fields) {
			t.Errorf("%s has the fields %v: compare the new ones in elem_share.go and list them here", c.typ, got)
		}
	}
}

// A summary that holds a shared column is changed by joining, clipping and appending: the other holder sees none of it.
func TestSharedColumnIsNotChangedThroughOneSummary(t *testing.T) {
	var table elemTable
	summary := func() *Summary {
		sum := &Summary{Func: "f", Outputs: []Output{{Kind: OutResult, Elems: column()}}}
		table.share(sum)
		return sum
	}
	one, other := summary(), summary()
	if &one.Outputs[0].Elems[0] != &other.Outputs[0].Elems[0] {
		t.Fatal("the column is not shared")
	}
	more := column()
	more[0].E, more[0].CutNames = more[0].E.WithPath("b"), []string{"m"}
	more = append(more, column()[0])
	more[1].CutNames = []string{"o"}
	joined := joinSummaries(one, &Summary{Func: "f", Outputs: []Output{{Kind: OutResult, Elems: more}}})
	joined.clip()
	table.share(joined)
	_ = append(one.Outputs[0].Elems, OutElem{KeepShape: true})

	if !reflect.DeepEqual(other.Outputs[0].Elems, column()) {
		t.Errorf("the other summary has %+v, want %+v", other.Outputs[0].Elems, column())
	}
	if reflect.DeepEqual(joined.Outputs[0].Elems, column()) {
		t.Error("the join changed nothing: the test does not test what it says")
	}
}

func TestElemTableSharedByGoroutines(t *testing.T) {
	var (
		table elemTable
		wg    sync.WaitGroup
		got   [8][]*OutElem
	)
	for g := range got {
		wg.Go(func() {
			for i := range 3000 {
				col := column()
				col[0].E = col[0].E.WithPath(strconv.Itoa(i % 2000))
				got[g] = append(got[g], &sharedColumn(&table, col)[0])
			}
		})
	}
	wg.Wait()
	for g := range got {
		if !slices.Equal(got[g], got[0]) {
			t.Fatalf("goroutine %d holds other arrays than goroutine 0", g)
		}
	}
}

// The summaries of a run, also those of the analyses with function values given, hold one column for each equal content, for
// any number of workers. That they are the same summaries and findings for any number of workers is checked with the ropes
// (TestSummaryRopesAreSharedForAnyWorkers).
func TestSummaryColumnsAreSharedForAnyWorkers(t *testing.T) {
	t.Parallel()
	rules := testutil.Rules(t)
	for _, w := range []int{1, 2, 16} {
		l := loadIR(t, testutil.Testdata(), "./cases/...")
		opts := DefaultOptions()
		opts.Workers = w
		e := l.engine(l.sites(rules), rules, opts)
		e.Run()

		var sums []*Summary
		for _, s := range e.summaries {
			sums = append(sums, s)
		}
		for _, s := range e.specs {
			sums = append(sums, s.sum)
		}
		held := map[uint32][][]OutElem{}
		columns, arrays := 0, 0
		for _, s := range sums {
		outputs:
			for _, o := range s.Outputs {
				if len(o.Elems) == 0 {
					continue
				}
				columns++
				h := hashColumn(o.Elems)
				for _, c := range held[h] {
					if slices.EqualFunc(c, o.Elems, sameOutElem) {
						if &c[0] != &o.Elems[0] {
							t.Fatalf("workers %d: %s: two arrays for one column of %d elements", w, s.Func, len(c))
						}
						continue outputs
					}
				}
				held[h] = append(held[h], o.Elems)
				arrays++
			}
		}
		if arrays == 0 || columns <= arrays {
			t.Fatalf("workers %d: %d columns in %d arrays: nothing is shared", w, columns, arrays)
		}
	}
}
