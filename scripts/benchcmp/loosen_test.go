package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestLoosenBase(t *testing.T) {
	t.Cleanup(resetLoosen)
	dir := t.TempDir()
	write := func(name, s string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	prog := func(controlOK int) string {
		return `{"go":{"reqhandler":{"flow":{"silent_miss":0,"false_positive":0,"match":5,"match_caveat":0,"control_ok":` + strconv.Itoa(controlOK) + `},"calls":{"silent_miss":0,"implicit_no_edge":0,"edge":1,"implicit_edge":0,"extra":0}}}}`
	}
	base := write("base.json", prog(3))
	pr := write("programs-baseline.json", prog(2))
	entry := func(file string, from, to string) string {
		return `[{"file":"` + file + `","lang":"go","program":"reqhandler","side":"flow","metric":"control_ok","from":` + from + `,"to":` + to + `,"reason":"approved"}]`
	}
	run := func(loosen string) (int, string, string) {
		var out, errb bytes.Buffer
		code := programsRatchetMain([]string{"-base", base, "-baseline", pr, "-loosen", loosen}, &out, &errb)
		return code, out.String(), errb.String()
	}
	if code, out, _ := run(write("a.json", entry("programs-baseline.json", "3", "2"))); code != 0 || !strings.Contains(out, "loosened") {
		t.Errorf("an approved loosening must pass and be printed, got %d %s", code, out)
	}
	for name, s := range map[string]string{
		"none":       `[]`,
		"from":       entry("programs-baseline.json", "4", "2"),
		"to":         entry("programs-baseline.json", "3", "1"),
		"other file": entry("std-baseline.json", "3", "2"),
		"broken":     `[{"file":`,
		"unknown":    `[{"file":"programs-baseline.json","bogus":1}]`,
		"no reason":  `[{"file":"programs-baseline.json","lang":"go","metric":"control_ok","from":3,"to":2}]`,
		"trailing":   `[] []`,
	} {
		if code, _, _ := run(write(name+".json", s)); code != 1 {
			t.Errorf("%s: must fail, got %d", name, code)
		}
	}
	if code, _, _ := run(filepath.Join(dir, "missing.json")); code != 1 {
		t.Errorf("a missing loosen file must fail, got %d", code)
	}
	// an entry that nothing used is warned of
	if err := os.Mkdir(filepath.Join(dir, "same"), 0o755); err != nil {
		t.Fatal(err)
	}
	same := write("same/programs-baseline.json", prog(3))
	var out, errb bytes.Buffer
	args := []string{"-base", base, "-baseline", same, "-loosen", write("u.json", entry("programs-baseline.json", "3", "2"))}
	if code := programsRatchetMain(args, &out, &errb); code != 0 || !strings.Contains(out.String(), "WARNING") {
		t.Errorf("an unused entry must be warned of, got %d %s", code, out.String())
	}
}

func TestRepoLoosenFileReads(t *testing.T) {
	if _, err := readLoosen(filepath.Join("..", "bench", "loosen.json")); err != nil {
		t.Fatal(err)
	}
}

// TestMain points the default of -loosen at an empty list, so that the tests of the -base checks do not depend on the directory they run in.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "loosen")
	if err != nil {
		panic(err)
	}
	defaultLoosenPath = filepath.Join(dir, "loosen.json")
	if err := os.WriteFile(defaultLoosenPath, []byte("[]\n"), 0o644); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
