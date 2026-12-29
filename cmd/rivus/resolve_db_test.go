package main

import (
	"bytes"
	"testing"
)

// resolve -db answers exactly as resolve of the source does for the same run, and refuses what it cannot answer from.
func TestResolveDBSameAsSource(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	bm, _ := w.bookmarks()
	db := w.out("g.db")

	w.run("index", "-flow", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-db", db, "./main")

	want := w.run("resolve", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-bookmarks", bm, "./main")
	got := w.run("resolve", "-bookmarks", bm, "-db", db)
	want, got = fixClocks(want), fixClocks(got)
	if !bytes.Equal(want, got) {
		t.Errorf("resolve -db differs from resolve of the source\nsource: %s\ndb:     %s", want, got)
	}
	if len(want) == 0 {
		t.Error("empty output: nothing was compared")
	}
}

func TestResolveDBRefuses(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	bm, _ := w.bookmarks()
	plain := w.out("plain.db")
	w.run("index", "-db", plain, "./main")

	if out := runFail(t, w.dir, exitNoFlowLayer, "resolve", "-bookmarks", bm, "-db", plain); !bytes.Contains([]byte(out), []byte("has no flow layer")) {
		t.Errorf("a file without findings: %s", out)
	}
}

// A db written by `analyze -db` answers resolve as the source does.
func TestResolveDBFromAnalyze(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	bm, _ := w.bookmarks()
	db := w.out("a.db")

	w.run("analyze", "-sites", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-db", db, "./main")

	want := w.run("resolve", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-bookmarks", bm, "./main")
	got := w.run("resolve", "-bookmarks", bm, "-db", db)
	want, got = fixClocks(want), fixClocks(got)
	if !bytes.Equal(want, got) {
		t.Errorf("resolve -db on an analyze -db file differs from resolve of the source\nsource: %s\ndb:     %s", want, got)
	}
	if len(want) == 0 {
		t.Error("empty output: nothing was compared")
	}
}
