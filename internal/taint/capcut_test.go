package taint

import "testing"

func TestCutNameIsTheLastFieldThatTheCutDropped(t *testing.T) {
	for _, tc := range []struct{ full, kept, want string }{
		{"/a/b/c/last", "/a/b/c", "last"},
		{"/a/b/c/st/*/last", "/a/b/c", "last"},
		{"/a/b/c/st/*", "/a/b/c", "st"},
		{"/a/b/c/[]", "/a/b/c", ""},
		{"/a/b/c/cap:x:0/*", "/a/b/c", ""},
		{"/a/b/c", "/a/b/c", ""},
	} {
		if got := cutName(tc.full, tc.kept); got != tc.want {
			t.Errorf("cutName(%q, %q) = %q; want %q", tc.full, tc.kept, got, tc.want)
		}
	}
}

func TestUnionNamesIsSortedAndKeepsBoth(t *testing.T) {
	got := unionNames([]string{"b", "d"}, []string{"a", "d"})
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "d" {
		t.Errorf("unionNames = %q", got)
	}
	if unionNames(nil, nil) != nil {
		t.Error("the union of nothing is nothing")
	}
}
