package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// The properties are decided by the language of the function and by HasEnv, which is a mark of the whole program.
func TestAliasTraitsOf(t *testing.T) {
	const goFn, dartFn, rustFn = "example.com/p.f", "package:p/p.dart#f", "p::f"
	for _, c := range []struct {
		id   string
		env  bool
		want aliasTraits
	}{
		{goFn, false, aliasTraits{copiesValues: true, copiesStructs: true, boxesValues: true, typedStores: true}},
		{goFn, true, aliasTraits{envPointers: true, boxesValues: true, derefBodies: true}},
		{dartFn, false, aliasTraits{refVars: true, typedStores: true}},
		{dartFn, true, aliasTraits{refVars: true, derefBodies: true}},
		{rustFn, false, aliasTraits{copiesValues: true, typedStores: true}},
		{rustFn, true, aliasTraits{envPointers: true, derefBodies: true}},
	} {
		e := &Engine{prog: &sg.Program{HasEnv: c.env}}
		if got := e.newState(&sg.Func{ID: c.id}).traits; got != c.want {
			t.Errorf("%s, HasEnv=%v: %+v, want %+v", c.id, c.env, got, c.want)
		}
	}
}
