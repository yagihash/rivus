package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A closure that puts a captured pointer into what it is passed is noted at the store (testdata/go/cases/capturedput), and
// one that puts a number, a string, an object of its own or what it is given is not.
func TestACapturedPointerPutIntoAParameterIsNoted(t *testing.T) {
	checkCase(t, "capturedput")
	// sg.Program.HasEnv is on when a Rust closure of the same program captures something: the Go functions are noted as ever
	for _, hasEnv := range []bool{false, true} {
		prog := loadIR(t, testutil.Testdata(), "./cases/capturedput/...")
		prog.sg.HasEnv = hasEnv
		rules := testutil.Rules(t)
		rules.Expand(prog.gossa, 0)
		checkCapturedPutNotes(t, hasEnv, prog.engine(prog.sites(rules), rules, DefaultOptions()).Run())
	}
}

func checkCapturedPutNotes(t *testing.T, hasEnv bool, res *Result) {
	t.Helper()
	var noted []string
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported && u.Detail == capturedPutDetail {
			noted = append(noted, strings.ReplaceAll(u.Func, "example.com/cases/cases/capturedput.", ""))
		}
	}
	slices.Sort(noted)
	want := []string{"with$1", "withAppended$1", "withAsserted$1", "withBoxed$1", "withBuilder$1", "withDefault$1",
		"withEither$1", "withElem$1", "withField$1", "withInterface$1", "withSpread$1", "withStruct$1", "withTarget$1",
		"withWider$1"}
	if hasEnv {
		// what append puts into a slice is not followed in a program with closure environments, whatever the guard says
		want = slices.DeleteFunc(want, func(f string) bool { return f == "withAppended$1" })
	}
	if !slices.Equal(noted, want) {
		t.Errorf("HasEnv=%v: notes in %v, want %v", hasEnv, noted, want)
	}
}
