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

// Two spellings of one Rust type are two settings that cover one method: the user's wins over a bundled one, and within
// one side the read one does, whichever file comes first.
func TestTypeSettingOfTwoSpellings(t *testing.T) {
	file := func(name, spelling, key string) File {
		bundled, checked := name[0] == 'b', ""
		if bundled && key == "replaced_by_rows" { // a bundled file says that it was compared with the bodies
			checked = "\nlibrary: {module: t}\nchecked: [{package: t, versions: \">=1.0.0 <2.0.0\", checked_with: 1.2.0, how: compared_with_bodies, \"on\": \"2026-01-01\"}]"
		}
		return File{Name: name + ".yaml", Bundled: bundled, Data: []byte("model: t/" + name + checked +
			"\nlanguage: rust\nbodies:\n  " + key + ":\n    - type: " + spelling + "::T\nentries:\n  - function: t::" + name + "\n    moves: none\n")}
	}
	const read, replaced = "read_anyway", "replaced_by_rows"
	for _, c := range []struct {
		files    []File
		by, want string
	}{
		{[]File{file("a", "a-b", read), file("c", "a_b", replaced)}, ByUser, BodiesRead},
		{[]File{file("a", "a-b", replaced), file("c", "a_b", read)}, ByUser, BodiesRead},
		{[]File{file("a", "a-b", replaced), file("b", "a_b", read)}, ByUser, BodiesReplaced},
		{[]File{file("b", "a-b", read), file("c", "a_b", replaced)}, ByUser, BodiesReplaced},
		{[]File{file("a", "a-b", read), file("b", "a_b", replaced)}, ByUser, BodiesRead},
		{[]File{file("b1", "a-b", replaced), file("b2", "a_b", read)}, ByBundled, BodiesRead},
		{[]File{file("b1", "a-b", read), file("b2", "a_b", replaced)}, ByBundled, BodiesRead},
	} {
		set, err := Load(c.files)
		if err != nil {
			t.Fatal(err)
		}
		l, err := set.Layer(Options{})
		if err != nil {
			t.Fatal(err)
		}
		got, ok := l.typeSetting("rust", "a_b::T::m")
		if !ok || got.By != c.by || got.Value != c.want {
			t.Errorf("%s, %s: got %s by %s (%v), want %s by %s", c.files[0].Data, c.files[1].Data, got.Value, got.By, ok, c.want, c.by)
		}
		if _, ok := l.typeSetting("rust", "a_b::U::m"); ok {
			t.Error("a method of another type has a setting")
		}
	}
}
