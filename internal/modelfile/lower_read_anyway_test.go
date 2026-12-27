package modelfile

import (
	"strings"
	"testing"
)

// `read_anyway` makes the moves of a row stand for the function only where its body is not read, whether it names the
// function or its type. A user's row takes the place of the bundled one, so only a user's `read_anyway` is about it.
func TestReadAnywayLeavesTheMovesToTheBody(t *testing.T) {
	const moves = "entries:\n- function: (*a.T).M\n  moves: [{from: arg0, to: result0}]\n- function: (*a.U).M\n  moves: [{from: arg0, to: result0}]\n"
	named := func(target string) string { return "bodies: {read_anyway: [" + target + "]}\n" }
	userReads := func(target string) []string {
		return []string{"m.yaml", "model: c/d\nlanguage: go\n" + named(target) + "entries: []\n"}
	}
	for _, c := range []struct {
		name  string
		files codeCase
		file  string
		o     Options
		want  []string // the functions whose row is left to the body
	}{
		{"nothing named", bundledModel(moves), "bundled.yaml", Options{}, nil},
		{"a function", bundledModel(named("{function: (*a.T).M}") + moves), "bundled.yaml", Options{}, []string{"(*a.T).M"}},
		{"a type", bundledModel(named("{type: a.T}") + moves), "bundled.yaml", Options{}, []string{"(*a.T).M"}},
		{"under the flag that reads declared bodies", bundledModel(named("{type: a.T}") + moves), "bundled.yaml",
			Options{ReadDeclaredBodies: true}, []string{"(*a.T).M"}},
		{"a user's row and a user's setting", userModel(named("{function: (*a.T).M}") + moves), "m.yaml", Options{}, []string{"(*a.T).M"}},
		{"a bundled row and a user's setting", append(codeCase{"bundled.yaml", head + moves}, userReads("{type: a.U}")...),
			"bundled.yaml", Options{}, []string{"(*a.U).M"}},
		{"a user's row and a bundled setting", codeCase{"bundled.yaml", head + named("{function: (*a.T).M}") + "entries: []\n",
			"m.yaml", "model: c/d\nlanguage: go\n" + moves}, "m.yaml", Options{}, nil},
		{"a user's row, a bundled setting of the function and a user's of the type", codeCase{
			"bundled.yaml", head + named("{function: (*a.T).M}") + "entries: []\n",
			"m.yaml", "model: c/d\nlanguage: go\n" + named("{type: a.T}") + moves}, "m.yaml", Options{}, []string{"(*a.T).M"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			rs, err := lower(t, c.files, c.file, c.o)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, p := range rs.Propagators {
				if p.FlowsUnlessBody {
					got = append(got, p.Symbol)
				}
			}
			if strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Errorf("flows_unless_body on %v, want %v", got, c.want)
			}
		})
	}
}

// What would be applied to a body that is read cannot stand beside `read_anyway`: the error names its line.
func TestReadAnywayRefusesWhatABodyDoesNotTake(t *testing.T) {
	const flow = "moves: [{from: arg0, to: result0}]\n"
	for name, keys := range map[string]string{
		"a check":         flow + "  adds_check: [{label: html.escaped, at: result0}]\n",
		"nothing moves":   "moves: none\n",
		"a numeric move":  flow + "  numeric_moves: [{from: arg0, to: result0}]\n",
		"reorders":        flow + "  reorders: true\n",
		"the store":       flow + "  value_from: [{label: store.read, at: result0}]\n",
		"a function call": flow + "  calls: [{function_at: arg0}]\n",
	} {
		for _, target := range []string{"{function: (*a.T).M}", "{type: a.T}"} {
			t.Run(name+" "+target, func(t *testing.T) {
				files := bundledModel("bodies:\n  read_anyway: [" + target + "]\nentries:\n- function: (*a.T).M\n  " + keys)
				rs, err := lower(t, files, "bundled.yaml", Options{})
				if rs != nil || err == nil || !strings.HasPrefix(err.Error(), "bundled.yaml:4: E-no-current-form: bodies.read_anyway: ") {
					t.Errorf("RuleSet = %v, %v; want an error of line 4", rs, err)
				}
				if err != nil && strings.Contains(err.Error(), "flows_unless_body") {
					t.Errorf("the error names a key that no file has: %v", err)
				}
			})
		}
	}
}
