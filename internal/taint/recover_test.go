package taint

import (
	"strings"
	"testing"
)

// recover() returns the value of the panic of the function that defers it (G18 C): the flows of
// testdata/go/cases/recover are found and the shapes where recover returns nil have none (checkCase). A recover() in a
// function that can be deferred where the analysis does not see it keeps its unsupported_construct.
func TestRecoverGetsThePanicValue(t *testing.T) {
	checkCase(t, "recover")
	res, _ := runCase(t, "recover")
	noted := map[string]bool{}
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported && strings.HasPrefix(u.Detail, "recover():") {
			noted[u.Func] = true
		}
	}
	for _, fn := range []string{"example.com/cases/cases/recover.Recoverer", "example.com/cases/cases/recover.Given$1", "(example.com/cases/cases/recover.mark).rec", "(example.com/cases/cases/recover.mark2).rec"} {
		if !noted[fn] {
			t.Errorf("%s: no unsupported_construct for its recover() (have %v)", fn, noted)
		}
	}
	for fn := range noted {
		if !strings.HasSuffix(fn, "recover.Recoverer") && !strings.HasSuffix(fn, "recover.Given$1") && !strings.HasSuffix(fn, "mark).rec") && !strings.HasSuffix(fn, "mark2).rec") {
			t.Errorf("%s: an unsupported_construct for a recover() whose deferred calls are all seen", fn)
		}
	}
}
