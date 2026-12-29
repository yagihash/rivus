package main

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The bundled rules report a request whose URL.Host was written where it is sent: at Client.Do and RoundTrip, and when
// a Director or Rewrite returns (testdata/go-sent-url). The case of a finding is the declaration that its sink is in,
// up to "_"; one that ends in Q has one ssrf finding, one that ends in X one xss finding, one that ends in
// C an xss and a command_injection finding, and no other has one. The
// ordinary code of a relay around the call (copied headers, a written error) adds no ssrf finding.
func TestSentRequestURL(t *testing.T) {
	t.Parallel()
	dir := "../../testdata/go-sent-url"
	src, err := os.ReadFile(dir + "/main.go")
	if err != nil {
		t.Fatal(err)
	}
	// a method is of the case of its receiver's type
	decl := regexp.MustCompile(`^(?:func \(\w+ \*?|func |var )(\w+)`)
	var caseAt []string
	var want []string
	name := ""
	for _, line := range strings.Split(string(src), "\n") {
		if m := decl.FindStringSubmatch(line); m != nil {
			name, _, _ = strings.Cut(m[1], "_")
			for _, c := range sentCategories(name) {
				want = append(want, name+" "+c)
			}
		}
		caseAt = append(caseAt, name)
	}
	slices.Sort(want)
	want = slices.Compact(want)
	if len(want) < 14 {
		t.Fatalf("read %d cases with a finding", len(want))
	}
	var res struct {
		Findings []struct {
			Category string
			Sink     struct{ Position struct{ Line int } }
		}
	}
	out := runIn(t, binary, dir, nil, "analyze", "-no-project-rules", "-workers", "2", "./...")
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range res.Findings {
		got = append(got, caseAt[f.Sink.Position.Line-1]+" "+f.Category)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("cases with a finding (one entry for each finding): %v, want %v", got, want)
	}
}

// sentCategories are the findings that the name of a case of TestSentRequestURL says it has.
func sentCategories(name string) []string {
	switch {
	case strings.HasSuffix(name, "Q"):
		return []string{"ssrf"}
	case strings.HasSuffix(name, "X"):
		return []string{"xss"}
	case strings.HasSuffix(name, "C"):
		return []string{"command_injection", "xss"}
	}
	return nil
}
