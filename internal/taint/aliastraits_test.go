package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// The properties are decided by the language of the function. HasEnv, a mark of the whole program, changes Rust's alone.
func TestAliasTraitsOf(t *testing.T) {
	const goFn, dartFn, rustFn = "example.com/p.f", "package:p/p.dart#f", "p::f"
	for _, c := range []struct {
		id   string
		env  bool
		want aliasTraits
	}{
		{goFn, false, aliasTraits{copiesValues: true, copiesStructs: true, boxesValues: true, typedStores: true}},
		{goFn, true, aliasTraits{copiesValues: true, copiesStructs: true, boxesValues: true, typedStores: true}},
		{dartFn, false, aliasTraits{refVars: true, typedStores: true}},
		{dartFn, true, aliasTraits{refVars: true, typedStores: true}},
		{rustFn, false, aliasTraits{copiesValues: true, typedStores: true}},
		{rustFn, true, aliasTraits{envPointers: true, derefBodies: true}},
	} {
		e := &Engine{prog: &sg.Program{HasEnv: c.env}}
		if got := e.newState(&sg.Func{ID: c.id}).traits; got != c.want {
			t.Errorf("%s, HasEnv=%v: %+v, want %+v", c.id, c.env, got, c.want)
		}
	}
}
