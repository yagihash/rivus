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
	const sha = "0123456789abcdef0123456789abcdef01234567"
	t.Setenv("PR_NUMBER", "1065")
	t.Setenv("BASE_SHA", sha)
	entryFor := func(file string, from, to, approval string) string {
		return `[{"file":"` + file + `","lang":"go","program":"reqhandler","side":"flow","metric":"control_ok","from":` + from + `,"to":` + to + `,` + approval + `"reason":"approved"}]`
	}
	entry := func(file string, from, to string) string { return entryFor(file, from, to, `"pr":1065,`) }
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
		"other pr":   entryFor("programs-baseline.json", "3", "2", `"pr":1066,`),
		"other base": entryFor("programs-baseline.json", "3", "2", `"base":"`+strings.Repeat("a", 40)+`",`),
		// a missing or malformed approval fails, it does not loosen
		"no approval": entryFor("programs-baseline.json", "3", "2", ``),
		"both":        entryFor("programs-baseline.json", "3", "2", `"pr":1065,"base":"`+sha+`",`),
		"pr string":   entryFor("programs-baseline.json", "3", "2", `"pr":"1065",`),
		"pr negative": entryFor("programs-baseline.json", "3", "2", `"pr":-1,`),
		"short base":  entryFor("programs-baseline.json", "3", "2", `"base":"0123456",`),
		"upper base":  entryFor("programs-baseline.json", "3", "2", `"base":"`+strings.ToUpper(sha)+`",`),
	} {
		if code, _, _ := run(write(name+".json", s)); code != 1 {
			t.Errorf("%s: must fail, got %d", name, code)
		}
	}
	if code, _, _ := run(filepath.Join(dir, "missing.json")); code != 1 {
		t.Errorf("a missing loosen file must fail, got %d", code)
	}
	// an entry for the base commit works too; one for another pull request does not, and is warned of
	if code, out, _ := run(write("b.json", entryFor("programs-baseline.json", "3", "2", `"base":"`+sha+`",`))); code != 0 || !strings.Contains(out, "loosened") {
		t.Errorf("an entry of the base commit must pass, got %d %s", code, out)
	}
	for _, env := range [][2]string{{"1066", sha}, {"", ""}, {"abc", ""}} {
		t.Setenv("PR_NUMBER", env[0])
		t.Setenv("BASE_SHA", env[1])
		if code, out, _ := run(write("p.json", entry("programs-baseline.json", "3", "2"))); code != 1 || strings.Contains(out, "  loosened") {
			t.Errorf("PR_NUMBER=%q BASE_SHA=%q: an entry of pull request 1065 must not loosen, got %d %s", env[0], env[1], code, out)
		}
	}
	t.Setenv("PR_NUMBER", "1065")
	t.Setenv("BASE_SHA", sha)
	// an entry that nothing used is warned of
	if err := os.Mkdir(filepath.Join(dir, "same"), 0o755); err != nil {
		t.Fatal(err)
	}
	same := write("same/programs-baseline.json", prog(3))
	var out, errb bytes.Buffer
	one := entry("programs-baseline.json", "3", "2")
	two := strings.TrimSuffix(one, "]") + "," + strings.TrimPrefix(one, "[")
	args := []string{"-base", base, "-baseline", same, "-loosen", write("u.json", two)}
	if code := programsRatchetMain(args, &out, &errb); code != 0 || strings.Count(out.String(), "WARNING") != 1 || !strings.Contains(out.String(), "WARNING: 2 unused entries") {
		t.Errorf("unused entries must be warned of in one line with their number, got %d %s", code, out.String())
	}
}

func TestRepoLoosenFileReads(t *testing.T) {
	if _, err := readLoosen(filepath.Join("..", "bench", "loosen.json")); err != nil {
		t.Fatal(err)
	}
}

// A push has neither variable: no entry of a file is used then.
func TestLoosenNothingWithoutPR(t *testing.T) {
	t.Cleanup(resetLoosen)
	t.Setenv("PR_NUMBER", "")
	t.Setenv("BASE_SHA", "")
	path := filepath.Join(t.TempDir(), "loosen.json")
	entry := `[{"file":"programs-baseline.json","lang":"go","program":"reqhandler","side":"flow","metric":"control_ok","from":3,"to":2,"pr":1065,"reason":"approved"}]`
	if err := os.WriteFile(path, []byte(entry), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := useLoosen(path, "programs-baseline.json"); err != nil {
		t.Fatal(err)
	}
	if len(loosenState.items) == 0 || loosened("go/reqhandler flow", "control_ok", 3, 2) {
		t.Errorf("an entry must be kept but not used without a pull request: %v", loosenState.items)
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
