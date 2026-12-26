package modelfile

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// `read_impls` is for the bundled files of Rust, and only says something when it is true: anything else is an error
// with the line, not a key that is dropped.
func TestReadImplsIsRefused(t *testing.T) {
	for _, tc := range []struct {
		name, language, value string
		bundled               bool
		want                  string // the start of the error, "" where the file reads
	}{
		{"bundled Rust", "rust", "true", true, ""},
		{"a user's file", "rust", "true", false, "m.yaml:3: E-bundled-only: "},
		{"a user's false", "rust", "false", false, "m.yaml:3: E-bundled-only: "},
		{"Go", "go", "true", true, "m.yaml:3: E-value: `read_impls` is only for Rust"},
		{"Dart", "dart", "true", true, "m.yaml:3: E-value: `read_impls` is only for Rust"},
		{"false", "rust", "false", true, "m.yaml:3: E-value: `read_impls` only takes true"},
		{"a string", "rust", `"true"`, true, "m.yaml:3: E-value: `read_impls` only takes true"},
		{"nothing", "rust", "", true, "m.yaml:3: E-value: `read_impls` only takes true"},
		{"a mapping", "rust", "{a: true}", true, "m.yaml:3: E-value: `read_impls` only takes true"},
	} {
		src := "model: a/b\nlanguage: " + tc.language + "\nread_impls: " + tc.value + "\nentries: []\n"
		set, err := Load([]File{{Name: "m.yaml", Data: []byte(src), Bundled: tc.bundled}})
		switch {
		case tc.want == "" && (err != nil || !set.Models[0].ReadImpls):
			t.Errorf("%s: %v", tc.name, err)
		case tc.want != "" && (err == nil || !strings.HasPrefix(err.Error(), tc.want)):
			t.Errorf("%s: error %v, want %q", tc.name, err, tc.want)
		}
	}
}

// The mark is of the functions whose row says how values pass, as `read_impls` of a rule file marks its propagators: one
// that only is a source or a sink is not marked.
func TestReadImplsMarksTheRowsThatMoveValues(t *testing.T) {
	const src = `model: a/b
language: rust
read_impls: true
entries:
- function: a::T::moves
  moves: [{from: arg0, to: result0}]
- function: a::T::checked
  moves: [{from: arg0, to: result0}]
  adds_check: [{label: checked.for_every_rule, at: result0}]
- function: a::T::pure
  moves: none
- function: a::T::calls
  calls: [{function_at: arg1}]
- function: a::T::source
  value_from: [{label: http.request, at: result0}]
- function: a::T::sink
  used_as: [{label: sql.statement, at: arg0}]
`
	set, err := Load([]File{{Name: "m.yaml", Data: []byte(src), Bundled: true}})
	if err != nil {
		t.Fatal(err)
	}
	layered, err := set.Layer(Options{})
	if err != nil {
		t.Fatal(err)
	}
	rs, err := layered.RuleSet(FileID{Name: "m.yaml", Bundled: true})
	if err != nil {
		t.Fatal(err)
	}
	got := slices.Sorted(maps.Keys(model.Merge(rs).ReadImpls))
	if want := []string{"a::T::calls", "a::T::checked", "a::T::moves", "a::T::pure"}; !slices.Equal(got, want) {
		t.Errorf("marked %q, want %q", got, want)
	}
}
