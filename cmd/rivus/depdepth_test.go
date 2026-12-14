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
`
	for depth, want := range map[int]string{1: "a,b,c", 2: "b,c", 3: "c", 4: ""} {
		got, err := depthBeyond(strings.NewReader(in), depth)
		if err != nil {
			t.Fatal(err)
		}
		if s := strings.Join(got, ","); s != want {
			t.Errorf("depth %d: %q, want %q", depth, s, want)
		}
	}
}
