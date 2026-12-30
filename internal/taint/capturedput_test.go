package taint

import (
	"slices"
	"strings"
	"testing"
)

// A closure that puts a captured pointer into what it is passed is noted at the store (testdata/go/cases/capturedput), and
// one that puts a number, a string, an object of its own or what it is given is not.
func TestACapturedPointerPutIntoAParameterIsNoted(t *testing.T) {
	checkCase(t, "capturedput")
	res, _ := runCase(t, "capturedput")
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
	if !slices.Equal(noted, want) {
		t.Errorf("notes in %v, want %v", noted, want)
	}
}
