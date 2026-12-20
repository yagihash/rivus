package graphdb

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

func robustFile(t *testing.T, fs ...*taint.Finding) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "g.db")
	pos := ir.Position{File: "a.go", Line: 3, Column: 2, Offset: 20}
	src := &sites.Site{ID: "s1", Role: "source", Kind: "call_result", Symbol: "x.Src", Position: pos, Snippet: "x.Src()"}
	snk := &sites.Site{ID: "s2", Role: "sink", Kind: "call", Symbol: "x.Sink", Position: ir.Position{File: "a.go", Line: 9, Column: 2, Offset: 90}, Snippet: "x.Sink(v)"}
	if _, err := Write(path, &Input{Graph: &sg.Program{}, Sites: []*sites.Site{src, snk}, Meta: Meta{Flags: map[string]string{"lang": "go"}}}); err != nil {
		t.Fatal(err)
	}
	if len(fs) > 0 {
		if err := WriteFindings(path, &Findings{Findings: fs, Run: Run{IncompleteReasons: []string{}}, Flags: map[string]string{"categories": "sql"}}); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func plainFinding(id string) *taint.Finding {
	return &taint.Finding{ID: id, Fingerprint: map[string]string{}, Source: taint.SiteRef{ID: "s1"}, Sink: taint.SiteRef{ID: "s2"}, Labels: []string{"l"},
		Confidence: taint.ConfidenceClear}
}

func rawExec(t *testing.T, path string, stmts ...string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}

// A write of the findings that fails halfway leaves the file as it was.
func TestWriteFindingsFailureKeepsOldRows(t *testing.T) {
	path := robustFile(t, plainFinding("f1"))
	// the same id twice breaks the primary key after the first row went in
	err := WriteFindings(path, &Findings{Findings: []*taint.Finding{plainFinding("g1"), plainFinding("g1")}, Run: Run{IncompleteReasons: []string{}}})
	if err == nil {
		t.Fatal("want an error")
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
	if len(got.Findings) != 1 || got.Findings[0].ID != "f1" {
		t.Errorf("the old findings are not what they were: %+v", got.Findings)
	}
	if ents, _ := filepath.Glob(path + "*"); len(ents) != 1 {
		t.Errorf("files left beside the graph: %v", ents)
	}
}

func TestReadFindingsEmptyIsList(t *testing.T) {
	path := robustFile(t)
	if err := WriteFindings(path, &Findings{Run: Run{}}); err != nil {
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
	b, _ := json.Marshal(got.Findings)
	if string(b) != "[]" {
		t.Errorf("findings = %s, want []", b)
	}
}

func TestFindingsFlagsKeptInMeta(t *testing.T) {
	path := robustFile(t, plainFinding("f1"))
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	info, err := d.Info()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"lang": "go", "categories": "sql"}
	if !reflect.DeepEqual(info.Flags, want) {
		t.Errorf("flags = %v, want %v", info.Flags, want)
	}
}

// The notes and the fields that no fixture reaches come back as they went in.
func TestFindingsNotesRoundTrip(t *testing.T) {
	pos := ir.Position{File: "a.go", Line: 3, Column: 2, Offset: 20}
	f := plainFinding("f1")
	f.ReferenceNotes = []*taint.Uncertainty{{Kind: "k", AttributableTo: taint.AttributableTarget, Position: pos, NarrowedFrom: 5, Basis: "why"}}
	f.Uncertainties = []*taint.Uncertainty{{Kind: "scc", AttributableTo: taint.AttributableRivus, Position: pos, Basis: "b",
		CoarsenedSCC: &taint.CoarsenedSCC{ID: "c1", Packages: []string{"p", "q"}, PackagesCount: 2, Functions: taint.CoarsenedFunctions{Group: 3, Dependencies: 4}}}}
	path := robustFile(t, f)
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	got, err := d.ReadFindings()
	if err != nil {
		t.Fatal(err)
	}
	g := got.Findings[0]
	if len(g.ReferenceNotes) != 1 || g.ReferenceNotes[0].NarrowedFrom != 5 || g.ReferenceNotes[0].Basis != "why" {
		t.Errorf("reference notes = %+v", g.ReferenceNotes)
	}
	if len(g.Uncertainties) != 1 || !reflect.DeepEqual(g.Uncertainties[0].CoarsenedSCC, f.Uncertainties[0].CoarsenedSCC) || g.Uncertainties[0].Basis != "b" {
		t.Errorf("uncertainties = %+v", g.Uncertainties)
	}
}

// A file whose rows disagree is an error, not a panic (the file of -db is given from outside).
func TestReadBrokenRowsIsError(t *testing.T) {
	cases := map[string][]string{
		"fingerprint of no site":        {`INSERT INTO site_fingerprints(site_id,name,hash) VALUES('nope','n','h')`},
		"other source of no finding":    {`INSERT INTO finding_other_sources(finding_id,seq,site_id,path_steps,uncertainties,dispatch_widened,dispatch_candidates,reachability) VALUES('nope',0,'s1',0,0,0,0,'')`},
		"var of no other source":        {`INSERT INTO finding_other_source_vars(finding_id,seq,n,name) VALUES('f1',5,0,'v')`},
		"conditional outcome of no row": {`INSERT INTO finding_conditional_outcomes(finding_id,seq,key,value) VALUES('f1',7,'k','v')`},
		"list of no finding":            {`INSERT INTO finding_lists(finding_id,list,seq,value) VALUES('nope','labels',0,'v')`},
	}
	for name, stmts := range cases {
		t.Run(name, func(t *testing.T) {
			path := robustFile(t, plainFinding("f1"))
			rawExec(t, path, `PRAGMA foreign_keys = OFF`)
			rawExec(t, path, stmts...)
			d, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			if _, err := d.SiteRefs(); name == "fingerprint of no site" && err == nil {
				t.Error("SiteRefs: want an error")
			}
			if _, err := d.ReadFindings(); err == nil {
				t.Error("ReadFindings: want an error")
			}
		})
	}
}

// A temporary file whose pid is alive is still removed when it is old (the pid may be another process by now).
func TestRemoveStaleTempsOld(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.db")
	old := path + ".tmp-1"
	fresh := path + ".tmp-" + itoa(os.Getppid())
	for _, f := range []string{old, fresh} {
		if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	removeStaleTemps(path)
	if _, err := os.Stat(old); err == nil {
		t.Error("the old temporary file was kept")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("the new temporary file of a live process was removed: %v", err)
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }
