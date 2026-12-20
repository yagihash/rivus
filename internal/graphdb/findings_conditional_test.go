package graphdb

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// The tracing of a value comes back as it went in: a chain that is empty stays nil (the report says null), one that has links keeps them,
// and the candidates that are not there stay absent.
func TestConditionalProvenanceKeepsNilAndEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.db")
	pos := ir.Position{File: "a.go", Line: 3, Column: 2, Offset: 20}
	src := &sites.Site{ID: "s1", Role: "source", Kind: "call_result", Symbol: "x.Src", Position: pos, Snippet: "x.Src()"}
	snk := &sites.Site{ID: "s2", Role: "sink", Kind: "call", Symbol: "x.Sink", Position: ir.Position{File: "a.go", Line: 9, Column: 2, Offset: 90}, Snippet: "x.Sink(v)"}
	if _, err := Write(path, &Input{Graph: &sg.Program{}, Sites: []*sites.Site{src, snk}}); err != nil {
		t.Fatal(err)
	}
	f := &taint.Finding{ID: "f1:x", Fingerprint: map[string]string{}, Source: taint.SiteRef{ID: "s1"}, Sink: taint.SiteRef{ID: "s2"}, Labels: []string{"l"},
		Confidence: taint.ConfidenceClear,
		ConditionalNodes: []taint.ConditionalNode{{Function: "f", Kind: taint.CondFlow, Outcomes: map[string]string{"c == true": "x"},
			Provenance: &taint.Provenance{Argument: "a", Resolved: []taint.ResolvedValue{}, Unresolved: []taint.UnresolvedValue{
				{TerminalKind: "limit", AttributableTo: taint.AttributableRivus, Position: pos},
				{TerminalKind: "param", AttributableTo: taint.AttributableTarget, Chain: []string{"p", "q"}, Candidates: []string{"c"}, Position: pos},
			}}}}}
	if err := WriteFindings(path, &Findings{Findings: []*taint.Finding{f}, Run: Run{IncompleteReasons: []string{}}}); err != nil {
		t.Fatal(err)
	}
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	got, err := d.ReadFindings()
	if err != nil {
		t.Fatal(err)
	}
	un := got.Findings[0].ConditionalNodes[0].Provenance.Unresolved
	b, _ := json.Marshal(un)
	var rows []map[string]any
	if err := json.Unmarshal(b, &rows); err != nil {
		t.Fatal(err)
	}
	if v, ok := rows[0]["chain"]; !ok || v != nil {
		t.Errorf("an empty chain should be null, got %v", rows[0]["chain"])
	}
	if _, ok := rows[0]["candidates"]; ok {
		t.Error("no candidates should be absent")
	}
	if c, _ := rows[1]["chain"].([]any); len(c) != 2 || len(rows[1]["candidates"].([]any)) != 1 {
		t.Errorf("the lists of the second place: %v", rows[1])
	}
}
