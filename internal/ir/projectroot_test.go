package ir

import "testing"

func TestProjectRootOf(t *testing.T) {
	for _, c := range []struct {
		name  string
		funcs map[string]string // function ID to the file of its position
		want  ProjectRoot
	}{
		{"a file", map[string]string{"file:///d/app/bin/a.dart#f": "bin/a.dart"}, "file:///d/app/"},
		{"a percent-encoded name", map[string]string{"file:///d/my%20app/bin/my%20file.dart#f": "bin/my file.dart"}, "file:///d/my%20app/"},
		{"the same name at two depths", map[string]string{"file:///d/app/bin/a.dart#f": "bin/a.dart", "file:///d/app/a.dart#f": "a.dart"}, "file:///d/app/"},
		{"a folder with the name of the project's directory", map[string]string{"file:///d/app/bin/a.dart#f": "bin/a.dart", "file:///d/app/app/bin/a.dart#f": "app/bin/a.dart"}, "file:///d/app/"},
		{"a part beside its library", map[string]string{"file:///d/app/bin/main.dart#f": "bin/part.dart"}, "file:///d/app/"},
		{"no file named by a URI", map[string]string{"package:app/a.dart#f": "lib/a.dart", "example.com/x.F": "x.go"}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := &Program{}
			for id, file := range c.funcs {
				p.Funcs = append(p.Funcs, &Func{ID: FuncID(id), Pos: Pos{File: file, Line: 1}})
			}
			if got := ProjectRootOf(MemSource(p)); got != c.want {
				t.Errorf("ProjectRootOf = %q, want %q", got, c.want)
			}
		})
	}
}

// A dependency and a file outside the project are not renamed.
func TestProjectRootRelative(t *testing.T) {
	r := ProjectRoot("file:///d/app/")
	for in, want := range map[string]string{
		"file:///d/app/bin/a.dart#f":       "file:bin/a.dart#f",
		"List<file:///d/app/a.dart#T>":     "List<file:a.dart#T>",
		"file:///d/app-other/a.dart#f":     "file:///d/app-other/a.dart#f",
		"package:app/a.dart#f":             "package:app/a.dart#f",
		"file:///elsewhere/bin/a.dart#f$1": "file:///elsewhere/bin/a.dart#f$1",
	} {
		if got := r.Relative(in); got != want {
			t.Errorf("Relative(%q) = %q, want %q", in, got, want)
		}
	}
	if got := ProjectRoot("").Relative("file:///d/a.dart#f"); got != "file:///d/a.dart#f" {
		t.Errorf("with no root, Relative = %q", got)
	}
}
