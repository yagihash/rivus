package model

import (
	"strings"
	"testing"
)

// `recv[argM]` is the part of the receiver that argM picks, and no alias starts from it.
func TestParseKeyedReceiver(t *testing.T) {
	want := Selector{Kind: SelRecv, Cell: "[]", KeyArg: 1}
	for name, parse := range map[string]func(string) (Selector, error){"source": ParseSource, "dest": ParseDest} {
		got, err := parse("recv[arg0]")
		if err != nil || got != want {
			t.Errorf("%s: recv[arg0] = %+v, %v; want %+v", name, got, err, want)
		}
		for _, bad := range []string{"recv[recv]", "recv[args]", "recv[result]", "recv[arg]", "recv[arg0].value"} {
			if got, err := parse(bad); err == nil {
				t.Errorf("%s: %q was taken as %+v", name, bad, got)
			}
		}
	}
	alias := RuleSet{Propagators: []Propagator{{Symbol: "a.B", Flows: []Flow{{From: "recv[arg0]", To: "result", Alias: true}}}}}
	if _, err := Build(alias, "alias", false); err == nil || !strings.Contains(err.Error(), why(RefusedAliasFromReceiverPart)) {
		t.Errorf("alias of recv[arg0]: %v", err)
	}
}

// `argN[argM]` names the cell of the key that argM is (Selector.KeyArg); a destination takes it too, and a form that is no
// cell of a map is refused.
func TestParseKeyedCell(t *testing.T) {
	want := Selector{Kind: SelArg, Index: 0, Cell: "[]", KeyArg: 2}
	for name, parse := range map[string]func(string) (Selector, error){"source": ParseSource, "dest": ParseDest} {
		got, err := parse("arg0[arg1]")
		if err != nil || got != want {
			t.Errorf("%s: arg0[arg1] = %+v, %v; want %+v", name, got, err, want)
		}
		for _, bad := range []string{"args[arg1]", "result[arg1]", "arg0[args]", "arg0[result]", "arg0[arg]"} {
			if got, err := parse(bad); err == nil {
				t.Errorf("%s: %q was taken as %+v", name, bad, got)
			}
		}
	}
}
