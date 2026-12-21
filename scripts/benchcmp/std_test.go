package main

import (
	"bytes"
	"strings"
	"testing"
)

func stdRow(kind, carry, id string, flow bool, c Class) StdRow {
	return StdRow{Row: Row{Lang: "go", Truth: Truth{ID: id, Flow: flow, Fixture: kind}, Class: c}, Kind: kind, Carry: carry}
}

func TestCountStdAndRatchet(t *testing.T) {
	rows := []StdRow{
		stdRow("strings", "whole", "a", true, Match),
		stdRow("strings", "whole", "b", true, SilentMiss),
		stdRow("strings", "derived", "c", true, UncertainMiss),
		stdRow("strings", "none", "d", false, FalsePositive),
		stdRow("errors", "none", "e", false, ControlOK),
	}
	j := countStd([]stdResult{{Lang: "go", Rows: rows}, {Lang: "dart", NoTruth: true}})
	lc := j.Flow["go"]
	if c := lc.Kinds["strings"].Carries["whole"]; c.Rows != 2 || c.Classes["match"] != 1 || c.Classes["silent_miss"] != 1 {
		t.Fatalf("whole %+v", c)
	}
	if lc.Total.Total.Rows != 5 || lc.Total.Carries["none"].Rows != 2 || len(j.NoTruth) != 1 {
		t.Fatalf("total %+v", lc.Total)
	}
	var js, w1, w2 bytes.Buffer
	if err := WriteStdJSON(&js, j); err != nil {
		t.Fatal(err)
	}
	now, err := ReadStdCounts(&js)
	if err != nil {
		t.Fatal(err)
	}
	base := now.File
	if bad := CheckStdRatchet(base, now, []string{"go", "dart"}); len(bad) != 0 {
		t.Fatalf("same counts: %v", bad)
	}
	worse := StdRatchetFile{"go": {"strings": {"whole": {SilentMiss: 0, Match: 1}}}}
	worseNow := stdMeasured{File: StdRatchetFile{"go": {"strings": {"whole": {SilentMiss: 1, Match: 1}}}}}
	if bad := CheckStdRatchet(worse, worseNow, []string{"go"}); len(bad) == 0 || !strings.Contains(strings.Join(bad, "\n"), "go/strings whole: silent_miss 0 -> 1 (worse)") {
		t.Fatalf("worse: %v", bad)
	}
	if bad := CheckStdRatchet(worseNow.File, worse2(), []string{"go"}); len(bad) == 0 {
		t.Fatal("better count passed")
	}
	for _, w := range []*bytes.Buffer{&w1, &w2} {
		if err := WriteStdTSV(w, []stdResult{{Lang: "go", Rows: rows}}); err != nil {
			t.Fatal(err)
		}
	}
	if w1.String() != w2.String() || strings.Count(w1.String(), "\n") != 6 {
		t.Fatalf("tsv:\n%s", w1.String())
	}
}

func worse2() stdMeasured {
	return stdMeasured{File: StdRatchetFile{"go": {"strings": {"whole": {SilentMiss: 0, Match: 1}}}}}
}

func TestReadStdTagsNeedsKind(t *testing.T) {
	if _, err := readStdTags([]byte(`{"id":"x"}` + "\n")); err == nil {
		t.Fatal("a row without std_kind was read")
	}
}

func TestReadStdTagsValueDependentNeedsCarryNone(t *testing.T) {
	row := func(carry string) []byte {
		return []byte(`{"std_kind":"strings","carry":"` + carry + `","std_func":"f","value_dependent":true}` + "\n")
	}
	if _, err := readStdTags(row("whole")); err == nil {
		t.Fatal("value_dependent on a row with carry whole was read")
	}
	if _, err := readStdTags(row("none")); err != nil {
		t.Fatalf("value_dependent on a row with carry none: %v", err)
	}
}

