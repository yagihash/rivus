package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// goTestSource is a test file that writes rules as strings. A ' stands for a backquote.
const goTestSource = `package x

const several = 'ruleset: t
sources:
  - {kind: call_result, symbol: example.com/a.Load, labels: [stored, user_input], rationale: why it is}
  - {kind: field, field: example.com/a.T.F, labels: [user_input]}
propagators:
  - {symbol: example.com/a.Kept, flows: [{from: arg0, to: result}], calls: [{fn: arg1, with: [arg0], ret: result0}], rationale: keeps it}
'

var added = "propagators:\n" +
	"  - {symbol: example.com/a.Pure, pure: true}\n"

const header = "sinks:\n  - {symbol: example.com/a.Run, category: test}\n"

var all = header + "  - {symbol: example.com/a.Do, category: test}\n" + name

var table = map[string]string{
	"two files":          "sinks:\n  - {symbol: example.com/a.Run, category: test, args: [0]}\n",
	"by hand, two keys": "replaces_bodies: true\npropagators:\n  - {symbol: strings.ToUpper, flows: [{from: arg0, to: result}]}\n",
	"refused":            "sources:\n  - symbol: a.B\n",
	"part":               "  - {symbol: example.com/a.Row, pure: true}\n",
	"format":             "propagators:\n  - {symbol: %s, pure: true}\n",
	"comment":            "# why\npropagators:\n  - {symbol: example.com/a.C, pure: true}\n",
	"nothing":            "ruleset: t\nsources: []\n",
	"new format":         "model: m\nlanguage: go\nentries: []\n",
	"not rules":          "key: value\n",
}

func grown(more string) string {
	doc := "propagators:\n  - {symbol: example.com/a.Grown, pure: true}\n"
	doc += more
	return doc
}

var indexed = "propagators:\n  - symbol: example.com/%[1]s.Run\n    pure: true\n"
`

func writeGoTest(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "x_test.go")
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(goTestSource, "'", "`")), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func runGoTests(t *testing.T, args ...string) (code int, out, errs string) {
	t.Helper()
	var o, e bytes.Buffer
	code = goTestsCommand(args, &o, &e)
	return code, o.String(), e.String()
}

func TestGoTestsListsAndRewrites(t *testing.T) {
	path := writeGoTest(t)
	before, _ := os.ReadFile(path)

	code, out, errs := runGoTests(t, path)
	if code != 0 {
		t.Fatal(errs)
	}
	for _, want := range []string{
		":3: would convert",
		":11: would convert",
		":14: not converted: joined with other strings",
		":16: not converted: joined with other strings",
		":19: not converted: needs a model file and a rule file, and a string holds one",
		":20: not converted: to be moved by hand: replaces_bodies",
		":20: not converted: to be moved by hand: rivus has rows of function strings.ToUpper",
		":21: not converted: rivus refuses it",
		":22: not converted: a part of a file",
		":23: not converted: a format string",
		":24: not converted: comments, which would be lost",
		":25: not converted: says nothing",
		"strings not converted, to be moved by hand: rivus has rows of the target: 1",
		"files: 1, strings: 13, converted: 2 (9 lines, ",
		"not converted: 11 (",
		":36: not converted: a format string",
		":31: not converted: joined with other strings",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
	if now, _ := os.ReadFile(path); !bytes.Equal(now, before) {
		t.Fatal("the file is written without -write")
	}

	if code, _, errs := runGoTests(t, "-write", path); code != 0 {
		t.Fatal(errs)
	}
	after, _ := os.ReadFile(path)
	if _, err := parser.ParseFile(token.NewFileSet(), path, after, 0); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"const several = `", "model: migrated/x-3", "model: migrated/x-11", "var added = `"} {
		if !bytes.Contains(after, []byte(want)) {
			t.Errorf("no %q in:\n%s", want, after)
		}
	}
	// what is not converted stays as it was
	for _, want := range []string{`const header = "sinks:\n`, `"two files":`, `category: test, args: [0]}\n",`, `replaces_bodies: true\n`} {
		if !bytes.Contains(after, []byte(want)) {
			t.Errorf("no %q in:\n%s", want, after)
		}
	}

	if code, out, errs := runGoTests(t, "-write", path); code != 0 || !strings.Contains(out, "converted: 0 ") {
		t.Fatal(out, errs)
	}
	if again, _ := os.ReadFile(path); !bytes.Equal(again, after) {
		t.Errorf("the second run changes the file:\n%s", again)
	}
}

