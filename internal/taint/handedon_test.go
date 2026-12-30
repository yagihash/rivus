package taint

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// A write through what is returned or repackaged of another constructor's result reaches what the caller put in
// (testdata/go/cases/handedon). Where the field is given another object before the return, the finding is false and says so.
func TestWriteThroughWhatAConstructorHandedOn(t *testing.T) {
	checkCase(t, "handedon")
	res, _ := runCase(t, "handedon")
	n := 0
	for _, f := range res.Findings {
		if f.Sink.Func != "example.com/cases/cases/handedon.ofReplaced" {
			continue
		}
		n++
		if !slices.ContainsFunc(f.Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindPointerAlias }) {
			t.Errorf("ofReplaced: the false finding has no pointer_alias note")
		}
	}
	if n != 1 {
		t.Errorf("ofReplaced: %d findings, want 1", n)
	}
	// a method's result that is followed has no alias_unfollowed note; what it stores itself keeps the note
	noted := map[string]bool{}
	for _, u := range res.Uncertainties {
		if strings.HasPrefix(u.Detail, "alias_unfollowed:") {
			noted[strings.TrimPrefix(u.Func, "example.com/cases/cases/handedon.")] = true
		}
	}
	if want := map[string]bool{"mixedStored": true}; !maps.Equal(noted, want) {
		t.Errorf("alias_unfollowed in %v, want %v", noted, want)
	}
}
