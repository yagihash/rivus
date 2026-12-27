package modelfile

import (
	"strings"
	"testing"
)

// The text of a caveat without `confirm` is what `says` says, and an empty `confirm` is refused.
func TestCaveatWithoutConfirm(t *testing.T) {
	file := func(confirm string) codeCase {
		return userModel("entries:\n- function: a.F\n  moves: [{from: arg0, to: result0}]\n" +
			"  adds_check: [{label: html.escaped, at: result0, caveat: {when_used_as: [\"html.*\"], says: not in a script" + confirm + "}}]\n")
	}
	rs, err := lower(t, file(""), "m.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := rs.Sanitizers[0].Flows[0].ContextDependent; got != "not in a script" {
		t.Errorf("caveat = %q", got)
	}
	if _, _, err := layer(t, file(`, confirm: ""`), Options{}); err == nil || !strings.Contains(err.Error(), `"confirm" is empty`) {
		t.Errorf("an empty confirm: %v; want an error", err)
	}
}
