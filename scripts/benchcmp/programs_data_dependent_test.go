package main

import (
	"bytes"
	"strings"
	"testing"
)

// A control marked data_dependent by the ground truth is counted apart (control_data_dependent), whatever class rivus gave it, and wins over control_shared;
// the classes that the ratchet judges do not count it.
func TestDataDependentControlCountedApart(t *testing.T) {
	tags, err := readProgTags([]byte(`{"prog":"go-prog-p","source_id":"a","sink_id":"b","data_dependent":true}` + "\n" + `{"prog":"go-prog-p","source_id":"a","sink_id":"c"}` + "\n"))
	if err != nil || !tags[0].DataDependent || tags[1].DataDependent {
		t.Fatalf("tags %+v %v", tags, err)
	}
	mk := func(id string, c Class, dd, shared bool) ProgRow {
		return ProgRow{Row: Row{Lang: "go", Truth: Truth{ID: id, Source: Pos{"a.go", 1, 1}, Sink: Pos{"a.go", len(id), 1}}, Class: c}, Name: "p", Reason: "dead-branch", DataDependent: dd, Shared: shared}
	}
	rows := []ProgRow{
		mk("s--a--b", FalsePositive, true, false),
		mk("s--a--bb", ControlOK, true, true),
		mk("s--a--bbb", FalsePositive, false, false),
	}
	c := countPrograms([]progResult{{Lang: "go", Rows: rows}}, false).Flow["go"].Total
	if c.Classes[classControlDataDependent] != 2 || c.Classes["false_positive"] != 1 || c.Classes["control_ok"] != 0 || c.Classes[classControlShared] != 0 {
		t.Fatalf("classes %+v", c.Classes)
	}
	if c.Reasons["dead-branch"][classControlDataDependent] != 2 {
		t.Fatalf("reasons %+v", c.Reasons)
	}
	if b := flowBaseline(c); b.FalsePositive != 1 || b.ControlOK != 0 {
		t.Fatalf("baseline %+v", b)
	}
	var w bytes.Buffer
	if err := WriteProgTSV(&w, []progResult{{Lang: "go", Rows: rows}}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(w.String()), "\n")
	if !strings.HasSuffix(lines[0], "\tdispatch_candidates\tdata_dependent\tflat_causes") || !strings.HasSuffix(lines[1], "\ttrue\t") || !strings.HasSuffix(lines[3], "\tfalse") {
		t.Fatalf("tsv:\n%s", w.String())
	}
}
