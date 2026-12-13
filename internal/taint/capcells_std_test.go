package taint

import "testing"

func TestIsGoStdFunc(t *testing.T) {
	for id, want := range map[string]bool{
		"maps.Keys":             true,
		"maps.Keys$1":           true,
		"(*net/http.Client).Do": true,
		"sync.OnceValue$1":      true,
		"github.com/goccy/go-json/internal/encoder/vm.Run": false,
		"(*google.golang.org/grpc.ClientConn).Close":       false,
		"package:foo/bar.dart::baz":                        false,
		"dart:core::List.map":                              false,
		"":                                                 false,
	} {
		if got := isGoStdFunc(id); got != want {
			t.Errorf("isGoStdFunc(%q) = %v, want %v", id, got, want)
		}
	}
}
