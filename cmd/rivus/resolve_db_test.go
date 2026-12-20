package main

import (
	"bytes"
	"path/filepath"
	"testing"
)

// resolve -db answers exactly as resolve -index does for the same run, and refuses what it cannot answer from.
func TestResolveDBSameAsIndex(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	bm, _ := w.bookmarks()
	db := filepath.Join(w.dir, "g.db")

	w.run("index", "-rules", "rules.yaml", "-o", "idx.json", "./main")
	w.run("index", "-flow", "-rules", "rules.yaml", "-db", db, "./main")

	want := w.run("resolve", "-bookmarks", bm, "-index", "idx.json")
	got := w.run("resolve", "-bookmarks", bm, "-db", db)
	want, got = fixClocks(want), fixClocks(got)
	if !bytes.Equal(want, got) {
		t.Errorf("resolve -db differs from resolve -index\nindex: %s\ndb:    %s", want, got)
	}
	if len(want) == 0 {
		t.Error("empty output: nothing was compared")
	}
}

func TestResolveDBRefuses(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	bm, _ := w.bookmarks()
	plain := filepath.Join(w.dir, "plain.db")
	w.run("index", "-db", plain, "./main")

	if out := runFail(t, w.dir, "resolve", "-bookmarks", bm, "-db", plain); !bytes.Contains([]byte(out), []byte("流れの層がありません")) {
		t.Errorf("a file without findings: %s", out)
	}
	if out := runFail(t, w.dir, "resolve", "-bookmarks", bm, "-db", plain, "-index", plain); !bytes.Contains([]byte(out), []byte("cannot be combined")) {
		t.Errorf("two saved results: %s", out)
	}
}

// A db written by `analyze -db` answers resolve as the JSON of the same run does.
func TestResolveDBFromAnalyze(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	bm, _ := w.bookmarks()
	db := filepath.Join(w.dir, "a.db")

	w.run("index", "-rules", "rules.yaml", "-o", "idx.json", "./main")
	w.run("analyze", "-sites", "-rules", "rules.yaml", "-db", db, "./main")

	want := w.run("resolve", "-bookmarks", bm, "-index", "idx.json")
	got := w.run("resolve", "-bookmarks", bm, "-db", db)
	want, got = fixClocks(want), fixClocks(got)
	if !bytes.Equal(want, got) {
		t.Errorf("resolve -db on an analyze -db file differs from resolve -index\nindex: %s\ndb:    %s", want, got)
	}
	if len(want) == 0 {
		t.Error("empty output: nothing was compared")
	}
}
