package modelfile

import "testing"

// `bodies.default` is said of the modules of `library`: a file without them is refused, not read as saying nothing.
func TestBodiesDefaultNeedsLibrary(t *testing.T) {
	const want = ": E-missing-field: `bodies.default` is about the modules of `library`, and the file has no \"library\"; add `library: {module: ...}`, or take `default` out"
	for _, c := range []struct {
		name string
		file codeCase
		want string
	}{
		{"a user's read", userModel("bodies: {default: read}\nentries: []\n"), "m.yaml:3" + want},
		{"a user's replaced_by_rows", userModel("entries: []\nbodies:\n  reason: r\n  default: replaced_by_rows\n"), "m.yaml:5" + want},
		{"a bundled read", bundledModel("bodies: {default: read}\nentries: []\n"), "bundled.yaml:3" + want},
		{"no default", userModel("bodies: {read_anyway: [{function: a.F}]}\nentries: []\n"), ""},
		{"with a library", userModel("library: {module: a}\nbodies: {default: read}\nentries: []\n"), ""},
		{"with the standard library", userModel("library: {module: std}\nbodies: {default: read}\nentries: []\n"), ""},
		{"a library without a module has its own error only", userModel("library: {}\nbodies: {default: read}\nentries: []\n"),
			"m.yaml:3: E-missing-field: library has no \"module\"; add `module:` or `modules:`"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := loadText(t, c.file); got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}
