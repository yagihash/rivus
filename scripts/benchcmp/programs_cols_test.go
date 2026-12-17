package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDartCallCol: the column of rivus is the one of the truth plus the length of the name; a place that is not a name and a `(`, or is on the first line,
// has none.
func TestDartCallCol(t *testing.T) {
	dir := t.TempDir()
	body := "// first\nvar a = Msg(sourceString('s-data'), source('s-n'));\n  sink('k-db', n);\nvar b = c;\n"
	if err := os.WriteFile(filepath.Join(dir, "main.dart"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	col := dartCallCol(dir)
	for _, c := range []struct {
		p    Pos
		want int
	}{
		{Pos{"main.dart", 2, 13}, 25}, // sourceString(
		{Pos{"main.dart", 2, 37}, 43}, // source(
		{Pos{"main.dart", 3, 3}, 7},   // sink(
		{Pos{"main.dart", 4, 9}, 0},   // c;
		{Pos{"main.dart", 1, 1}, 0},   // the first line has the import in front
		{Pos{"main.dart", 2, 0}, 0},   // no column
		{Pos{"main.dart", 9, 1}, 0},   // past the file
		{Pos{"other.dart", 2, 13}, 0}, // no such file
	} {
		if got := col(c.p); got != c.want {
			t.Errorf("%v: column %d, want %d", c.p, got, c.want)
		}
	}
}

// TestSameByExpectedColumn: with colOf, two sources on one line are told apart; without a column to go by the line decides, as before.
func TestSameByExpectedColumn(t *testing.T) {
	sink := Pos{"e.dart", 3, 7}
	res := &Result{
		Findings: []Finding{{Source: Pos{"main.dart", 2, 43}, Sink: sink, Kinds: []string{"container_element_imprecision"}, Notes: []string{"container_element_imprecision@main.dart:2:43"}}},
		colOf: func(p Pos) int {
			if p.Col == 13 {
				return 25
			}
			if p.Col == 37 {
				return 43
			}
			return 0
		},
	}
	data := Truth{Fixture: "x", ID: "d", Func: "f", Source: Pos{"main.dart", 2, 13}, Sink: Pos{"e.dart", 3, 3}}
	num := Truth{Fixture: "x", ID: "n", Func: "f", Source: Pos{"main.dart", 2, 37}, Sink: Pos{"e.dart", 3, 3}}
	if res.found(data) {
		t.Error("the finding of the other source on the line is taken for this row")
	}
	if !res.found(num) {
		t.Error("the finding of the source at its column is not found")
	}
	// the sink has column 3 in the truth, and colOf knows no column for it: the line decides
	if got := res.foundNotes(num); len(got) != 1 || got[0] != "container_element_imprecision@main.dart:2:43" {
		t.Errorf("notes: %v", got)
	}
	// Classify: the control that is not found is control_ok, and the one that is is an uncertain false positive that says where the values were mixed
	num.Flow = false
	row := ClassifyAll("dart", []Truth{num}, res)[0]
	if row.Class != UncertainFalsePositive || strings.Join(row.Mixed, ",") != "container_element_imprecision@main.dart:2:43" {
		t.Errorf("class %v mixed %v", row.Class, row.Mixed)
	}
	data.Flow = false
	if row := ClassifyAll("dart", []Truth{data}, res)[0]; row.Class != ControlOK || len(row.Mixed) != 0 {
		t.Errorf("class %v mixed %v", row.Class, row.Mixed)
	}
}

// TestProgTSVAxisColumns: axis, also_axes, mixed_at, caveat_places and dispatch_candidates are the last columns, so that the readers of the columns before them do not move.
func TestProgTSVAxisColumns(t *testing.T) {
	r := ProgRow{Row: Row{Lang: "dart", Truth: Truth{ID: "a--b--c", Func: "f", Type: "string", Axis: "field", AlsoAxes: []string{"lookup", "ctx"}, Source: Pos{"m.dart", 1, 2}, Sink: Pos{"e.dart", 3, 4}}, Class: UncertainFalsePositive, Mixed: []string{"k@m.dart:1:2"}, Places: []string{"dynamic_dispatch@f@m.dart:1:2"}, Dispatch: []string{"f@m.dart:1:2=a|b"}}, Name: "p"}
	var b bytes.Buffer
	if err := WriteProgTSV(&b, []progResult{{Lang: "dart", Rows: []ProgRow{r}}}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
	head, row := strings.Split(lines[0], "\t"), strings.Split(lines[1], "\t")
	if len(head) != len(row) {
		t.Fatalf("%d columns in the header, %d in the row", len(head), len(row))
	}
	n := len(head) - 2 // data_dependent and flat_causes are the last columns
	if strings.Join(head[n-6:n], ",") != "type,axis,also_axes,mixed_at,caveat_places,dispatch_candidates" || strings.Join(row[n-5:n], "|") != "field|lookup,ctx|k@m.dart:1:2|dynamic_dispatch@f@m.dart:1:2|f@m.dart:1:2=a|b" {
		t.Errorf("header %v row %v", head, row)
	}
}

func TestParseTruthAxis(t *testing.T) {
	got, err := ParseTruth(strings.NewReader(`{"axis":"field","also_axes":["lookup"],"fixture":"p","flow":false,"func":"f","id":"i","source":"a.dart:2:3","sink":"b.dart:4:5","type":"string"}` + "\n"))
	if err != nil || got[0].Axis != "field" || len(got[0].AlsoAxes) != 1 || got[0].AlsoAxes[0] != "lookup" {
		t.Errorf("%v %v", got, err)
	}
}
