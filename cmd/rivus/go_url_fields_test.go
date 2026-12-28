package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// A URL of the standard library that is joined, resolved or copied keeps what each field holds in that field: a path
// joined to a fixed host leaves the host fixed (testdata/go-url-fields). A function whose name ends in Q has a finding,
// one that does not has none.
func TestGoURLFields(t *testing.T) {
	t.Parallel()
	dir := "../../testdata/go-url-fields"
	src, err := os.ReadFile(dir + "/main.go")
	if err != nil {
		t.Fatal(err)
	}
	sinks := map[string]bool{"get": true, "whole": true, "host": true, "path": true, "rawPath": true, "user": true,
		"opaque": true, "rawQuery": true, "fragment": true, "rawFragment": true, "fixed": true, "request": true, "join": true, "resolve": true, "twice": true, "against": true, "dup": true, "with": true, "hostOf": true, "innerHost": true, "main": true}
	want := map[string]bool{}
	for _, line := range strings.Split(string(src), "\n") {
		name, ok := strings.CutPrefix(line, "func ")
		if !ok {
			continue
		}
		if name = name[:strings.IndexByte(name, '(')]; !sinks[name] {
			want[name] = strings.HasSuffix(name, "Q")
		}
	}
	var res struct {
		Findings []struct {
			Sink struct{ Func string }
		}
	}
	out := runIn(t, binary, dir, nil, "analyze", "-no-builtin-sources-sinks", "-no-project-rules", "-rules", "lab.yaml", "-rules", "lab.rules.yaml", "-workers", "2", "./...")
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range res.Findings {
		got[f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]] = true
	}
	for name, q := range want {
		if got[name] != q {
			t.Errorf("%s: finding = %v, want %v", name, got[name], q)
		}
	}
}
