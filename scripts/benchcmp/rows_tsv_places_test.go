package main

import (
	"bytes"
	"strings"
	"testing"
)

// placesResultJSON is a result with one finding whose path has three uncertainties: two dynamic dispatches (one with two candidates, one whose candidates
// have a "," in their names, a Go generic) and one of another kind.
const placesResultJSON = `{"findings":[{"source":{"position":{"file":"a.go","line":3,"column":2}},"sink":{"position":{"file":"b.go","line":7,"column":4}},"uncertainties":[
{"kind":"dynamic_dispatch","func":"pkg.F","candidates":["pkg.A.Run","pkg.B.Run"],"position":{"file":"a.go","line":4,"column":5}},
{"kind":"dynamic_dispatch","func":"pkg.G","candidates":["(*g.P[string, int]).Run","(*g.Q[int, int]).Run"],"position":{"file":"a.go","line":6,"column":1}},
{"kind":"container_element_imprecision","func":"pkg.H","position":{"file":"b.go","line":2,"column":3}}]}]}`

const (
	wantPlaces   = "container_element_imprecision@pkg.H@b.go:2:3\x1fdynamic_dispatch@pkg.F@a.go:4:5\x1fdynamic_dispatch@pkg.G@a.go:6:1"
	wantDispatch = "pkg.F@a.go:4:5=pkg.A.Run|pkg.B.Run\x1fpkg.G@a.go:6:1=(*g.P[string, int]).Run|(*g.Q[int, int]).Run"
)

// placesRow parses placesResultJSON and classifies the row of the finding, as the measurements do.
func placesRow(t *testing.T) Row {
	t.Helper()
	res, err := ParseResult(strings.NewReader(placesResultJSON), nil)
	if err != nil {
		t.Fatal(err)
	}
	truth := Truth{Fixture: "x", ID: "i", Func: "f", Flow: true, Type: "string", Source: Pos{"a.go", 3, 2}, Sink: Pos{"b.go", 7, 4}}
	rows := ClassifyAll("go", []Truth{truth}, res)
	if len(rows) != 1 {
		t.Fatalf("%d rows", len(rows))
	}
	return rows[0]
}

// lastColumns reads the last two columns of the only row of a TSV and checks that the header names them.
func lastColumns(t *testing.T, out string) (places, dispatch string) {
	t.Helper()
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("%d lines: %q", len(lines), out)
	}
	head, row := strings.Split(lines[0], "\t"), strings.Split(lines[1], "\t")
	if len(head) != len(row) {
		t.Fatalf("%d columns in the header, %d in the row", len(head), len(row))
	}
	n := len(head)
	if head[n-2] != "caveat_places" || head[n-1] != "dispatch_candidates" {
		t.Fatalf("header %v", head)
	}
	return row[n-2], row[n-1]
}

func checkPlacesColumns(t *testing.T, out string) {
	t.Helper()
	places, dispatch := lastColumns(t, out)
	if places != wantPlaces {
		t.Errorf("caveat_places %q, want %q", places, wantPlaces)
	}
	if dispatch != wantDispatch {
		t.Errorf("dispatch_candidates %q, want %q", dispatch, wantDispatch)
	}
	// the entries are told apart by U+001F, and the "," of a candidate's name does not split one
	if got := strings.Count(places, entrySep); got != 2 {
		t.Errorf("caveat_places has %d separators, want 2", got)
	}
	if got := strings.Split(dispatch, entrySep); len(got) != 2 || !strings.Contains(got[1], "string, int") {
		t.Errorf("dispatch_candidates entries %q", got)
	}
}

func TestProgTSVPlacesFromResult(t *testing.T) {
	var b bytes.Buffer
	if err := WriteProgTSV(&b, []progResult{{Lang: "go", Rows: []ProgRow{{Row: placesRow(t), Name: "p"}}}}); err != nil {
		t.Fatal(err)
	}
	// data_dependent and flat_causes come after the two columns (the columns are only added at the end)
	var cut []string
	for _, l := range strings.Split(strings.TrimRight(b.String(), "\n"), "\n") {
		l = l[:strings.LastIndex(l, "\t")]
		cut = append(cut, l[:strings.LastIndex(l, "\t")])
	}
	checkPlacesColumns(t, strings.Join(cut, "\n")+"\n")
}

func TestAxesTSVPlacesFromResult(t *testing.T) {
	var b bytes.Buffer
	if err := WriteAxesTSV(&b, []axesResult{{Lang: "go", Rows: []AxisRow{{Row: placesRow(t), Axis: "field", Variant: "v", Pair: "p"}}}}); err != nil {
		t.Fatal(err)
	}
	checkPlacesColumns(t, b.String())
}

func TestComboTSVPlacesFromResult(t *testing.T) {
	var b bytes.Buffer
	if err := WriteComboTSV(&b, []comboResult{{Lang: "go", Rows: []ComboRow{{Row: placesRow(t), Ctx: "c", Combo: "k"}}}}); err != nil {
		t.Fatal(err)
	}
	checkPlacesColumns(t, b.String())
}
