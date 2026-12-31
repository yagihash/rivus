package taint

import (
	"maps"
	"testing"
)

// A pointer that was put into a struct or an array held by value is followed through its copies, the calls that take it by
// value and the constructors that hand it back by value. The sinks with no mark read another object or another field.
func TestWriteThroughAPointerInAStructValue(t *testing.T) {
	checkCase(t, "structcopy")
}

// A method says no alias of what it hands back (constructorAliases), of a copy of a struct too: a write through a pointer in
// the copy that the caller reads in the original has a note. A write to a field of the copy of its own has none.
func TestMethodThatCopiesAStructIsNoted(t *testing.T) {
	res, _ := runCase(t, "structclone")
	noted := map[int]bool{}
	for _, u := range res.Uncertainties {
		if u.Kind == KindDepthLimit && u.Detail == unfollowedDetail {
			noted[u.Position.Line] = true
		}
	}
	exp := readExpectations(t, "cases/structclone")
	want := map[int]bool{}
	for _, l := range exp.sinks["note"] {
		want[l.n] = true
	}
	if len(want) == 0 || !maps.Equal(noted, want) {
		t.Errorf("%s notes at the lines %v, want %v", unfollowedDetail[:len("alias_unfollowed")], noted, want)
	}
}

// The result of a setter that takes a struct and returns its receiver is the receiver: what the summary says of the fields of
// an argument is not read as a result of the call.
func TestSetterOfAStructReturnsItsReceiver(t *testing.T) {
	checkCase(t, "structbuilder")
	res, _ := runCase(t, "structbuilder")
	for _, f := range res.Findings {
		for _, u := range f.Uncertainties {
			if u.Kind == KindPointerAlias {
				t.Errorf("a %s note on the finding into line %d, want none", u.Kind, f.Sink.Position.Line)
			}
		}
	}
}
