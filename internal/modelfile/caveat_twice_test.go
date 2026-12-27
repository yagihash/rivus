package modelfile

import (
	"fmt"
	"strings"
	"testing"
)

// A check written twice on one move, once with a caveat and once without, is refused in either order: merging them would
// leave out the item without in silence.
func TestCheckWithAndWithoutCaveat(t *testing.T) {
	const (
		moves  = "- function: a.F\n  moves: [{from: arg0, to: result0}, {from: arg1, to: result1}]\n"
		head   = "model: a/b\nlanguage: go\nentries:\n" + moves
		cv     = `, caveat: {when_used_as: ["html.*"], says: s, confirm: c}`
		refuse = "two checks on one move differ in only_on_values_from or in caveat"
	)
	item := func(label, at, caveat string) string {
		return fmt.Sprintf("{label: %s, at: %s%s}", label, at, caveat)
	}
	plain := item("html.escaped", "result0", "")
	warned := item("html.escaped", "result0", cv)
	list := func(items ...string) string { return "  adds_check: [" + strings.Join(items, ", ") + "]\n" }
	extend := func(items ...string) string {
		return "- extend: a.F\n  add: {adds_check: [" + strings.Join(items, ", ") + "]}\n"
	}
	lower := func(t *testing.T, model string) (string, error) {
		t.Helper()
		l, _, err := layer(t, codeCase{"m.yaml", model}, Options{})
		if err != nil {
			t.Fatal(err)
		}
		rs, err := l.RuleSet(FileID{Name: "m.yaml"})
		if err != nil {
			return "", err
		}
		var out []string
		for _, s := range rs.Sanitizers {
			for _, f := range s.Flows {
				out = append(out, fmt.Sprintf("%v %s>%s %q", s.Adds, f.From, f.To, f.ContextDependent))
			}
		}
		return strings.Join(out, "; "), nil
	}

	for name, c := range map[string]struct {
		model string
		line  int // of the second of the two
	}{
		"one row":                         {head + list(plain, warned), 4},
		"one row, reversed":               {head + list(warned, plain), 4},
		"row and extend":                  {head + list(plain) + extend(warned), 7},
		"row and extend, reversed":        {head + list(warned) + extend(plain), 7},
		"two extends":                     {head + extend(plain) + extend(warned), 8},
		"two extends, reversed":           {head + extend(warned) + extend(plain), 8},
		"another label in between":        {head + list(plain, item("js.string_escaped", "result0", cv), warned), 4},
		"a place that covers the other":   {head + list(item("html.escaped", "results", ""), warned), 4},
		"one place written in two ways":   {head + list(item("html.escaped", "result", ""), warned), 4},
		"every rule":                      {head + list(item(forEveryRule, "result0", ""), item(forEveryRule, "result0", cv)), 4},
		"none, then one, then none again": {head + list(plain, item("html.escaped", "result0", `, caveat: {when_used_as: ["html.*"], says: s, confirm: d}`), plain), 4},
	} {
		_, err := lower(t, c.model)
		want := fmt.Sprintf("m.yaml:%d:", c.line)
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), refuse) {
			t.Errorf("%s: want %s %s, got %v", name, want, refuse, err)
		}
	}

	const said = `"s (confirm: c)"`
	for name, c := range map[string]struct{ model, want string }{
		"the same twice, with":    {head + list(warned) + extend(warned), "[html_escaped] arg0>result0 " + said},
		"the same twice, without": {head + list(plain) + extend(plain), `[html_escaped] arg0>result0 ""`},
		"two places": {head + list(plain, item("html.escaped", "result1", cv)),
			`[html_escaped] arg0>result0 ""; [html_escaped] arg1>result1 ` + said},
		"two labels": {head + list(plain, item("js.string_escaped", "result0", cv)), "[html_escaped js_escaped] arg0>result0 " + said},
	} {
		if got, err := lower(t, c.model); err != nil || got != c.want {
			t.Errorf("%s: want %s, got %s, %v", name, c.want, got, err)
		}
	}
}
