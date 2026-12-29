package taint

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A write that is made through the object that a method made is not followed to what the method was passed, and the call says so
// where what was passed is read afterwards (testdata/go/cases/methodalias).
func TestMethodAliasNote(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/methodalias/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	res := prog.engine(prog.sites(rules), rules, DefaultOptions()).Run()
	var got []string
	for _, u := range res.Uncertainties {
		if u.Kind == KindDepthLimit && strings.HasPrefix(u.Detail, "alias_unfollowed:") {
			got = append(got, strings.TrimPrefix(u.Func, "example.com/cases/cases/methodalias."))
		}
	}
	slices.Sort(got)
	want := []string{"NoteConverted", "NoteDirect", "NoteGlobal", "NoteInMethod", "NoteLoop", "NoteMany", "NoteMap", "NotePanic",
		"NotePassedOn", "NoteReceiver"}
	for _, u := range res.Uncertainties {
		if strings.HasPrefix(u.Detail, "alias_limit:") {
			t.Errorf("a limit on aliases that no caller is given: %s", u.Detail)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("alias_unfollowed notes in %v, want %v", got, want)
	}
}
