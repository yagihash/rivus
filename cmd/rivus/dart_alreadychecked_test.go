package main

import (
	"slices"
	"strings"
	"testing"
)

// A source with already_checked gives what the source and then the function that adds the check give: the rule that
// names the check has nothing, the other has its finding, and a value that is not checked keeps the finding
// (testdata/dart/cases/alreadychecked).
func TestDartAlreadyChecked(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "alreadychecked")
	var got []string
	for _, f := range fx.analyze(t, nil).Findings {
		got = append(got, f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]+" "+f.Category)
	}
	slices.Sort(got)
	got = slices.Compact(got)
	want := []string{"joinedUnchecked safe", "variableUnchecked safe"}
	for _, place := range []string{"result", "field", "parameter"} {
		want = append(want, place+"Direct out", place+"Passed out")
	}
	want = append(want, "callbackDirectBody out", "callbackPassedBody out")
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("findings:\n got %q\nwant %q", got, want)
	}
}
