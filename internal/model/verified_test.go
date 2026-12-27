package model

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// A record is not a declaration, and it changes no row; Merge lists the records by package, with the file they are from.
func TestVerifiedVersionsAreMerged(t *testing.T) {
	rec := func(pkg, versions, with string) VerifiedVersion {
		return VerifiedVersion{Package: pkg, Versions: versions, CheckedWith: with, Checked: "2026-11-01"}
	}
	rs := built(t, "t.yaml", RuleSet{Name: "t@1", VerifiedVersions: []VerifiedVersion{
		rec("shelf_router", ">=1.1.0 <2.0.0", "1.1.5"),
		rec("github.com/x/y/v2", "v2.1.0", "v2.1.0"),
		rec("serde", "^1.0.100", ""),
		rec("http", "~1.2", "1.2.9"),
		rec("a", "^0.2.3", "0.2.9"),
	}})
	if r := Merge(rs); len(r.Verified) != 5 || r.Verified[0].Package != "a" || r.Verified[0].Source != "t.yaml" || r.HasDeclared() {
		t.Fatalf("%+v", r.Verified)
	}
}

// A package at several versions is one entry when any of them is outside the ranges: Used is the first one outside, AllUsed lists
// them; a package at one version has no all_used (the JSON of Go is what it was).
func TestUnverifiedVersionsOfSeveral(t *testing.T) {
	rs := built(t, "t.yaml", RuleSet{Name: "t@1", VerifiedVersions: []VerifiedVersion{{Package: "ab", Versions: ">=1.0.0 <2.0.0", Checked: "2026-11-23"}}})
	r := Merge(rs)
	got := r.UnverifiedVersionsOf(map[string][]string{"ab": {"1.2.0", "0.9.0", "0.8.0"}}, "dart", "lock", SamePackage)
	want := []UnverifiedVersion{{Package: "ab", Used: "0.9.0", AllUsed: []string{"1.2.0", "0.9.0", "0.8.0"}, Verified: []string{">=1.0.0 <2.0.0"}, Source: "lock"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("several: %v, want %v", got, want)
	}
	if got := r.UnverifiedVersionsOf(map[string][]string{"ab": {"1.2.0", "1.9.9"}}, "dart", "lock", SamePackage); len(got) != 0 {
		t.Errorf("all in the range: %v", got)
	}
	if got := r.UnverifiedVersionsOf(map[string][]string{"a_b": {"3.0.0"}}, "dart", "lock", SamePackage); len(got) != 0 {
		t.Errorf("names are as written: %v", got)
	}
	b, _ := json.Marshal(r.UnverifiedVersions(map[string]string{"ab": "3.0.0"}, "go.mod"))
	if strings.Contains(string(b), "all_used") {
		t.Errorf("one version has no all_used: %s", b)
	}
}

// Rust writes - and _ in a crate name as the same: the record and the lock file may spell it either way.
func TestSameCrate(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"actix-web", "actix-web", true}, {"google-cloud-storage", "google_cloud_storage", true}, {"a_b", "a-b", true}, {"ab", "a-b", false}} {
		if got := SameCrate(c.a, c.b); got != c.want {
			t.Errorf("SameCrate(%q, %q) = %v", c.a, c.b, got)
		}
	}
}
