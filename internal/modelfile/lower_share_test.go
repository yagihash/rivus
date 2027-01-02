package modelfile

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// made is what the rules of one file are made of, one line for each.
func made(t *testing.T, l *Layered, c codeCase, file string) []string {
	t.Helper()
	rs, err := l.RuleSet(c.id(file))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, s := range rs.Sources {
		out = append(out, fmt.Sprintf("source %s %v %v", s.Symbol, s.Out, s.Labels))
	}
	for _, s := range rs.Sinks {
		out = append(out, fmt.Sprintf("sink %s %s %v", s.Symbol, s.Category, s.Args))
	}
	for _, s := range rs.Sanitizers {
		for _, f := range s.Flows {
			out = append(out, fmt.Sprintf("checked %s %s>%s", s.Symbol, f.From, f.To))
		}
	}
	for _, p := range rs.Propagators {
		for _, f := range p.Flows {
			out = append(out, fmt.Sprintf("flow %s %s>%s", p.Symbol, f.From, f.To))
		}
	}
	slices.Sort(out)
	return out
}

const (
	sharedRules = "rules:\n- rule: sql\n  pairs: [{pair: input, value_from: [{label: file.content}], used_as: [{label: sql.statement}]}]\n"
	sharedFlow  = head + "entries:\n- function: a.F\n  moves: [{from: arg0, to: result0}]\n"
	sharedFlow2 = "model: a/c\nlanguage: go\nentries:\n- function: a.F\n  moves: [{from: arg1, to: result0}]\n"
	sharedSink  = "model: a/c\nlanguage: go\nentries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0}]\n"
	sharedFrom  = head + "entries:\n- function: a.F\n  value_from: [{label: http.request, at: arg0}]\n"
	sharedFrom2 = "model: a/c\nlanguage: go\nentries:\n- function: a.F\n  value_from: [{label: file.content, at: arg1}]\n"
)

