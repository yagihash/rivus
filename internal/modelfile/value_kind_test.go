package modelfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// A value that can never meet anything is refused with its file, line and code, and what stands next to it is taken.
func TestValuesThatMeetNothing(t *testing.T) {
	marker := func(language, m string) string {
		return "model: a/b\nlanguage: " + language + "\nentries:\n- marker: '" + m + "'\n  value_from: [{label: http.request, as: parameter}]\n"
	}
	markerCall := func(call string) string {
		return head + "entries:\n- marker: M*\n  value_from: [{label: http.request, as: parameter, marker_call: '" + call + "'}]\n"
	}
	function := func(language, f string) string {
		return "model: a/b\nlanguage: " + language + "\nentries:\n- function: '" + f + "'\n  moves: none\n"
	}
	subtype := func(language string) string {
		return "model: a/b\nlanguage: " + language + "\nentries:\n- type: a.T\n  value_from: [{label: http.request, as: subtype_parameter, with_param_type: a.P}]\n"
	}
	extendSubtype := func(language string) string {
		return "model: a/b\nlanguage: " + language + "\nentries:\n- extend: a.T\n  add:\n    value_from: [{label: http.request, as: subtype_parameter}]\n"
	}
	rule := func(f string) string {
		return "rules:\n- rule: r\n  pairs: [{pair: p, value_from: [{label: http.request}], used_as: [{function: '" + f + "', at: arg0}]}]\n"
	}
	for _, c := range []struct {
		name, text string
		line       int    // 0: the file is taken
		says       string // in the error
	}{
		{"marker M*", marker("go", "M*"), 0, ""},
		{"marker of one name", marker("go", "mustEmbedUnimplementedServer"), 0, ""},
		{"marker with a digit after a star", marker("go", "*1"), 0, ""},
		{"marker with a class", marker("go", "[A-Z]?_*"), 0, ""},
		{"marker with a class that has no end in it", marker("go", "[!-~]x"), 0, ""},
		{"marker beyond ASCII", marker("go", "é*"), 0, ""},
		{"marker of Rust", marker("rust", "M*"), 4, "`function:`"},
		{"marker of Dart", marker("dart", "M*"), 4, "subtype_parameter"},
		{"marker a-b", marker("go", "a-b"), 4, "not a method name"},
		{"marker M(", marker("go", "M("), 4, "not a method name"},
		{"marker M,x", marker("go", "M,x"), 4, "not a method name"},
		{"marker 1x", marker("go", "1x"), 4, "not a method name"},
		{"marker with a digit first after ?", marker("go", "[0-9]x"), 4, "not a method name"},
		{"marker with a class of no identifier", marker("go", "M[.]"), 4, "not a method name"},
		{"marker with an escaped star", marker("go", `M\*`), 4, "not a method name"},
		{"marker a.b", marker("go", "a.b"), 4, "not a method name"},
		{"marker that is no glob", marker("go", "M["), 4, "not a glob"},

		{"marker_call with type parameters", markerCall("a.F[T]"), 0, ""},
		{"marker_call of a generic method", markerCall("(*a.T[K, V]).M"), 0, ""},
		{"marker_call with no ]", markerCall("a.F[x y"), 5, "not the symbol of a function"},
		{"marker_call with no ] and no space", markerCall("a.F[x"), 5, "not the symbol of a function"},
		{"marker_call with no [", markerCall("a.Fx]"), 5, "not the symbol of a function"},

		{"function with brackets", function("go", "a.F[map[string]int]"), 0, ""},
		{"function with no ]", function("go", "a.F[T"), 4, "square bracket"},
		{"Dart operator", function("dart", "package:a/a.dart#C.[]="), 0, ""},
		{"Dart operator <", function("dart", "package:a/a.dart#C.<"), 0, ""},
		{"Rust slice", function("rust", "<[T] as a::Tr>::f"), 0, ""},
		{"type with no ]", head + "entries:\n- type: '*a.T[K'\n  value_from: [{label: http.request, as: parameter}]\n", 4, "square bracket"},
		{"field with no ]", head + "entries:\n- field: 'a.T[K.F'\n  value_from: [{label: http.request}]\n", 4, "square bracket"},
		{"function of a rule with no ]", rule("a.F[T"), 3, "square bracket"},
		{"function of a rule", rule("a.F[T]"), 0, ""},

		{"subtype_parameter of Dart", subtype("dart"), 0, ""},
		{"subtype_parameter of Go", subtype("go"), 0, ""},
		{"subtype_parameter of Rust", subtype("rust"), 5, "`function:`"},
		{"subtype_parameter in extend of Rust", extendSubtype("rust"), 6, "`function:`"},
	} {
		_, err := Load([]File{{Name: "u.yaml", Data: []byte(c.text)}})
		if c.line == 0 {
			if err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
			continue
		}
		errs, _ := err.(Errors)
		if len(errs) != 1 {
			t.Errorf("%s: got %v, want one error", c.name, err)
			continue
		}
		e := errs[0]
		if e.File != "u.yaml" || e.Line != c.line || e.Code != CodeValue || !strings.Contains(e.What+"; "+e.Fix, c.says) {
			t.Errorf("%s: got %v, want %s at u.yaml:%d that says %q", c.name, e, CodeValue, c.line, c.says)
		}
		// what is written instead is nothing that the language refuses
		if strings.Contains(c.name, "of Rust") && strings.Contains(e.Fix, "subtype_parameter") {
			t.Errorf("%s: %q offers what Rust does not have", c.name, e.Fix)
		}
	}
}

