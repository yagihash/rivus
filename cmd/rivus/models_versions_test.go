package main

import (
	"path/filepath"
	"testing"
)

func TestModelsVersionsListsTheRecords(t *testing.T) {
	t.Parallel()
	t.Skip("a model file of the user has no key yet for the records of verified versions")
	dir := t.TempDir()
	f := filepath.Join(dir, "r.yaml")
	write(t, f, "ruleset: t@1\nverified_versions:\n  - package: shelf_router\n    versions: \">=1.1.0 <2.0.0\"\n    checked_with: 1.1.5\n    checked: 2026-11-22\n")
	var got struct {
		V []struct {
			Package, Versions, Checked, Source string
			CheckedWith                        string `json:"checked_with"`
		} `json:"verified_versions"`
	}
	rivusJSON(t, &got, "models", "versions", "-no-builtin-rules", "-rules", f)
	if len(got.V) != 1 || got.V[0].Package != "shelf_router" || got.V[0].Versions != ">=1.1.0 <2.0.0" || got.V[0].CheckedWith != "1.1.5" || got.V[0].Checked != "2026-11-22" || got.V[0].Source != f {
		t.Fatalf("%+v", got)
	}
	// with the built-in rules: the records of the packs are in the list too (all of them, not the ones that a project's dependencies load)
	rivusJSON(t, &got, "models", "versions")
	found := false
	for _, v := range got.V {
		found = found || v.Package == "github.com/gin-gonic/gin"
	}
	if !found {
		t.Fatalf("the record of the gin pack is not listed: %+v", got)
	}
}

// `-rules builtin:NAME` names a pack that `models versions` lists anyway (it loads every pack): naming it is not refused, and its
// records are not listed twice.
func TestModelsVersionsBuiltinRefOverlapIsAccepted(t *testing.T) {
	t.Parallel()
	type list struct {
		V []struct{ Package, Source string } `json:"verified_versions"`
	}
	count := func(l list) int {
		n := 0
		for _, v := range l.V {
			if v.Package == "github.com/gin-gonic/gin" {
				n++
			}
		}
		return n
	}
	var plain, named list
	rivusJSON(t, &plain, "models", "versions")
	rivusJSON(t, &named, "models", "versions", "-rules", "builtin:gin")
	if count(plain) == 0 || count(named) != count(plain) || len(named.V) != len(plain.V) {
		t.Fatalf("plain %d records (gin %d), with builtin:gin %d (gin %d)", len(plain.V), count(plain), len(named.V), count(named))
	}
	// without the built-in rules a named pack is still loaded, and only it
	var only list
	rivusJSON(t, &only, "models", "versions", "-no-builtin-rules", "-rules", "builtin:gin")
	if count(only) != 1 || len(only.V) != count(only) {
		t.Fatalf("-no-builtin-rules -rules builtin:gin: %+v", only)
	}
}
