package model

import "testing"

// `argN[argM]` names the cell of the key that argM is (Selector.KeyArg); a destination takes it too, and a form that is no
// cell of a map is refused.
func TestParseKeyedCell(t *testing.T) {
	want := Selector{Kind: SelArg, Index: 0, Cell: "[]", KeyArg: 2}
	for name, parse := range map[string]func(string) (Selector, error){"source": ParseSource, "dest": ParseDest} {
		got, err := parse("arg0[arg1]")
		if err != nil || got != want {
			t.Errorf("%s: arg0[arg1] = %+v, %v; want %+v", name, got, err, want)
		}
		for _, bad := range []string{"args[arg1]", "result[arg1]", "arg0[args]", "arg0[result]", "arg0[arg]", "recv[arg1]"} {
			if got, err := parse(bad); err == nil {
				t.Errorf("%s: %q was taken as %+v", name, bad, got)
			}
		}
	}
}