// Every string that a file writes under a key is judged (reader.str): a key that took its value without saying what
// the value names could take one that meets nothing. The keys are those of keyTable, which TestKeyTableIsWhole holds
// to the code, and those of the bundled files, which have the keys that are not for a user.
func TestEveryValueIsJudged(t *testing.T) {
	type file struct {
		name, text string
		bundled    bool
	}
	var files []file
	for _, row := range keyTable {
		_, on := row.texts()
		files = append(files, file{name: row.String(), text: on})
	}
	bundled, err := filepath.Glob("../model/builtin/models/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	more, err := filepath.Glob("../model/builtin/models/*/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range append(bundled, more...) {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file{name: p, text: string(data), bundled: true})
	}
	if len(bundled)+len(more) == 0 {
		t.Fatal("no bundled file")
	}
	judged := 0
	for _, f := range files {
		r := &reader{file: f.name, bundled: f.bundled}
		r.read([]byte(f.text))
		if len(r.errs) > 0 {
			if f.bundled {
				t.Fatalf("%s: %v", f.name, r.errs)
			}
			continue // a key that is refused takes no value
		}
		at := map[[2]int]bool{}
		for n := range r.judged {
			at[[2]int{n.Line, n.Column}] = true
		}
		var doc yaml.Node
		if err := yaml.Unmarshal([]byte(f.text), &doc); err != nil {
			t.Fatal(err)
		}
		var walk func(n *yaml.Node, key string)
		walk = func(n *yaml.Node, key string) {
			switch n.Kind {
			case yaml.MappingNode:
				for i := 0; i+1 < len(n.Content); i += 2 {
					// record_only is kept for people and not read
					if k := n.Content[i].Value; k != "record_only" {
						walk(n.Content[i+1], k)
					}
				}
			case yaml.ScalarNode:
				// `none` is a word of value_from and moves, not a value of theirs
				if n.ShortTag() != "!!str" || n.Value == "none" {
					return
				}
				if !at[[2]int{n.Line, n.Column}] {
					t.Errorf("%s:%d: the value %q of %q is taken without being judged", f.name, n.Line, n.Value, key)
				}
				judged++
			default:
				for _, c := range n.Content {
					walk(c, key)
				}
			}
		}
		walk(&doc, "")
	}
	if judged == 0 {
		t.Fatal("no value was judged")
	}
}

// The keys of `as: subtype_parameter` are refused under `as: parameter` without offering what the language refuses.
func TestSubtypeKeyFix(t *testing.T) {
	for language, offered := range map[string]bool{"go": true, "rust": false, "dart": true} {
		_, err := Load([]File{{Name: "u.yaml", Data: []byte("model: a/b\nlanguage: " + language +
			"\nentries:\n- type: a.T\n  value_from: [{label: http.request, as: parameter, with_param_type: a.P}]\n")}})
		errs, _ := err.(Errors)
		if len(errs) != 1 || errs[0].Code != CodeKeyConflict || strings.Contains(errs[0].Fix, "subtype_parameter") != offered {
			t.Errorf("%s: %v", language, err)
		}
	}
}

// A method name and a marker of the same letters get one answer, and a position takes the same names.
func TestIdentifierIsOneDecision(t *testing.T) {
	for name, is := range map[string]bool{"M": true, "_a1": true, "é": true, "Überprüfen": true, "名": true, "a١": true, "1x": false, "a-b": false} {
		for key, text := range map[string]string{
			"method":   head + "entries:\n- function: a.F\n  calls: [{method: '" + name + "', with: [recv]}]\n",
			"marker":   head + "entries:\n- marker: '" + name + "'\n  value_from: [{label: http.request, as: parameter}]\n",
			"position": head + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: 'arg0." + name + "'}]\n",
		} {
			if _, err := Load([]File{{Name: "u.yaml", Data: []byte(text)}}); (err == nil) != is {
				t.Errorf("%s %q: %v, want taken %v", key, name, err, is)
			}
		}
	}
}
