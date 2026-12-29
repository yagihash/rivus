package builtin

import (
	"bytes"
	"path"
	"reflect"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/modelfile"
)

// A scope goes by the language in the name of a shipped file, and lists a file it did not read by a name made of that of
// the file: both have to be what the file says.
func TestShippedFilesAreNamedAfterWhatTheySay(t *testing.T) {
	e, err := embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range slices.Concat(e.models, e.packs) {
		if got := f.parsed().Language(); got != f.lang {
			t.Errorf("%s says it is of %q", f.name, got)
		}
	}
	for _, f := range e.models {
		read, err := RuleSet(f.name)
		if err != nil {
			t.Fatal(err)
		}
		unread, err := nameOnly(path.Base(f.name))
		if err != nil {
			t.Fatal(err)
		}
		if unread.Name != read.Name || unread.Origin != read.Origin {
			t.Errorf("%s: unread it is %s of %s, read it is %s of %s", f.name, unread.Name, unread.Origin, read.Name, read.Origin)
		}
	}
}

// Cover finds the shipped file of a function by its text, so every row that can be a sink has to be written as it is named.
func TestShippedFunctionsAreWrittenAsNamed(t *testing.T) {
	e, err := embedded()
	if err != nil {
		t.Fatal(err)
	}
	y, err := shipped(All)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range y.l.Rows {
		if r.Kind < modelfile.RowField && !slices.ContainsFunc(slices.Concat(e.models, e.packs), func(f shippedFile) bool {
			return f.lang == r.Language && bytes.Contains(f.data, []byte(r.Name))
		}) {
			t.Errorf("%s: no file of %s holds the name", r.Name, r.Language)
		}
	}
}

// Every set of a language reads the same with the files of its own language alone. The rule file names functions of more
// than one language: it must hold no sink of its own, with all the files or with some.
func TestScopesReadAsAllDoes(t *testing.T) {
	e, err := embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []Scope{All, Only("go"), Only("dart"), Only("rust"), Only("go", "dart")} {
		for _, f := range slices.Concat(e.models, e.packs, e.rules) {
			if f.lang != "" && !s.Has(f.lang) {
				continue
			}
			got, err := s.RuleSet(f.name)
			if err != nil {
				t.Fatalf("scope %d, %s: %v", s, f.name, err)
			}
			want, err := RuleSet(f.name)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("scope %d: %s differs from what all the files give", s, f.name)
			}
			if f.lang == "" && len(got.Sinks) != 0 {
				t.Errorf("scope %d: the rule file has %d sinks of its own, first %s", s, len(got.Sinks), got.Sinks[0].Symbol)
			}
		}
	}
}

func TestCover(t *testing.T) {
	model := "model: ex/m\nlanguage: rust\nentries:\n  - function: ex::sink\n    used_as: [{label: process.arguments, at: arg0}]\n"
	rule := func(function string) string {
		return "rules:\n  - extend: command_injection\n    add:\n      pairs:\n        - pair: ex\n          value_from: [{label: file.content}]\n          used_as:\n            - function: \"" + function + "\"\n              at: arg0\n"
	}
	for name, c := range map[string]struct {
		file string
		want Scope
	}{
		"no rule of another language":   {rule("example.com/app.Run"), Only("go")},
		"a model file":                  {model, Only("go", "rust")},
		"a rule naming a shipped row":   {rule("package:googleapis/bigquery/v2.dart#JobsResource.query"), Only("go", "dart")},
		"an unreadable file takes none": {"rules: [", Only("go")},
	} {
		got := Only("go").Cover([]modelfile.File{{Name: "u.yaml", Data: []byte(c.file)}})
		if got != c.want {
			t.Errorf("%s: scope %d, want %d", name, got, c.want)
		}
	}
	if Only("go", "dart", "rust") != All {
		t.Error("every language must be all")
	}
	if Only("go", "cobol") != All {
		t.Error("an unknown language must give all")
	}
}

// What a user's files make with the scope that covers them is what they make with all the files, the sinks that their
// rules name by a function included.
func TestScopedLayeringOfUserFiles(t *testing.T) {
	user := []modelfile.File{{Name: "u.yaml", Data: []byte(`rules:
  - extend: command_injection
    add:
      pairs:
        - pair: ex
          value_from: [{label: file.content}]
          used_as:
            - function: package:googleapis/bigquery/v2.dart#JobsResource.query
              at: arg0
            - function: example.com/app.Run
              at: arg0
`)}}
	read := func(s Scope) (out []any) {
		y, err := s.Layer(user, modelfile.Options{})
		if err != nil {
			t.Fatal(err)
		}
		rs, err := y.UserRuleSet("u.yaml")
		if err != nil {
			t.Fatal(err)
		}
		rules, err := y.RuleSet("default-rules.yaml")
		if err != nil {
			t.Fatal(err)
		}
		return []any{rs, rules, y.RulesByNames("u.yaml"), y.Removals("u.yaml"), y.Idle("u.yaml"), y.Unreceived("u.yaml")}
	}
	if !reflect.DeepEqual(read(Only("go").Cover(user)), read(All)) {
		t.Error("the covering scope reads the user's files otherwise than all the files do")
	}
}
