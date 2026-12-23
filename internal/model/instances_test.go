package model

import "testing"

func TestStripTypeArgs(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"(pkg.T).M":                       "(pkg.T).M",
		"(a.b/pkg.Iface[a.b/pkg.Msg]).M":  "(a.b/pkg.Iface).M",
		"(*pkg.Req[T]).M":                 "(*pkg.Req).M",
		"(pkg.P[string, pkg.Q[[]int]]).M": "(pkg.P).M",
		"*pkg.Req[map[string]int]":        "*pkg.Req",
		"[]*pkg.Req[int]":                 "[]*pkg.Req",
		"[4]pkg.Req[int]":                 "[4]pkg.Req",
		"map[string]*pkg.Req[int]":        "map[string]*pkg.Req",
		"chan []byte":                     "chan []byte",
	} {
		if got := StripTypeArgs(in); got != want {
			t.Errorf("StripTypeArgs(%q) = %q, want %q", in, got, want)
		}
	}
}
