package modelfile

import "testing"

func TestLibraryModulesThatCannotBeWritten(t *testing.T) {
	for _, c := range []struct{ name, library, want string }{
		{"both keys", "library:\n  module: a\n  modules: [b]\n", "bundled.yaml:5: E-key-conflict: library has both `module` and `modules`; keep `modules` and put the name of `module` in it"},
		{"an empty list", "library:\n  modules: []\n", "bundled.yaml:4: E-empty-list: \"modules\" is an empty list; write at least one item, or leave the key out"},
		{"one name twice", "library:\n  modules:\n  - a\n  - a\n", "bundled.yaml:6: E-value: \"a\" is in `modules` twice; write each name once"},
		{"std", "library:\n  modules: [a, std]\n", "bundled.yaml:4: E-value: `std` cannot be an item of `modules`; write `module: std` alone"},
		{"neither key", "library: {}\n", "bundled.yaml:3: E-missing-field: library has no \"module\"; add `module:` or `modules:`"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := loadText(t, bundledModel(c.library+"entries: []\n")); got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}

// What one of the user's files says of a library's bodies holds for every module it names, and clashes on any of them.
func TestBodiesOfEveryModule(t *testing.T) {
	const both = userHead + "library: {modules: [a, b]}\nbodies: {default: replaced_by_rows}\nentries: []\n"
	l := layered(t, codeCase{"m.yaml", both}, Options{})
	for _, module := range []string{"a", "b"} {
		if got := l.BodiesOf(BodyQuery{Language: "go", Module: module}).Value; got != BodiesReplaced {
			t.Errorf("%s: %s", module, got)
		}
	}
	wantCode(t, codeCase{"m.yaml", both, "n.yaml", "model: e/f\nlanguage: go\nlibrary: {module: b}\nbodies: {default: read}\nentries: []\n"},
		Options{}, string(CodeBodiesConflict))
}