// A function that two bundled files have: each file makes the rules of what it says, what a user's `extend` adds goes
// where the same kind of fact is, and a user's row or `cancel` takes both out.
func TestSharedRowStaysInItsFile(t *testing.T) {
	for _, shape := range []struct {
		name, a, b, extend, replace string
		// of bundled-a, bundled-b, and of the two with the extend
		plainA, plainB, extendedA, extendedB, replaced []string
	}{
		{
			name: "moves and sinks", a: sharedFlow, b: sharedSink,
			extend:    "{used_as: [{label: sql.statement, at: arg1}], moves: [{from: arg2, to: result0}]}",
			replace:   "used_as: [{label: sql.statement, at: arg3}]",
			plainA:    []string{"flow a.F arg0>result0"},
			plainB:    []string{"sink a.F sql [0]"},
			extendedA: []string{"flow a.F arg0>result0", "flow a.F arg2>result0"},
			extendedB: []string{"sink a.F sql [0 1]"},
			replaced:  []string{"sink a.F sql [3]"},
		},
		{
			name: "moves and moves", a: sharedFlow, b: sharedFlow2,
			extend:    "{moves: [{from: arg2, to: result0}]}",
			replace:   "moves: [{from: arg3, to: result0}]",
			plainA:    []string{"flow a.F arg0>result0"},
			plainB:    []string{"flow a.F arg1>result0"},
			extendedA: []string{"flow a.F arg0>result0", "flow a.F arg2>result0"},
			extendedB: []string{"flow a.F arg1>result0", "flow a.F arg2>result0"},
			replaced:  []string{"flow a.F arg3>result0"},
		},
		{
			// the check has to be on the moves of both files, else one of them passes the value on unchecked
			name: "a check on moves and moves", a: sharedFlow, b: sharedFlow2,
			extend:    "{adds_check: [{label: html.escaped, at: result0}]}",
			replace:   "moves: [{from: arg3, to: result0}]",
			plainA:    []string{"flow a.F arg0>result0"},
			plainB:    []string{"flow a.F arg1>result0"},
			extendedA: []string{"checked a.F arg0>result0"},
			extendedB: []string{"checked a.F arg1>result0"},
			replaced:  []string{"flow a.F arg3>result0"},
		},
		{
			name: "a check on the moves of one", a: sharedFlow, b: strings.Replace(sharedFlow2, "to: result0", "to: result1", 1),
			extend:    "{adds_check: [{label: html.escaped, at: result1}]}",
			replace:   "moves: [{from: arg3, to: result0}]",
			plainA:    []string{"flow a.F arg0>result0"},
			plainB:    []string{"flow a.F arg1>result1"},
			extendedA: []string{"flow a.F arg0>result0"},
			extendedB: []string{"checked a.F arg1>result1"},
			replaced:  []string{"flow a.F arg3>result0"},
		},
		{
			name: "sources and sources", a: sharedFrom, b: sharedFrom2,
			extend:    "{value_from: [{label: cli.argument, at: arg2}]}",
			replace:   "value_from: [{label: cli.argument, at: arg3}]",
			plainA:    []string{"source a.F [0] [user_input]"},
			plainB:    []string{"source a.F [1] [file_content]"},
			extendedA: []string{"source a.F [0 2] [user_input]"},
			extendedB: []string{"source a.F [1] [file_content]", "source a.F [2] [user_input]"},
			replaced:  []string{"source a.F [3] [user_input]"},
		},
	} {
		files := codeCase{"bundled-rules.yaml", sharedRules, "bundled-a.yaml", shape.a, "bundled-b.yaml", shape.b}
		for _, over := range []struct {
			name, user   string
			a, b, byUser []string
		}{
			{name: "nothing", a: shape.plainA, b: shape.plainB},
			{name: "extend", user: "- extend: a.F\n  add: " + shape.extend + "\n", a: shape.extendedA, b: shape.extendedB},
			{name: "a user's row", user: "- function: a.F\n  " + shape.replace + "\n", byUser: shape.replaced},
			{name: "cancel", user: "- cancel: a.F\n"},
		} {
			t.Run(shape.name+", "+over.name, func(t *testing.T) {
				c := files
				if over.user != "" {
					c = append(slices.Clone(files), "m.yaml", userHead+"entries:\n"+over.user)
				}
				l := layered(t, c, Options{})
				check := func(file string, want []string) {
					t.Helper()
					if got := made(t, l, c, file); !slices.Equal(got, want) {
						t.Errorf("%s: got %q, want %q", file, got, want)
					}
				}
				check("bundled-a.yaml", over.a)
				check("bundled-b.yaml", over.b)
				if over.user != "" {
					check("m.yaml", over.byUser)
				}
			})
		}
	}
}

