package taint

import "testing"

// Two summaries that differ only in the kind of an entry that nothing applies are different summaries: the callers of one that
// changed are analyzed again.
func TestSignatureTellsUnfollowedKinds(t *testing.T) {
	sig := func(kind string) string {
		return (&Summary{Unfollowed: []AliasOut{{Kind: kind, Param: 1}}}).signature()
	}
	if sig(OutResult) == sig(aliasCopy) {
		t.Errorf("the entries of kind %q and %q have one signature", OutResult, aliasCopy)
	}
}