// The comma and the space of the lists in the TSV and in the summary are the ones of strings.Join: a row's kinds are
// joined with "," and the flags and the languages without truth with " ".
func TestStdOutputJoins(t *testing.T) {
	row := stdRow("strings", "whole", "a", true, Match)
	row.Kinds = []string{"x", "y"}
	var tsv bytes.Buffer
	if err := WriteStdTSV(&tsv, []stdResult{{Lang: "go", Rows: []StdRow{row}}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tsv.String(), "\tx,y\t") {
		t.Errorf("kinds are not joined with a comma: %q", tsv.String())
	}
	var md bytes.Buffer
	j := stdJSON{RivusFlags: []string{"-a", "-b"}, NoTruth: []string{"dart", "rust"}, Flow: map[string]*stdLangCounts{}}
	if err := WriteStdSummary(&md, j); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"`rivus analyze -a -b`", "- no truth: dart rust\n"} {
		if !strings.Contains(md.String(), want) {
			t.Errorf("summary lacks %q: %q", want, md.String())
		}
	}
}

// A row marked value_dependent is counted in an entry of its own, so that it is told from a none that is none for every value; the ratchet then
// guards the two apart, and a kind that the baseline does not know fails (it is not dropped).
func TestStdValueDependentCountedApart(t *testing.T) {
	marked := stdRow("strings", "none", "m", false, FalsePositive)
	marked.ValueDependent = true
	rows := []StdRow{stdRow("strings", "none", "d", false, FalsePositive), marked, stdRow("collections", "whole", "w", true, Match)}
	j := countStd([]stdResult{{Lang: "go", Rows: rows}})
	k := j.Flow["go"].Kinds["strings"]
	if k.Carries["none"].Rows != 1 || k.Carries[stdCarryValueDependent].Rows != 1 || k.Total.Rows != 2 {
		t.Fatalf("carries %+v", k.Carries)
	}
	var js bytes.Buffer
	if err := WriteStdJSON(&js, j); err != nil {
		t.Fatal(err)
	}
	now, err := ReadStdCounts(&js)
	if err != nil {
		t.Fatal(err)
	}
	old := StdRatchetFile{"go": {"strings": {"none": {FalsePositive: 1}, stdCarryValueDependent: {FalsePositive: 1}}}}
	bad := CheckStdRatchet(old, now, []string{"go"})
	if len(bad) == 0 || !strings.Contains(strings.Join(bad, "\n"), "go/collections whole: measured, but it is not in the baseline") {
		t.Fatalf("a new kind passed silently: %v", bad)
	}
	if bad := CheckStdRatchet(now.File, now, []string{"go"}); len(bad) != 0 {
		t.Fatalf("same counts: %v", bad)
	}
}

func TestStdXssCountsAndRatchetKeys(t *testing.T) {
	r1 := stdRow("encoding", "whole", "a", true, Match)
	r1.Xss = &StdXss{Neutralised: true, Class: FalsePositive}
	r2 := stdRow("encoding", "whole", "b", true, Match)
	r2.Xss = &StdXss{Class: SilentMiss}
	r3 := stdRow("encoding", "whole", "c", true, Match)
	j := countStd([]stdResult{{Lang: "go", Rows: []StdRow{r1, r2, r3}}})
	x := j.Flow["go"].Xss["encoding"]
	if x == nil || x.Total.Rows != 2 || x.Carries[xssCarryNeutralised].Classes["false_positive"] != 1 || x.Carries[xssCarryNotNeutralised].Classes["silent_miss"] != 1 {
		t.Fatalf("xss counts %+v", x)
	}
	if j.Flow["go"].Total.Total.Rows != 3 {
		t.Fatalf("the xss rows must not change the total: %+v", j.Flow["go"].Total.Total)
	}
	var b bytes.Buffer
	if err := WriteStdJSON(&b, j); err != nil {
		t.Fatal(err)
	}
	now, err := ReadStdCounts(&b)
	if err != nil {
		t.Fatal(err)
	}
	if got := now.File["go"]["xss-encoding"][xssCarryNeutralised].FalsePositive; got != 1 {
		t.Fatalf("baseline key: %+v", now.File["go"])
	}
}