func TestGoTestsEscapesWhatItPrints(t *testing.T) {
	var out bytes.Buffer
	report(&out, []*testString{{path: "a\x1b_test.go", reasons: []reason{{"c\u202e", "d\x1b[31m"}}}}, false)
	if strings.ContainsAny(out.String(), "\x1b\u202e") || !strings.Contains(out.String(), `d\u001b[31m`) {
		t.Errorf("%q", out.String())
	}
	// an error holds the path and what the Go parser says of the file
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a\x1b[31m_test.go"), []byte("not Go"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errs := runGoTests(t, dir)
	if code == 0 || strings.Contains(errs, "\x1b") || !strings.Contains(errs, `a\u001b[31m_test.go`) {
		t.Errorf("exit %d: %q", code, errs)
	}
}

// A line picks the string that is on it, and only that one is rewritten.
func TestGoTestsOneString(t *testing.T) {
	path := writeGoTest(t)
	if code, _, errs := runGoTests(t, "-write", path+":12"); code != 0 {
		t.Fatal(errs)
	}
	after, _ := os.ReadFile(path)
	if !bytes.Contains(after, []byte("model: migrated/x-11")) || !bytes.Contains(after, []byte("const several = `ruleset: t\n")) {
		t.Errorf("not only the string of line 11 is rewritten:\n%s", after)
	}
}

// A run that looks at nothing fails.
func TestGoTestsFindsNothing(t *testing.T) {
	path := writeGoTest(t)
	empty := t.TempDir()
	bare := filepath.Join(t.TempDir(), "y_test.go")
	if err := os.WriteFile(bare, []byte("package y\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {path + ":1"}, {path + ":x"}, {path + ":0"}, {empty}, {empty + ":3"}, {bare}, {"gotests.go"}, {"no_test.go"}} {
		if code, out, errs := runGoTests(t, args...); code == 0 || errs == "" {
			t.Errorf("%q: exit %d: %s%s", args, code, out, errs)
		}
	}
}

func TestGoTestsWalkLeavesTheInputsOfConversion(t *testing.T) {
	root, err := resolved(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"internal/modelfile", "scripts/modelconv", "internal/x", "internal/x/testdata"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, dir, "a_test.go"), []byte("package a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := places([]string{root})
	if err != nil || len(got) != 1 {
		t.Fatal(got, err)
	}
	if _, ok := got[filepath.Join(root, "internal/x/a_test.go")]; !ok {
		t.Error(got)
	}
	got, err = places([]string{filepath.Join(root, "scripts/modelconv")})
	if err != nil || len(got) != 1 {
		t.Error("a named directory is walked:", got, err)
	}
	// however the walk starts
	t.Chdir(filepath.Join(root, "internal"))
	got, err = places([]string{"."})
	if err != nil || len(got) != 1 {
		t.Error("from inside:", got, err)
	}
}

// A file that is named in two ways is rewritten once.
func TestGoTestsOneFileNamedTwice(t *testing.T) {
	once, twice := writeGoTest(t), writeGoTest(t)
	if code, _, errs := runGoTests(t, "-write", once); code != 0 {
		t.Fatal(errs)
	}
	link := filepath.Join(t.TempDir(), "link_test.go")
	if err := os.Symlink(twice, link); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Dir(twice))
	if code, out, errs := runGoTests(t, "-write", "x_test.go", twice, link, "."); code != 0 || !strings.Contains(out, "files: 1, ") {
		t.Fatal(out, errs)
	}
	want, _ := os.ReadFile(once)
	got, _ := os.ReadFile(twice)
	// the names of the models come from the name of the file and the line, which are the same
	if !bytes.Equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Every string that would be replaced, of the repository and of the fixture, means the same after it. With -v the list and the numbers are
// printed.
func TestGoTestStringsMeanTheSame(t *testing.T) {
	if testing.Short() {
		t.Skip("loads every shipped file once for each string")
	}
	fixture := writeGoTest(t)
	found, err := convertGoTests([]string{"../..", fixture})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	report(&out, found, false)
	t.Log(out.String())
	b := newBench(t)
	found = slices.DeleteFunc(found, func(s *testString) bool { return s.converted == nil })
	// the bound fails only a test that compares nothing: each removal of strings of the old form lowers the number, and a higher
	// bound would break with it
	if len(found) == 0 {
		t.Fatal("no string is converted: the strings were not found, or the conversion lost them")
	}
	for _, s := range found {
		name := filepath.Base(s.path) + "-" + strconv.Itoa(s.line)
		u := b.convert(t, strings.Replace(name, "_test.go", "", 1)+".yaml", s.text)
		if len(u.files) != 1 || !bytes.Equal(u.files[0].Data, s.converted) {
			t.Fatalf("%s: the replacement is not what is converted:\n%s", name, dump(u))
		}
		b.same(t, name, u)
		sameRationales(t, b, name, u)
		rs, err := model.Parse(strings.NewReader(s.text), name)
		if err != nil {
			t.Fatal(err)
		}
		// nothing of a string is left to be moved by hand, so all of its rows are compared
		if n, k := len(rs.Sources)+len(rs.Sinks)+len(rs.Sanitizers)+len(rs.Propagators), len(u.kept.Sources)+len(u.kept.Sinks)+len(u.kept.Sanitizers)+len(u.kept.Propagators); n != k {
			t.Errorf("%s: %d rows, %d compared", name, n, k)
		}
	}
}

// rationales are the reasons of the rows of sets, by what each row is of.
func rationales(sets ...*model.RuleSet) map[string]string {
	out := map[string]string{}
	add := func(target string, p model.Provenance) { out[target] += p.Rationale + "; " }
	for _, rs := range sets {
		for _, s := range rs.Sources {
			add(targetOf(s), s.Provenance)
		}
		for _, s := range rs.Sinks {
			add("function "+s.Symbol, s.Provenance)
		}
		for _, s := range rs.Sanitizers {
			add("function "+s.Symbol, s.Provenance)
		}
		for _, p := range rs.Propagators {
			add("function "+p.Symbol, p.Provenance)
		}
	}
	return out
}

// sameRationales compares what model.Merge does not read, so same does not see it. The library is compared there.
func sameRationales(t *testing.T, b bench, name string, u userConversion) {
	t.Helper()
	read := b.read(t, u)
	got := rationales(read[len(read)-len(u.files):]...)
	for target, want := range rationales(u.kept) {
		for why := range strings.SplitSeq(want, "; ") {
			if !strings.Contains(got[target], why) {
				t.Errorf("%s: %s: the rationale %q is lost:\n%s", name, target, why, dump(u))
			}
		}
	}
}
