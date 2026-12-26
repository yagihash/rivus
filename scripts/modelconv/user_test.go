package main

import (
	"bytes"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// bench is the two sides of the comparison that do not depend on the user's file: the shipped rule sets, and the files
// that they are read from.
type bench struct {
	targets  map[string]bool
	old      []*model.RuleSet
	files    []modelfile.File
	bundleID []modelfile.FileID
}

func newBench(t *testing.T) bench {
	t.Helper()
	shipped, err := shippedSets()
	if err != nil {
		t.Fatal(err)
	}
	b := bench{targets: targets(shipped...), old: shipped}
	for _, dir := range []string{"internal/model/builtin/models", "internal/packs/models", "internal/model/builtin/rules"} {
		names, err := filepath.Glob(filepath.Join("../..", dir, "*.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if len(names) == 0 {
			t.Fatalf("no file in %s", dir)
		}
		for _, n := range names {
			data, err := os.ReadFile(n)
			if err != nil {
				t.Fatal(err)
			}
			b.files = append(b.files, modelfile.File{Name: filepath.Base(n), Data: data, Bundled: true})
			b.bundleID = append(b.bundleID, modelfile.FileID{Name: filepath.Base(n), Bundled: true})
		}
	}
	return b
}

func (b bench) convert(t *testing.T, path, data string) userConversion {
	t.Helper()
	rs, err := model.Parse(strings.NewReader(data), path)
	if err != nil {
		t.Fatal(err)
	}
	u, err := convertUser(path, []byte(data), rs, b.targets)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// refusedBesideOwnLabel are the bundled files that cannot be read beside a source label of a user's own: their rules
// xss and open_redirect are at one place, and only the second one takes that label.
// TestOwnSourceLabelStopsBundledFiles says that they are these.
var refusedBesideOwnLabel = []string{"dart-dart_frog.yaml", "dart-shelf.yaml"}

// read is what rivus reads of the bundled model files and the files of a user.
func (b bench) read(t *testing.T, u userConversion) []*model.RuleSet {
	t.Helper()
	set, err := modelfile.Load(append(slices.Clone(b.files), u.files...))
	if err != nil {
		t.Fatalf("%v\n%s", err, dump(u))
	}
	var o modelfile.Options
	if len(u.renamed) > 0 {
		for _, name := range refusedBesideOwnLabel {
			o.Excluded = append(o.Excluded, modelfile.FileID{Name: name, Bundled: true})
		}
	}
	layered, err := set.Layer(o)
	if err != nil {
		t.Fatalf("%v\n%s", err, dump(u))
	}
	ids := slices.DeleteFunc(slices.Clone(b.bundleID), func(id modelfile.FileID) bool { return slices.Contains(o.Excluded, id) })
	for _, f := range u.files {
		ids = append(ids, modelfile.FileID{Name: f.Name})
	}
	var out []*model.RuleSet
	for _, id := range ids {
		rs, err := layered.RuleSet(id)
		if err != nil {
			t.Fatalf("%v\n%s", err, dump(u))
		}
		out = append(out, rs)
	}
	return out
}

func dump(u userConversion) string {
	var b bytes.Buffer
	for _, f := range u.files {
		b.WriteString("--- " + f.Name + "\n")
		b.Write(f.Data)
	}
	return b.String()
}

// same compares the rule bundle of the bundled files and the kept rows of a user's file with the one of their
// conversions.
func (b bench) same(t *testing.T, path string, u userConversion) {
	t.Helper()
	old := slices.DeleteFunc(slices.Clone(b.old), func(rs *model.RuleSet) bool {
		return len(u.renamed) > 0 && slices.Contains(refusedBesideOwnLabel, strings.TrimPrefix(rs.Origin, "builtin:"))
	})
	// A model file of Rust counts self as arg0 in every row. A rule file without self_first means the same by a
	// position, but on a call through a trait, and the names do not tell a method of a trait from one of a type.
	kept := *u.kept
	kept.SelfFirst = languageOf(u.kept) == model.LangRust
	want := merged(t, takingOwn(append(old, &kept), u))
	read := b.read(t, u)
	got := merged(t, read)
	// which functions count self as arg0, on the map and on each row: a model file of Rust says it of every row, and the
	// test of the bundled files compares it for theirs
	for symbol := range want["SelfFirst"].(map[string]any) {
		if got["SelfFirst"].(map[string]any)[symbol] == nil {
			t.Errorf("%s: %s: self_first is lost", path, symbol)
		}
	}
	withoutSelfFirst(want)
	withoutSelfFirst(got)
	for k := range want {
		if !reflect.DeepEqual(want[k], got[k]) {
			t.Errorf("%s: differs:\n%s", path, dump(u))
			diff(t, k, want[k], got[k])
		}
	}
	// Merge does not read the library that loads a file
	for _, rs := range read[len(read)-len(u.files):] {
		if rs.Pack != nil {
			t.Errorf("%s: a user's file has a library: %+v", path, rs.Pack)
		}
	}
}

// takingOwn is the one way in which the bundled rows read differently beside a source label of a user's own: the
// first pair of a rule whose sinks take user_input or everything is about every source but file.content, those of a
// user too, so a bundled sink that took user_input takes the own labels as well.
func takingOwn(sets []*model.RuleSet, u userConversion) []*model.RuleSet {
	var own []string
	for _, name := range u.renamed {
		own = append(own, name)
	}
	if own == nil {
		return sets
	}
	var out []*model.RuleSet
	for _, rs := range sets {
		changed := *rs
		changed.Sinks = slices.Clone(rs.Sinks)
		for i, s := range changed.Sinks {
			either := slices.ContainsFunc(sinkRules, func(r sinkRule) bool { return r.id == s.Category && r.takes == takesEither })
			if either && slices.Contains(s.Accepts, "user_input") {
				changed.Sinks[i].Accepts = slices.Sorted(slices.Values(append([]string{"user_input"}, own...)))
			}
		}
		out = append(out, &changed)
	}
	return out
}

func withoutSelfFirst(v any) {
	switch v := v.(type) {
	case map[string]any:
		delete(v, "SelfFirst")
		for _, x := range v {
			withoutSelfFirst(x)
		}
	case []any:
		for _, x := range v {
			withoutSelfFirst(x)
		}
	}
}

// userRuleFiles are the rule files under the directories of the repository that hold ones written as a user writes them.
func userRuleFiles(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, dir := range []string{"testdata", "extractor/dart/test", "extractor/rust/test", "scripts/benchcmp"} {
		err := filepath.WalkDir(filepath.Join("../..", dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != ".yaml" {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			var top map[string]any
			if yaml.Unmarshal(data, &top) != nil {
				return nil
			}
			for _, key := range []string{"ruleset", "sources", "propagators", "sanitizers", "sinks"} {
				if _, ok := top[key]; ok {
					out = append(out, strings.TrimPrefix(filepath.ToSlash(path), "../../"))
					break
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// A file has no language of its own: the rows of another one than that of its first row are moved by hand.
func TestUserRowsOfTwoLanguagesByHand(t *testing.T) {
	b := newBench(t)
	u := b.convert(t, "made.yaml", `ruleset: t
propagators:
  - {symbol: '(*example.com/a.T).M', flows: [{from: recv, to: result}]}
sinks:
  - {symbol: example.com/a.L, category: sql_injection, args: [0]}
  - {symbol: 'package:a/a.dart#C.m', category: sql_injection, args: [0]}
  - {symbol: 'a::b', category: sql_injection, args: [0]}
`)
	var got []string
	for _, h := range u.byHand {
		got = append(got, h.String())
	}
	want := []string{"made.yaml:6: a row of dart in a file of go", "made.yaml:7: a row of rust in a file of go"}
	if !slices.Equal(got, want) {
		t.Errorf("by hand:\n got %q\nwant %q", got, want)
	}
	if len(u.kept.Propagators) != 1 || len(u.kept.Sinks) != 1 {
		t.Errorf("kept: %+v", u.kept)
	}
	b.same(t, "made.yaml", u)
}

// Every rule file of the repository means the same after the conversion, but for the rows that are listed to be moved by
// hand. The files that rivus refuses are wrong on purpose and are left out. With -v the list and the sizes are printed.
func TestUserFilesMeanTheSame(t *testing.T) {
	if testing.Short() {
		t.Skip("loads every shipped file once for each rule file")
	}
	b := newBench(t)
	files, whole, oldLines, newLines, rows := 0, 0, 0, 0, 0
	reasons := map[string]int{}
	for _, path := range userRuleFiles(t) {
		data, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := model.Parse(bytes.NewReader(data), path); err != nil {
			t.Logf("refused by rivus: %v", err)
			continue
		}
		files++
		u := b.convert(t, path, string(data))
		b.same(t, path, u)
		for _, h := range u.byHand {
			t.Log("by hand: " + h.String())
			reasons[h.reason]++
			rows++
		}
		for old, name := range u.renamed {
			t.Logf("renamed: %s: %s -> %s", path, old, name)
		}
		if len(u.byHand) == 0 {
			whole++
			oldLines += bytes.Count(data, []byte("\n"))
			for _, f := range u.files {
				newLines += bytes.Count(f.Data, []byte("\n"))
			}
		}
	}
	for _, r := range slices.Sorted(maps.Keys(reasons)) {
		t.Logf("by hand, %s: %d", r, reasons[r])
	}
	t.Logf("files: %d, converted whole: %d (%d lines, %d after), rows by hand: %d", files, whole, oldLines, newLines, rows)
	if files < 150 || whole < 100 {
		t.Errorf("%d rule files, %d of them converted whole: the files were not found, or the conversion lost them", files, whole)
	}
}

// The exception that read makes is still needed, and is all of it.
func TestOwnSourceLabelStopsBundledFiles(t *testing.T) {
	b := newBench(t)
	u := b.convert(t, "made.yaml", `
ruleset: t
sources:
  - {kind: call_result, symbol: example.com/a.Load, labels: [stored]}
`)
	set, err := modelfile.Load(append(slices.Clone(b.files), u.files...))
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(modelfile.Options{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, id := range b.bundleID {
		if _, err := layered.RuleSet(id); err != nil {
			if !strings.Contains(err.Error(), "take different sources at the same places") {
				t.Fatal(err)
			}
			got = append(got, id.Name)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, refusedBesideOwnLabel) {
		t.Errorf("got %q, want %q", got, refusedBesideOwnLabel)
	}
}

// Each key that is converted means the same, alone and beside the others.
func TestUserKeysMeanTheSame(t *testing.T) {
	b := newBench(t)
	tests := map[string]string{
		"own category, every place": `
ruleset: t
sinks:
  - {symbol: example.com/a.Run, category: test, args: [0, 1], rationale: why}
  - {symbol: example.com/a.All, category: test}
  - {symbol: example.com/a.Do, category: test, parts: [{arg: 0, field: URL.Host}]}
`,
		"two categories of one function, one of them of rivus": `
ruleset: t
sinks:
  - {symbol: example.com/a.Run, category: test, args: [0]}
  - {symbol: example.com/a.Run, category: cmd, args: [1]}
  - {symbol: example.com/a.Query, category: sql_injection, args: [0]}
`,
		"own category with a condition": `
ruleset: t
sinks:
  - {symbol: example.com/a.Write, category: test, args: [1], when_arg_type: {arg: 0, types: [net/http.ResponseWriter]}}
`,
		"own source labels beside one of rivus, on several kinds": `
ruleset: t
sources:
  - {kind: call_result, symbol: example.com/a.Load, labels: [stored, user_input]}
  - {kind: field, field: example.com/a.T.F, labels: [bench]}
  - {kind: param_type, type: "*example.com/a.Req", labels: [stored]}
sinks:
  - {symbol: example.com/a.Run, category: bench, args: [0]}
  - {symbol: example.com/a.Query, category: sql_injection, args: [0], accepts: [user_input]}
`,
		"rust": `
ruleset: t
self_first: true
sources:
  - {kind: call_result, symbol: "a::load", labels: [bench]}
sinks:
  - {symbol: "a::run", category: bench, args: [0]}
`,
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			u := b.convert(t, "made.yaml", data)
			if len(u.byHand) > 0 {
				t.Fatalf("by hand: %v", u.byHand)
			}
			b.same(t, "made.yaml", u)
		})
	}
}

// What is not converted is listed with its line and why, and the rows beside it are converted.
func TestUserRowsByHand(t *testing.T) {
	b := newBench(t)
	u := b.convert(t, "made.yaml", `ruleset: t
self_first: true
sources:
  - {kind: call_result, symbol: os.Getenv, labels: [bench]}
propagators:
  - {symbol: example.com/a.Kept, flows: [{from: arg0, to: result}]}
  - {symbol: example.com/a.Visit, calls: [{on: arg0, method: V, with: [recv]}]}
  - {symbol: strings.ToUpper, flows: [{from: arg0, to: result}]}
  - {symbol: example.com/a.Stands, flows: [{from: arg0, to: result}], flows_unless_body: true}
  - {symbol: example.com/a.Field, flows: [{from: recv.label, to: result}]}
sanitizers:
  - {symbol: example.com/a.Clean, drops: [user_input], adds: [cleaned], neutralises: [xss]}
sinks:
  - {symbol: database/sql.Open, category: test, args: [0]}
  - {symbol: example.com/a.Run, category: test, args: [0], accepts: [user_input]}
  - {symbol: example.com/a.Log, category: test, args: [0], varargs: [0]}
`)
	var got []string
	for _, h := range u.byHand {
		got = append(got, h.String())
	}
	want := []string{
		"made.yaml:2: self_first",
		"made.yaml:4: rivus has rows of function os.Getenv",
		"made.yaml:7: calls with on",
		"made.yaml:8: rivus has rows of function strings.ToUpper",
		"made.yaml:9: flows_unless_body",
		"made.yaml:10: from \"recv.label\": a flow from a field (`argN.Field`) is not implemented yet",
		"made.yaml:12: adds cleaned, neutralises",
		"made.yaml:14: rivus has rows of function database/sql.Open",
		"made.yaml:15: accepts with a category of your own",
		"made.yaml:16: varargs",
	}
	if !slices.Equal(got, want) {
		t.Errorf("by hand:\n got %q\nwant %q", got, want)
	}
	if len(u.kept.Propagators) != 1 || u.kept.Propagators[0].Symbol != "example.com/a.Kept" || len(u.kept.Sources)+len(u.kept.Sinks)+len(u.kept.Sanitizers) != 0 {
		t.Errorf("kept: %+v", u.kept)
	}
	b.same(t, "made.yaml", u)
	if _, ok := labelNames["bench"]; ok {
		t.Error("a label of a user's stays in the names of the bundled files")
	}
}
