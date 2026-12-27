package modelfile

import (
	"slices"
	"strings"
	"testing"
)

// A check on one variadic argument is on the moves to it, and is only a part of what moves to `varargs`: put there, it
// would hide what is written to every other one. A check on `varargs` is on every one.
func TestCheckOnAVariadicArgument(t *testing.T) {
	const (
		covers = iota
		part
		none
		refused
	)
	positions := []string{"vararg0", "vararg1", "varargs"}
	outcomes := map[string][]int{ // of the check at, by the move to, in the order of positions
		"vararg0":   {covers, none, part},
		"vararg1":   {none, covers, part},
		"varargs":   {covers, covers, covers},
		"vararg0.X": {refused, refused, refused}, // no field of one can be written
	}
	for _, at := range []string{"vararg0", "vararg1", "varargs", "vararg0.X"} {
		for i, to := range positions {
			outcome := outcomes[at][i]
			row := head + "entries:\n- function: a.F\n  moves: [{from: arg0, to: " + to + "}]\n"
			check := "  adds_check: [{label: html.escaped, at: " + at + "}]\n"
			t.Run("adds_check at "+at+", move to "+to, func(t *testing.T) {
				if outcome == refused {
					if got := loadText(t, codeCase{"m.yaml", row + check}); !strings.Contains(got, "selecting a field here") {
						t.Errorf("got %q", got)
					}
					return
				}
				rs, err := lower(t, codeCase{"m.yaml", row + check}, "m.yaml", Options{})
				want := map[int]string{
					part: "m.yaml:4: ", // the line of the row
					none: "no move of the row writes to " + at,
				}[outcome]
				if outcome != covers {
					if err == nil || !strings.Contains(err.Error(), want) {
						t.Errorf("got %v", err)
					}
					if outcome == part && err != nil && !strings.Contains(err.Error(), at+" is only a part of what moves to "+to) {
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
			if at == "vararg0.X" {
				continue // a numeric move is refused for a part as for the whole, which the others show
			}
			t.Run("numeric_moves to "+to+", check at "+at, func(t *testing.T) {
				// the move to result is the one that no check covers, which a numeric move needs beside it
				file := head + "entries:\n- function: a.F\n  moves: [{from: arg0, to: result}, {from: arg0, to: " + at + "}]\n" +
					check + "  numeric_moves: [{from: arg1, to: " + to + "}]\n"
				rs, err := lower(t, codeCase{"m.yaml", file}, "m.yaml", Options{})
				reaches := at == to || at == "varargs" || to == "varargs"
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
	// a move to every one beside the move to the checked one is still only checked in part, and so is the move of a row
	// that an `extend` adds the check alone to
	both := head + "entries:\n- function: a.F\n  moves: [{from: arg0, to: vararg0}, {from: arg0, to: varargs}]\n" +
		"  adds_check: [{label: html.escaped, at: vararg0}]\n"
	row := userHead + "entries:\n- function: a.F\n  moves: [{from: arg0, to: varargs}]\n"
	extend := userHead + "entries:\n- extend: a.F\n  add: {adds_check: [{label: html.escaped, at: vararg0}]}\n"
	for name, c := range map[string]struct {
		files codeCase
		at    string // the file and line of the row with the check
	}{
		"both moves": {codeCase{"m.yaml", both}, "m.yaml:4: "},
		"extend":     {codeCase{"m.yaml", row, "n.yaml", extend}, "n.yaml:4: "},
	} {
		_, err := lower(t, c.files, "m.yaml", Options{})
		if err == nil || !strings.Contains(err.Error(), c.at) || !strings.Contains(err.Error(), "vararg0 is only a part of what moves to varargs") {
			t.Errorf("%s: got %v", name, err)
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
