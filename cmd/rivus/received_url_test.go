package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A received *net/http.Request handed on as it is gives a sink of its URL.Host no finding but one note at the call
// (testdata/go-received-url): the case of a function is its name up to "_" or "$", and one that ends in Q has a finding.
// With the user's row of the type, which says no empty_when_received, the cases that hand the request on as it is have
// findings and no note.
func TestReceivedURLHost(t *testing.T) {
	t.Parallel()
	dir := "../../testdata/go-received-url"
	src, err := os.ReadFile(filepath.Join(dir, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	caseOf := func(fn string) string {
		name := fn[strings.LastIndex(fn, ".")+1:]
		if i := strings.IndexAny(name, "_$"); i >= 0 {
			name = name[:i]
		}
		return name
	}
	// found is the cases with a finding, and the cases of the notes (one entry for each note)
	found := func(extra ...string) (cases, noted []string) {
		args := []string{"analyze", "-no-project-rules", "-rules", "lab.yaml", "-rules", "lab.rules.yaml", "-workers", "2"}
		var res struct {
			Findings []struct {
				Sink struct{ Func string }
			}
			Uncertainties []struct{ Kind, Func string }
			Summary       struct {
				Program struct {
					ByKind map[string]int `json:"by_kind"`
				}
			}
		}
		if err := json.Unmarshal(runIn(t, binary, dir, nil, append(append(args, extra...), "./...")...), &res); err != nil {
			t.Fatal(err)
		}
		for _, f := range res.Findings {
			cases = append(cases, caseOf(f.Sink.Func))
		}
		for _, u := range res.Uncertainties {
			if u.Kind == "received_value_sent" {
				noted = append(noted, caseOf(u.Func))
			}
		}
		if got := res.Summary.Program.ByKind["received_value_sent"]; got != len(noted) {
			t.Errorf("summary counts %d notes, the list has %d", got, len(noted))
		}
		slices.Sort(cases)
		slices.Sort(noted)
		return slices.Compact(cases), noted
	}
	var want []string
	for _, m := range regexp.MustCompile(`(?m)^func ([A-Za-z]+Q)[_(]`).FindAllStringSubmatch(string(src), -1) {
		want = append(want, m[1])
	}
	slices.Sort(want)
	want = slices.Compact(want)
	asIs := []string{"RoundTrip", "authed", "captured", "clone", "cloner", "copied", "deeper", "header", "helper", "path", "relay", "same", "stored", "transport", "tripper", "valued", "withContext"}
	got, noted := found()
	if !slices.Equal(got, want) {
		t.Errorf("cases with a finding: %v, want %v", got, want)
	}
	// one note for each call that is given a received request, however many callers reach it (helper); where something
	// was written into the request, the note stands beside the finding
	written := []string{"callerWritesQ", "clonedQ", "errorTextQ", "helperWritesQ", "parsedQ", "sscanSendQ", "pointerQ", "rewriteQ", "urlFieldQ", "wholeURLQ", "clonedWriteQ", "contextWriteQ", "otherValueQ"}
	if notes := slices.Sorted(slices.Values(append(slices.Clone(asIs), written...))); !slices.Equal(noted, notes) {
		t.Errorf("notes: %v, want one for each of %v", noted, notes)
	}
	all := slices.Sorted(slices.Values(append(slices.Clone(asIs), want...)))
	if got, noted := found("-rules", "nokey.yaml"); !slices.Equal(got, all) || len(noted) != 0 {
		t.Errorf("without empty_when_received: %v with notes %v, want %v and none", got, noted, all)
	}
}

// A model that moves a field of a whole received value cannot tell that the value is in the field: the finding says so.
func TestReceivedValueMovedByField(t *testing.T) {
	t.Parallel()
	var res struct {
		Findings []struct {
			Sink          struct{ Func string }
			Uncertainties []struct{ Kind string }
		}
	}
	out := runIn(t, binary, "../../testdata/go-received-url", nil, "analyze", "-no-project-rules", "-rules", "lab.yaml", "-workers", "2", "./...")
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range res.Findings {
		if !strings.HasSuffix(f.Sink.Func, ".errorTextQ") {
			continue
		}
		n++
		if !slices.ContainsFunc(f.Uncertainties, func(u struct{ Kind string }) bool { return u.Kind == "field_imprecision" }) {
			t.Errorf("no field_imprecision on the finding: %v", f.Uncertainties)
		}
	}
	if n == 0 {
		t.Fatal("no finding in errorTextQ")
	}
}

// A field that the type does not declare would do nothing without a word: it is refused, with the line that says it.
func TestReceivedURLHostUnknownField(t *testing.T) {
	t.Parallel()
	out := runFail(t, "../../testdata/go-received-url", 1, "analyze", "-no-project-rules", "-rules", "badfield.yaml", "./...")
	if want := `badfield.yaml:7: E-value: empty_when_received "URL.Hots": net/url.URL declares no field Hots`; !strings.Contains(out, want) {
		t.Errorf("got %s, want %s", out, want)
	}
}
