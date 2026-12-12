package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAsyncKeysAndRoot(t *testing.T) {
	if k := (comboResult{Lang: "dart", Dir: dirAsync}).Key(); k != "dart:async" {
		t.Errorf("key: %q", k)
	}
	if baseLang("dart:async") != "dart" || keyDir("dart:async") != "async" {
		t.Error("baseLang or keyDir")
	}
	if got := comboRoot("b", "dart", dirAsync); got != filepath.Join("b", "combos", "dart", "async") {
		t.Errorf("comboRoot = %s", got)
	}
	if d, err := parseComboDirs("async"); err != nil || len(d) != 1 || d[0] != dirAsync {
		t.Errorf("-dir async: %v %v", d, err)
	}
}

// TestSplitPaired: the rows of the two directions of a fixture are analysed in the directory of their own, and a return row is counted under "<ctx>:ret".
func TestSplitPaired(t *testing.T) {
	keep := []Truth{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	tags := []comboTag{{Ctx: "await"}, {Ctx: "then", Dir: "ret"}, {Ctx: "await", Dir: "ret"}}
	calls := []CallTruth{{}, {}}
	ctags := []comboTag{{Ctx: "listen", Dir: "ret"}, {Ctx: "listen"}}
	parts := splitPaired("x", keep, tags, calls, ctags)
	if len(parts) != 2 || parts[0].unit != "x" || parts[1].unit != "x--ret" {
		t.Fatalf("parts: %+v", parts)
	}
	if len(parts[0].keep) != 1 || parts[0].keepTag[0].Ctx != "await" || len(parts[0].calls) != 1 || parts[0].callTag[0].Ctx != "listen" {
		t.Errorf("arg part: %+v", parts[0])
	}
	r := parts[1]
	if len(r.keep) != 2 || r.keepTag[0].Ctx != "then:ret" || r.keepTag[1].Ctx != "await:ret" || r.callTag[0].Ctx != "listen:ret" {
		t.Errorf("ret part: %+v", r)
	}
	if truthFixture("x--ret", dirAsync) != "x" || truthFixture("x", dirAsync) != "x" || truthFixture("x@xwork", dirXmod) != "x" {
		t.Error("truthFixture")
	}
}

// TestComboLangDirPaired: for each paired direction (async, dyn), a checkout without combos/<lang>/<dir> has no ground truth in that direction; a language that has one but cannot be run yet says so.
func TestComboLangDirPaired(t *testing.T) {
	for _, dir := range []string{dirAsync, dirDyn} {
		t.Run(dir, func(t *testing.T) {
			bench := t.TempDir()
			if _, ok, err := comboLangDir(registry["dart"], bench, t.TempDir(), dir); ok || err != nil {
				t.Errorf("no truth: ok %v, err %v", ok, err)
			}
			if _, err := pairedLang(Lang{Name: "swift"}, bench, t.TempDir(), dir); err == nil || !strings.Contains(err.Error(), "does not know how") {
				t.Errorf("swift: %v", err)
			}
		})
	}
}

// The direction dyn (rivus-bench v0.31.0) is read from combos/<lang>/dyn, kept as "<lang>:dyn", and split into the units of its two directions as async is.
func TestDynKeysAndRoot(t *testing.T) {
	if k := (comboResult{Lang: "go", Dir: dirDyn}).Key(); k != "go:dyn" {
		t.Errorf("key: %q", k)
	}
	if got := comboRoot("b", "rust", dirDyn); got != filepath.Join("b", "combos", "rust", "dyn") {
		t.Errorf("comboRoot = %s", got)
	}
	if d, err := parseComboDirs("dyn"); err != nil || len(d) != 1 || d[0] != dirDyn {
		t.Errorf("-dir dyn: %v %v", d, err)
	}
	if truthFixture("x--ret", dirDyn) != "x" {
		t.Error("truthFixture")
	}
	if _, err := pairedLang(Lang{Name: "swift"}, t.TempDir(), t.TempDir(), dirDyn); err == nil || !strings.Contains(err.Error(), "combos/swift/dyn") {
		t.Errorf("swift: %v", err)
	}
}

// The direction nest (rivus-bench v0.33.0 Go, v0.34.0 Dart and Rust) is read from combos/go/nest and kept as "go:nest". Its contexts are "<outer>+<inner>": the "+" is part of the
// name, so a context is never split, and the rows of the return direction are counted under "<outer>+<inner>:ret", a context of their own.
func TestNestKeysAndContexts(t *testing.T) {
	if k := (comboResult{Lang: "go", Dir: dirNest}).Key(); k != "go:nest" {
		t.Errorf("key: %q", k)
	}
	for _, l := range []string{"dart", "rust"} {
		if k := (comboResult{Lang: l, Dir: dirNest}).Key(); k != l+":nest" {
			t.Errorf("key: %q", k)
		}
	}
	if baseLang("go:nest") != "go" || keyDir("go:nest") != "nest" {
		t.Error("baseLang or keyDir")
	}
	if got := comboRoot("b", "go", dirNest); got != filepath.Join("b", "combos", "go", "nest") {
		t.Errorf("comboRoot = %s", got)
	}
	if d, err := parseComboDirs("nest"); err != nil || len(d) != 1 || d[0] != dirNest {
		t.Errorf("-dir nest: %v %v", d, err)
	}
	if truthFixture("x--ret", dirNest) != "x" || truthFixture("x", dirNest) != "x" {
		t.Error("truthFixture")
	}
	if got := pairedCtx("call+generic", dirRet); got != "call+generic:ret" {
		t.Errorf("pairedCtx ret = %q", got)
	}
	if got := pairedCtx("closure+closure", dirArg); got != "closure+closure" {
		t.Errorf("pairedCtx arg = %q", got)
	}
	keep := []Truth{{ID: "go-assignstmt--define@call+generic"}, {ID: "go-assignstmt--define@call+generic:ret"}}
	tags := []comboTag{{Ctx: "call+generic"}, {Ctx: "call+generic", Dir: "ret"}}
	parts := splitPaired("assignstmt--define", keep, tags, nil, nil)
	if len(parts) != 2 || parts[0].unit != "assignstmt--define" || parts[1].unit != "assignstmt--define--ret" ||
		parts[0].keepTag[0].Ctx != "call+generic" || parts[1].keepTag[0].Ctx != "call+generic:ret" {
		t.Errorf("parts: %+v", parts)
	}
	if !hasPairedDirs(dirNest) {
		t.Error("nest keeps both directions in one directory")
	}
	if got := goComboLang(dirNest); got.Name != "go" {
		t.Errorf("goComboLang(nest) = %+v", got)
	}
	if _, err := pairedLang(Lang{Name: "swift"}, t.TempDir(), t.TempDir(), dirNest); err == nil || !strings.Contains(err.Error(), "combos/swift/nest") {
		t.Errorf("swift: %v", err)
	}
}
