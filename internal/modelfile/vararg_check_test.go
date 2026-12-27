package modelfile

import (
	"slices"
	"strings"
	"testing"
)

// A check on one variadic argument is on the moves to it and to `varargs`, and a check on `varargs` is on every one.
func TestCheckOnAVariadicArgument(t *testing.T) {
	positions := []string{"vararg0", "vararg1", "varargs"}
	for _, at := range positions {
		for _, to := range positions {
			reaches := at == to || at == "varargs" || to == "varargs"
			row := head + "entries:\n- function: a.F\n  moves: [{from: arg0, to: " + to + "}]\n"
			check := "  adds_check: [{label: html.escaped, at: " + at + "}]\n"
			t.Run("adds_check at "+at+", move to "+to, func(t *testing.T) {
				rs, err := lower(t, codeCase{"m.yaml", row + check}, "m.yaml", Options{})
				if !reaches {
					if err == nil || !strings.Contains(err.Error(), "no move of the row writes to "+at) {
						t.Errorf("got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if len(rs.Sanitizers) != 1 || len(rs.Propagators) != 0 {
					t.Errorf("sanitizers = %+v, propagators = %+v", rs.Sanitizers, rs.Propagators)
				}
			})
			t.Run("numeric_moves to "+to+", check at "+at, func(t *testing.T) {
				// the move to result is the one that no check covers, which a numeric move needs beside it
				file := head + "entries:\n- function: a.F\n  moves: [{from: arg0, to: result}, {from: arg0, to: " + at + "}]\n" +
					check + "  numeric_moves: [{from: arg1, to: " + to + "}]\n"
				rs, err := lower(t, codeCase{"m.yaml", file}, "m.yaml", Options{})
				if reaches {
					if err == nil || !strings.Contains(err.Error(), "cannot be put on a numeric flow") {
						t.Errorf("got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if len(rs.Propagators) != 1 || len(rs.Propagators[0].NumericFlows) != 1 || rs.Propagators[0].NumericFlows[0].To != to {
					t.Errorf("propagators = %+v", rs.Propagators)
				}
			})
		}
	}
	// of two moves, the check is on the one to its element, and the other one keeps what it carries
	rs, err := lower(t, codeCase{"m.yaml", head + "entries:\n- function: a.F\n  moves: [{from: arg0, to: vararg0}, {from: arg0, to: vararg1}]\n" +
		"  adds_check: [{label: html.escaped, at: vararg1}]\n"}, "m.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	to := func(san bool) (out []string) {
		if san {
			for _, s := range rs.Sanitizers {
				for _, f := range s.Flows {
					out = append(out, f.To)
				}
			}
			return out
		}
		for _, p := range rs.Propagators {
			for _, f := range p.Flows {
				out = append(out, f.To)
			}
		}
		return out
	}
	if got := to(true); !slices.Equal(got, []string{"vararg1"}) {
		t.Errorf("checked moves go to %v", got)
	}
	if got := to(false); !slices.Equal(got, []string{"vararg0"}) {
		t.Errorf("plain moves go to %v", got)
	}
}