// What a flag leaves out takes its own rows along and no other, and what an `extend` adds stays with the file that is left.
func TestSharedRowOfAnExcludedFile(t *testing.T) {
	c := codeCase{"bundled-rules.yaml", sharedRules, "bundled-a.yaml", sharedFlow, "bundled-b.yaml", sharedSink,
		"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg2, to: result0}]}\n"}
	l := layered(t, c, Options{Excluded: []FileID{{"bundled-a.yaml", true}}})
	want := []string{"flow a.F arg2>result0", "sink a.F sql [0]"}
	if got := made(t, l, c, "bundled-b.yaml"); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The sinks that rules name by the function are made once: by the file that has a use of its own, or else the first.
func TestSharedRowNamedByARule(t *testing.T) {
	named := "rules:\n- rule: sql\n  pairs: [{pair: input, value_from: [{label: file.content}], used_as: [{function: a.F, at: arg1}]}]\n"
	for _, tc := range []struct {
		name, b  string
		a, wantB []string
	}{
		{"moves and moves", sharedFlow2, []string{"flow a.F arg0>result0", "sink a.F sql [1]"}, []string{"flow a.F arg1>result0"}},
		{"moves and sinks", "model: a/c\nlanguage: go\nentries:\n- function: a.F\n  used_as: [{label: file.path, at: arg0}]\n",
			[]string{"flow a.F arg0>result0"}, []string{"sink a.F sql [1]"}},
	} {
		c := codeCase{"bundled-rules.yaml", named, "bundled-a.yaml", sharedFlow, "bundled-b.yaml", tc.b}
		l := layered(t, c, Options{})
		for file, want := range map[string][]string{"bundled-a.yaml": tc.a, "bundled-b.yaml": tc.wantB} {
			if got := made(t, l, c, file); !slices.Equal(got, want) {
				t.Errorf("%s, %s: got %q, want %q", tc.name, file, got, want)
			}
		}
	}
}

// A check that reaches no move of any file is refused, as on a row of one file, and not dropped.
func TestSharedRowCheckThatReachesNothing(t *testing.T) {
	c := codeCase{"bundled-a.yaml", sharedFlow, "bundled-b.yaml", sharedFlow2,
		"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {adds_check: [{label: html.escaped, at: result1}]}\n"}
	_, err := layered(t, c, Options{}).RuleSet(c.id("bundled-a.yaml"))
	if err == nil || !strings.Contains(err.Error(), "no move of the row writes to result1") {
		t.Errorf("error = %v", err)
	}
}

// A check cannot be put on a numeric flow, also where the flow is in another file than the move that the check covers.
func TestSharedRowCheckOnNumericMoveOfAnotherFile(t *testing.T) {
	numeric := strings.Replace(sharedFlow2, "to: result0}]", "to: result1}]\n  numeric_moves: [{from: arg1, to: result0}]", 1)
	c := codeCase{"bundled-a.yaml", sharedFlow, "bundled-b.yaml", numeric,
		"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {adds_check: [{label: html.escaped, at: result0}]}\n"}
	_, err := layered(t, c, Options{}).RuleSet(c.id("bundled-b.yaml"))
	if err == nil || !strings.Contains(err.Error(), "cannot be put on a numeric flow") {
		t.Errorf("error = %v", err)
	}
}

// What the files of a shared function cannot say together is refused as what one file says is: the analysis takes the
// sinks of a call together, and the moves and checks of a function, whatever file they come from.
func TestSharedRowIsRefusedAsAWhole(t *testing.T) {
	rules := sharedRules + "- rule: other\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: file.path}]}]\n"
	const a, b = head, "model: a/c\nlanguage: go\n"
	row := func(model, effects string) string { return model + "entries:\n- function: a.F\n  " + effects + "\n" }
	for _, tc := range []struct{ name, a, b, user, want string }{
		{name: "sources of two rules at one place", want: "take different sources at the same places",
			a: row(a, "used_as: [{label: sql.statement, at: arg0}]"), b: row(b, "used_as: [{label: file.path, at: arg0}]")},
		{name: "a user's rule at the place of the other file", want: "take different sources at the same places",
			a: row(a, "used_as: [{label: sql.statement, at: arg1}]"), b: row(b, "used_as: [{label: file.path, at: arg0}]"),
			user: "rules:\n- rule: mine\n  pairs: [{pair: input, value_from: [{label: file.content}], used_as: [{function: a.F, at: arg0}]}]\n"},
		{name: "a type condition in one file", want: "different argument_type_is conditions",
			a: row(a, "used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: arg0, types: [string]}]}]"),
			b: row(b, "used_as: [{label: sql.statement, at: arg1}]")},
		{name: "a check and a numeric move", want: "cannot be put on a numeric flow",
			a: row(a, "moves: [{from: arg0, to: result0}]\n  adds_check: [{label: html.escaped, at: result0}]"),
			b: row(b, "moves: [{from: arg1, to: result1}]\n  numeric_moves: [{from: arg1, to: result0}]")},
		{name: "a result and an argument", want: "cannot give values both at a result and at an argument",
			a: row(a, "value_from: [{label: http.request, at: result0}]"), b: row(b, "value_from: [{label: http.request, at: arg0}]")},
	} {
		c := codeCase{"bundled-rules.yaml", rules, "bundled-a.yaml", tc.a, "bundled-b.yaml", tc.b}
		if tc.user != "" {
			c = append(c, "r.yaml", tc.user)
		}
		l := layered(t, c, Options{})
		for _, file := range []string{"bundled-a.yaml", "bundled-b.yaml"} {
			if _, err := l.RuleSet(c.id(file)); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("%s, %s: error = %v, want %q", tc.name, file, err, tc.want)
			}
		}
	}
}
