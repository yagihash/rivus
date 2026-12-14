package main

import (
	"strings"
	"testing"
)

func TestDepthBeyond(t *testing.T) {
	// app (main) -> a -> b -> c; app -> fmt (std) -> d (std); app -> c via a test variant only
	in := `{"ImportPath":"c","Standard":false,"Module":{"Main":false}}
{"ImportPath":"b","Imports":["c"],"Module":{"Main":false}}
{"ImportPath":"a","Imports":["b"],"Module":{"Main":false}}
{"ImportPath":"d","Standard":true}
{"ImportPath":"fmt","Imports":["d"],"Standard":true}
{"ImportPath":"app","Imports":["a","fmt"],"Module":{"Main":true}}
{"ImportPath":"app [app.test]","Imports":["a","c"],"Module":{"Main":true}}
{"ImportPath":"app.test","Imports":["app [app.test]"]}
`
	for depth, want := range map[int]string{1: "a,b,c", 2: "b", 3: "", 4: ""} {
		got, err := depthBeyond(strings.NewReader(in), depth)
		if err != nil {
			t.Fatal(err)
		}
		if s := strings.Join(got, ","); s != want {
			t.Errorf("depth %d: %q, want %q", depth, s, want)
		}
	}
}
