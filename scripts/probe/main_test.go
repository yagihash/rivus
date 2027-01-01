package main

import (
	"context"
	"io"
	"strings"
	"testing"
)

func TestRunRefusesFlagsThatDoNothing(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"-func", "a.F", "-json", "x.json"}, "-json go with"},
		{[]string{"-func", "a.F", "-package-timeout", "1m", "-max-memory", "1"}, "-max-memory, -package-timeout go with"},
		{[]string{"-rows"}, "give -rules"},
		{[]string{"-rows", "-bundled", "std"}, "give -rules"},
	} {
		if err := run(context.Background(), c.args, io.Discard); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want %q", c.args, err, c.want)
		}
	}
}
