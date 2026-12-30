package modelfile

import (
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// The sentences that refuse a runs row, a role row and a shared_fields. The reader refuses an unknown kind or role before
// these checks see it, so those two are pinned here only.
func TestRefusedFactSentences(t *testing.T) {
	runs := func(r model.RunsRow) error { return model.ValidateRuns(r, "row") }
	role := func(r model.RoleRow) error { return model.ValidateRole(r, "row") }
	shared := func(f ...int) error { return model.ValidateSharedFields(f, "row") }
	x := []string{"x"}
	for _, c := range []struct {
		name string
		err  error
		want string
	}{
		{"unknown kind", runs(model.RunsRow{Runs: "bogus"}), `runs is "bogus" (want receiver, operands, chain, methods, type_impl, converts_error, held_closures or given_closures)`},
		{"trait", runs(model.RunsRow{Runs: model.RunsReceiver, Trait: "T"}), "runs: receiver takes no trait or method"},
		{"receiver with at", runs(model.RunsRow{Runs: model.RunsReceiver, At: "arg0"}), "runs: receiver takes no at, format or methods"},
		{"rust kind with at", runs(model.RunsRow{Runs: model.RunsTypeImpl, At: "arg0"}), "runs: type_impl takes no at or format"},
		{"no trait", runs(model.RunsRow{Runs: model.RunsConvertsError}), "runs: converts_error needs trait and method"},
		{"type_impl with methods", runs(model.RunsRow{Runs: model.RunsTypeImpl, Trait: "T", Method: "m", Methods: x}), "runs: type_impl takes no methods"},
		{"rust kind without methods", runs(model.RunsRow{Runs: model.RunsHeldClosures}), "runs: held_closures needs methods"},
		{"no at", runs(model.RunsRow{Runs: model.RunsOperands}), `at is "" (want argN)`},
		{"negative at", runs(model.RunsRow{Runs: model.RunsChain, At: "arg-1"}), `at is "arg-1" (want argN)`},
		{"format", runs(model.RunsRow{Runs: model.RunsOperands, At: "arg0", Format: "argx"}), `format is "argx" (want argN)`},
		{"operands with methods", runs(model.RunsRow{Runs: model.RunsOperands, At: "arg0", Methods: x}), "runs: operands takes no methods (the verbs say which)"},
		{"format of chain", runs(model.RunsRow{Runs: model.RunsChain, At: "arg0", Format: "arg1"}), "runs: chain takes no format"},
		{"no methods", runs(model.RunsRow{Runs: model.RunsMethods, At: "arg0"}), "runs: methods needs methods"},
		{"unknown role", role(model.RoleRow{Role: "x"}), `role is "x" (want controller_new, controller_add, stream_listen, subscription_pause or subscription_replace)`},
		{"no sync_arg", role(model.RoleRow{Role: model.RoleControllerNew}), "role: controller_new needs sync_arg"},
		{"sync_arg", role(model.RoleRow{Role: model.RoleStreamListen, SyncArg: "s"}), "role: stream_listen takes no sync_arg or order_args"},
		{"one shared field", shared(0), "shared_fields names the fields that are one memory: it needs two or more"},
		{"repeated shared field", shared(1, 1), "shared_fields has 1: a field is a number from 0, named once"},
		{"negative shared field", shared(0, -2), "shared_fields has -2: a field is a number from 0, named once"},
	} {
		if got := factSentence(c.err); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func factSentence(err error) string {
	if err == nil {
		return ""
	}
	return rowPlace.ReplaceAllString(err.Error(), "")
}
