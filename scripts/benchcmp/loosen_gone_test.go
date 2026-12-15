package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A program that the ground truth took away is gone from the baseline of the change; only an approved entry with metric "gone" lets it pass,
// and a whole language that is gone is never loosened.
func TestLoosenGoneProgram(t *testing.T) {
	t.Cleanup(resetLoosen)
	t.Setenv("PR_NUMBER", "1415")
	t.Setenv("BASE_SHA", "")
	m := metrics{{name: "match", value: 2, higherIsBetter: true}}
	base := countSet{"go": m, "go/p flow": m, "go/q flow": m}
	pr := countSet{"go": m, "go/q flow": m}
	write := func(s string) string {
		p := filepath.Join(t.TempDir(), "loosen.json")
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	entry := func(lang, program, side string) string {
		return `[{"file":"programs-baseline.json","lang":"` + lang + `","program":"` + program + `","side":"` + side + `","metric":"gone","from":1,"to":0,"pr":` + "1415" + `,"reason":"approved"}]`
	}
	if err := useLoosen(write("[]"), "programs-baseline.json"); err != nil {
		t.Fatal(err)
	}
	if bad := checkCountsAgainstBase(base, pr); len(bad) != 1 || !strings.Contains(bad[0], "go/p flow: it is in the baseline of the base") {
		t.Fatalf("without an entry a gone program must fail: %v", bad)
	} else if !strings.Contains(bad[0], `metric "gone", from 1, to 0`) {
		t.Fatalf("the message must say how to approve it: %v", bad)
	}
	if err := useLoosen(write(entry("go", "p", "flow")), "programs-baseline.json"); err != nil {
		t.Fatal(err)
	}
	if bad := checkCountsAgainstBase(base, pr); len(bad) != 0 {
		t.Fatalf("an approved entry must let it pass: %v", bad)
	}
	if bad := checkCountsAgainstBase(countSet{"go": m, "dart": m}, countSet{"go": m}); len(bad) != 1 || strings.Contains(bad[0], "loosen.json") {
		t.Fatalf("a gone language must fail even with an entry, and must not point to one: %v", bad)
	}
}
