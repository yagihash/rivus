package main

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The bundled models put the context given to WithContext and Clone in the context of the copy only
// (testdata/go-request-ctx): it chooses no part of where the copy is sent, what was written to the URL stays there,
// and a value put into the context is read from it.
func TestRequestContext(t *testing.T) {
	t.Parallel()
	dir := "../../testdata/go-request-ctx"
	src, err := os.ReadFile(dir + "/main.go")
	if err != nil {
		t.Fatal(err)
	}
	decl := regexp.MustCompile(`^func (\w+)`)
	var caseAt []string
	name := ""
	for _, line := range strings.Split(string(src), "\n") {
		if m := decl.FindStringSubmatch(line); m != nil {
			name = m[1]
		}
		caseAt = append(caseAt, name)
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
	want := []string{
		"cloned command_injection",
		"direct command_injection",
		"fresh command_injection",
		"helper command_injection",
		"hostClone ssrf",
		"hostWithContext ssrf",
		"use command_injection",
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings (one entry for each): %v, want %v", got, want)
	}
}
