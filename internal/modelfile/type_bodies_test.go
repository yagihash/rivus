package modelfile

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// The index of the types that `bodies` names gives, for every row of every bundled file, the answer that going through all
// the files for that one row gives. No bundled file names a type, so files of the user's name some that have rows, with both
// settings, one Rust type in two spellings of its crate among them.
func TestTypeSettingAsForEachRow(t *testing.T) {
	var files []File
	for _, dir := range []string{"../model/builtin/models", "../model/builtin/rules", "../packs/models"} {
		paths, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
		if err != nil || len(paths) == 0 {
			t.Fatalf("%s: %d files, %v", dir, len(paths), err)
		}
		for _, p := range paths {
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, File{Name: filepath.Base(p), Data: data, Bundled: true})
		}
	}
	user := func(name, language, key string, types ...string) {
		text := "model: t/" + name + "\nlanguage: " + language + "\nbodies:\n  " + key + ":\n"
		for _, typ := range types {
			text += "    - type: '" + typ + "'\n"
		}
		text += "entries:\n  - function: t." + name + "\n    moves: none\n"
		files = append(files, File{Name: name + ".yaml", Data: []byte(text)})
	}
	user("a", "go", "replaced_by_rows", "net/http.Request", "net/url.URL")
	user("b", "go", "read_anyway", "net/http.Cookie")
	user("c", "dart", "read_anyway", "dart:io#HttpRequest")
	user("d", "rust", "replaced_by_rows", "serde_json::Value")
	user("e", "rust", "read_anyway", "http::Uri", "serde-json::Value")
	set, err := Load(files)
	if err != nil {
		t.Fatal(err)
	}
	l, err := set.Layer(Options{})
	if err != nil {
		t.Fatal(err)
	}

	slow := func(language, symbol string) (out BodySetting, found bool) {
		for _, id := range slices.SortedFunc(maps.Keys(l.models), compareFiles) {
			m := l.models[id]
			for _, target := range slices.Concat(m.Bodies.ReadAnyway, m.Bodies.ReplacedByRows) {
				if m.Language != language || target.Type == "" {
					continue
				}
				declared := &model.RuleSet{BodyReplacedTypes: []model.BodyReplacedType{{Type: target.Type}}}
				if model.Merge(declared).ReplacedBy(symbol, symbol) == "" {
					continue
				}
				s := l.bodies[bodyKey{language, false, target.Type}]
				if !found || s.By == ByUser && out.By != ByUser || s.By == out.By && s.Value == BodiesRead {
					out, found = s, true
				}
			}
		}
		return out, found
	}
	found := map[string]int{}
	for _, row := range l.Rows {
		want, wantFound := slow(row.Language, row.Name)
		got, gotFound := l.typeSetting(row.Language, row.Name)
		if got != want || gotFound != wantFound {
			t.Errorf("%s %s: got %+v %v, want %+v %v", row.Language, row.Name, got, gotFound, want, wantFound)
		}
		if wantFound {
			found[row.Language]++
		}
	}
	if found["go"] == 0 || found["dart"] == 0 || found["rust"] == 0 {
		t.Errorf("rows of a named type, by language: %v; each needs some", found)
	}
}
