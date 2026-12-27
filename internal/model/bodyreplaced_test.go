package model

import "testing"

func TestReplacedBodyNamesThePackageAndNoOtherUnlessSaid(t *testing.T) {
	a := built(t, "a.yaml", RuleSet{Name: "a@1", BodyReplaced: []BodyReplaced{
		{Package: "example.com/m/a", Reason: "r"}, {Package: "example.com/m/t/...", Reason: "r"},
		{Package: "package:googleapis", Reason: "r"}, {Package: "serde", Reason: "r"},
	}})
	r := Merge(a)
	for unit, want := range map[string]bool{
		"example.com/m/a":         true,
		"example.com/m/a/b":       false, // the package named, and no other
		"example.com/m/ab":        false,
		"example.com/m/t":         true, // /...: the package and what is under it
		"example.com/m/t/x/y":     true,
		"example.com/m/tx":        false,
		"package:googleapis":      true,
		"package:googleapis_auth": false,
		"serde":                   true,
		"serde_json":              false,
		"file:":                   false,
		"":                        false,
	} {
		if got := r.ReplacedBody(unit); got != want {
			t.Errorf("ReplacedBody(%q) = %v, want %v", unit, got, want)
		}
	}
	if (*Rules)(nil).ReplacedBody("x") || Merge().ReplacedBody("x") {
		t.Error("no declaration declares nothing")
	}
	if got := r.WithDeclarations(nil, nil); got.ReplacedBody("serde") || !r.ReplacedBody("serde") {
		t.Error("WithDeclarations(nil, nil) leaves the declarations out, and does not change the rules it was made from")
	}
	// sorted: the order of the files, and of the entries, does not matter
	b := built(t, "b.yaml", RuleSet{Name: "b@1", BodyReplaced: []BodyReplaced{{Package: "example.com/m/a", Reason: "r2"}}})
	d1, d2 := Merge(a, b).Declared, Merge(b, a).Declared
	if len(d1) != 5 || len(d2) != 5 {
		t.Fatalf("declarations: %d, %d", len(d1), len(d2))
	}
	for i := range d1 {
		if d1[i] != d2[i] {
			t.Errorf("declaration %d differs with the order of the sets: %+v, %+v", i, d1[i], d2[i])
		}
	}
}

// A Rust crate is named with `-` (Cargo.lock, the package of a model) or `_` (rustc, the units of the IR): a declaration
// in either spelling hits the crate, and Go and Dart names are not changed by it.
func TestReplacedBodyOfARustCrateIsFoundWithEitherSpelling(t *testing.T) {
	a := built(t, "a.yaml", RuleSet{Name: "a@1", BodyReplaced: []BodyReplaced{
		{Package: "actix-web", Reason: "r"}, {Package: "tokio_util", Reason: "r"}, {Package: "example.com/a-b", Reason: "r"},
	}})
	r := Merge(a)
	for unit, want := range map[string]bool{
		"actix_web":         true,
		"actix-web":         true,
		"actix_web_codegen": false,
		"tokio_util":        true,
		"tokio-util":        true,
		"tokio":             false,
		"example.com/a-b":   true,
		"example.com/a_b":   false, // a Go path is as it is
	} {
		if got := r.ReplacedBody(unit); got != want {
			t.Errorf("ReplacedBody(%q) = %v, want %v", unit, got, want)
		}
	}
	for _, c := range []struct {
		pkg, unit string
		want      bool
	}{
		{"actix-web", "actix_web", true},
		{"actix_web", "actix-web", true},
		{"actix-web", "actix_web_codegen", false},
		{"example.com/a-b", "example.com/a_b", false},
		{"package:a-b", "package:a_b", false},
	} {
		if got := (BodyReplaced{Package: c.pkg}).Covers(c.unit); got != c.want {
			t.Errorf("Covers(%q, %q) = %v, want %v", c.pkg, c.unit, got, c.want)
		}
	}
}
