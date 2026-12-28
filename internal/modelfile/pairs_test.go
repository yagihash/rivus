package modelfile

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"go.yaml.in/yaml/v4"
)

// pairSample is a small way of writing one or more keys of a function row.
type pairSample struct {
	name string
	// needs is what the row has to have beside the keys, which stays when the sample is taken out of a pair.
	needs string
	keys  string
	// refused says that no rule set can say the keys, so that the sample alone is an error; refusedWith names the
	// rules of pairRules with which it is one.
	refused     bool
	refusedWith string
}

// carried is a flow that the keys that stand beside what a function moves need. It is at places that no sample of
// `moves` is at.
const carried = "moves: [{from: arg3, to: result3}]"

func flowSample(name, flow string) pairSample {
	return pairSample{name: name, keys: "moves: [" + flow + "]"}
}

func callSample(name, call string) pairSample {
	return pairSample{name: name, keys: "calls: [" + call + "]"}
}

var pairSamples = []pairSample{
	{name: "reads_config", keys: "reads_config: true"},
	{name: "value_from", keys: "value_from: [{label: http.request.body, at: result0}]"},
	{name: "value_from.as", keys: "value_from: [{label: http.request, at: arg0, as: parameter}]"},
	{name: "value_from.already_checked", keys: "value_from: [{label: http.request.body, at: result0, already_checked: [{label: html.escaped, guaranteed_by: g}]}]"},
	{name: "value_from.store", keys: "value_from: [{label: store.read, at: result0, store: {name: db, key: {fixed: k}}}]", refused: true},
	{name: "adds_check", needs: "moves: [{from: arg0, to: result0}]", keys: "adds_check: [{label: html.escaped, at: result0}]"},
	{name: "adds_check.caveat", needs: "moves: [{from: arg0, to: result0}]",
		keys: `adds_check: [{label: html.escaped, at: result0, caveat: {when_used_as: ["html.*"], says: s, confirm: c}}]`},
	{name: "adds_check.only_on_values_from", needs: "moves: [{from: arg0, to: result0}]",
		keys: "adds_check: [{label: html.escaped, at: result0, only_on_values_from: [file.content]}]"},
	{name: "removes_check", keys: "removes_check: [{label: html.escaped, at: result0}]", refused: true},
	{name: "removes_check.caveat", refused: true,
		keys: `removes_check: [{label: html.escaped, at: result0, caveat: {when_used_as: ["html.*"], says: s, confirm: c}, only_on_values_from: [file.content]}]`},
	{name: "used_as", keys: "used_as: [{label: sql.statement, at: arg0}]"},
	{name: "used_as.only_when", refusedWith: "by function", keys: "used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: recv, types: [a.W]}]}]"},
	{name: "used_as.not_when", refusedWith: "by function", keys: "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_constant_is, of: arg1, values: [x]}]}]"},
	// a place that the rule which names the function is not about
	{name: "used_as elsewhere", keys: "used_as: [{label: sql.statement, at: arg1}]"},
	{name: "used_as.store", refusedWith: "by function", keys: "used_as: [{label: store.write, at: arg0, store: {name: db, key: {fixed: k}}}]"},
	flowSample("moves", "{from: arg0, to: result0}"),
	{name: "moves none", keys: "moves: none"},
	flowSample("moves.alias", "{from: arg0, to: result0, alias: true}"),
	flowSample("moves.keep_shape", "{from: arg0, to: result0, keep_shape: true}"),
	flowSample("moves.through_pointer", "{from: arg0, to: result0, keep_shape: true, through_pointer: true}"),
	flowSample("moves.same_shape", "{from: arg0, to: result0, same_shape: true}"),
	flowSample("moves.same_shape_if_target", "{from: arg0, to: arg1, same_shape_if_target: true}"),
	flowSample("moves.bare", "{from: arg0, to: result0, bare: true}"),
	flowSample("moves.channel", "{from: arg0, to: arg1, channel: true}"),
	flowSample("moves.error_operands", "{from: args, to: result0, error_operands: bare}"),
	flowSample("moves.approximate", "{from: arg0, to: result0, approximate: why}"),
	{name: "numeric_moves", needs: carried, keys: "numeric_moves: [{from: arg0, to: result0}]"},
	{name: "numeric_moves.approximate", needs: carried, keys: "numeric_moves: [{from: arg0, to: result0, approximate: why}]"},
	{name: "reorders", needs: carried, keys: "reorders: true"},
	{name: "shared_fields", needs: carried, keys: "shared_fields: [0, 1]"},
	{name: "callbacks", keys: "callbacks: [{function_at: arg1, value_from: [{label: cli.argument, at: arg0}]}]"},
	{name: "callbacks.value_from.already_checked", keys: "callbacks: [{function_at: arg1, value_from: [{label: cli.argument, at: arg0, already_checked: [{label: html.escaped, guaranteed_by: g}]}]}]"},
	callSample("calls.function_at", "{function_at: arg1}"),
	callSample("calls.method", "{method: write}"),
	callSample("calls.with", "{function_at: arg1, with: [arg0]}"),
	callSample("calls.params", "{function_at: arg1, params: 2}"),
	callSample("calls.return_to", "{function_at: arg1, with: [arg0], return_to: result0}"),
	callSample("calls.mode", "{function_at: arg1, mode: go}"),
	callSample("calls.checked_by", "{function_at: arg1, checked_by: cell}"),
	{name: "signature", needs: carried, keys: "signature: func(string) string", refused: true},
	{name: "rationale", needs: carried, keys: "rationale: why"},
	{name: "decision", needs: carried, keys: "decision: d1", refused: true},
}

// pairRules are the two ways a rule is about a use.
var pairRules = []struct{ name, use string }{
	{"by label", sqlUse},
	{"by function", "{function: a.F, at: arg0}"},
}

// sameAsOne lists where leaving a sample out of a pair changes nothing and that is right, or is a known bug. An empty
// rules or with stands for every one.
var sameAsOne = []struct{ rules, without, with, why string }{
	{"by function", "used_as", "", "the rule names the function at arg0 and makes the sink without the row's use"},
	{"", "value_from.already_checked", "value_from", "an item of the label without it leaves the value unchecked, so that what one says never hides what another says is a source (labelSet)"},
	{"", "callbacks.value_from.already_checked", "callbacks", "an item of the label without it leaves the value unchecked, so that what one says never hides what another says is a source (labelSet)"},
}

// pairRow is the keys of a function row as YAML values.
func pairRow(t *testing.T, fragments ...string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, f := range fragments {
		if f == "" {
			continue
		}
		var m map[string]any
		if err := yaml.Unmarshal([]byte(f), &m); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out = append(out, m)
	}
	return out
}

// join puts two values of a key in one; false where no file can write both. With oneItem, two items of a list that do
// not differ in what both say become one item that says all of it; without, they stay two items.
func join(a, b any, oneItem bool) (any, bool) {
	switch a := a.(type) {
	case map[string]any:
		b, ok := b.(map[string]any)
		if !ok {
			return nil, false
		}
		out := maps.Clone(a)
		for k, v := range b {
			if old, said := out[k]; said {
				if v, ok = join(old, v, oneItem); !ok {
					return nil, false
				}
			}
			out[k] = v
		}
		return out, true
	case []any:
		b, ok := b.([]any)
		if !ok {
			return nil, false
		}
		out := slices.Clone(a)
	items:
		for _, v := range b {
			for i, old := range out {
				if reflect.DeepEqual(old, v) {
					continue items
				}
				if oneItem {
					if both, ok := join(old, v, oneItem); ok {
						out[i] = both
						continue items
					}
				}
			}
			out = append(out, v)
		}
		return out, true
	}
	return a, reflect.DeepEqual(a, b)
}

// writeRow is the lines of the row that says all the fragments; false where no file can write them together.
func writeRow(t *testing.T, oneItem bool, fragments ...string) (string, bool) {
	t.Helper()
	var all any = map[string]any{}
	for _, m := range pairRow(t, fragments...) {
		var ok bool
		if all, ok = join(all, m, oneItem); !ok {
			return "", false
		}
	}
	m := all.(map[string]any)
	m["function"] = "a.F"
	b, err := yaml.Marshal(map[string]any{"entries": []any{m}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b), true
}

type pairResult struct {
	Rules   *model.RuleSet
	Unruled []string
}

// lowerRow is what a row makes with a rule; the error is of the loading or of the rule set.
func lowerRow(t *testing.T, use, row string) (pairResult, error) {
	t.Helper()
	l, _, err := layer(t, codeCase{"bundled-rules.yaml", oneRule(everySource, use, ""), "m.yaml", head + row}, Options{})
	if err != nil {
		return pairResult{}, err
	}
	rs, err := l.RuleSet(FileID{Name: "m.yaml"})
	if err != nil {
		return pairResult{}, err
	}
	out := pairResult{Rules: rs}
	for _, u := range l.UnruledUses() {
		out.Unruled = append(out.Unruled, u.Label+" "+u.At)
	}
	return out, nil
}

// Nothing that two samples write in one row is left out in silence: the row is refused, or each sample changes what it
// makes.
func TestRuleSetOfTwoKeys(t *testing.T) {
	listed := make([]bool, len(sameAsOne))
	type made struct {
		result pairResult
		err    error
	}
	// many pairs take a sample out to the same row
	cache := map[[2]string]made{}
	lowered := func(use, row string) (pairResult, error) {
		m, ok := cache[[2]string{use, row}]
		if !ok {
			m.result, m.err = lowerRow(t, use, row)
			cache[[2]string{use, row}] = m
		}
		return m.result, m.err
	}
	for _, rule := range pairRules {
		for _, s := range pairSamples {
			row, ok := writeRow(t, false, s.needs, s.keys)
			if !ok {
				t.Fatalf("%s: needs and keys do not go together", s.name)
			}
			// a sample that does not load alone would make every pair with it pass
			refused := s.refused || s.refusedWith == rule.name
			if _, err := lowerRow(t, rule.use, row); (err != nil) != refused {
				t.Errorf("%s: %s alone: refused %t wanted, got %v\n%s", rule.name, s.name, refused, err, row)
			}
		}
		for i, a := range pairSamples {
			for _, b := range pairSamples[i+1:] {
				done := map[string]bool{}
				for _, oneItem := range []bool{false, true} {
					row, ok := writeRow(t, oneItem, a.needs, b.needs, a.keys, b.keys)
					if !ok || done[row] {
						continue
					}
					done[row] = true
					got, err := lowered(rule.use, row)
					if err != nil {
						continue
					}
					for _, side := range []struct{ out, stays pairSample }{{a, b}, {b, a}} {
						without, ok := writeRow(t, oneItem, a.needs, b.needs, side.stays.keys)
						if !ok || without == row { // the other sample writes all of it
							continue
						}
						other, err := lowered(rule.use, without)
						if err != nil || !reflect.DeepEqual(got, other) {
							continue
						}
						found := false
						for n, l := range sameAsOne {
							if (l.rules == "" || l.rules == rule.name) && l.without == side.out.name && (l.with == "" || l.with == side.stays.name) {
								listed[n], found = true, true
							}
						}
						if !found {
							t.Errorf("%s: %s + %s: what %s writes is lost in silence:\n%s", rule.name, a.name, b.name, side.out.name, row)
						}
					}
				}
			}
		}
	}
	for n, used := range listed {
		if !used {
			t.Errorf("sameAsOne has %+v, which no pair needs", sameAsOne[n])
		}
	}
}

// Every key that the loading knows in a function row, and in the mappings under it, is written by some sample. The keys
// are asked of the loading: it names them when it refuses a key that it does not know. The keys inside a condition and
// inside a store are left out.
func TestPairSamplesWriteEveryKey(t *testing.T) {
	const unknown = "zz_unknown"
	written, known := map[string]bool{}, map[string]bool{}
	for _, s := range pairSamples {
		row, ok := writeRow(t, false, s.needs, s.keys)
		if !ok {
			t.Fatalf("%s: needs and keys do not go together", s.name)
		}
		var file struct{ Entries []any }
		if err := yaml.Unmarshal([]byte(row), &file); err != nil {
			t.Fatal(err)
		}
		// visit puts an unknown key in one mapping at a time, and reads which keys the loading has there.
		var visit func(path string, v any)
		visit = func(path string, v any) {
			switch v := v.(type) {
			case []any:
				for _, item := range v {
					visit(path, item)
				}
			case map[string]any:
				// the fields of a condition depend on its fact, and the ways to write the key of a store exclude each other:
				// neither is sampled key by key
				if strings.HasSuffix(path, "_when.") || strings.Contains(path, "store.") {
					return
				}
				for k, sub := range maps.Clone(v) {
					written[path+k] = true
					visit(path+k+".", sub)
				}
				v[unknown] = 1
				b, err := yaml.Marshal(file)
				if err != nil {
					t.Fatal(err)
				}
				delete(v, unknown)
				_, _, err = layer(t, userModel(string(b)), Options{})
				var errs Errors
				if !errors.As(err, &errs) {
					t.Fatalf("%s: got %v", s.name, err)
				}
				found := false
				for _, e := range errs {
					if list, ok := strings.CutPrefix(e.Fix, "the keys here are "); ok && strings.HasSuffix(e.What, `"`+unknown+`"`) {
						found = true
						for _, k := range strings.Split(list, ", ") {
							known[path+k] = true
						}
					}
				}
				if !found {
					t.Fatalf("%s: the loading does not say its keys at %q: %v", s.name, path, err)
				}
			}
		}
		for _, e := range file.Entries {
			visit("", e)
		}
	}
	if len(known) == 0 {
		t.Fatal("no key was asked")
	}
	for _, k := range slices.Sorted(maps.Keys(known)) {
		// function names the row itself, and match says which functions the row is about, not what it says of them:
		// TestMatchImplementations has it beside the keys
		if k != "function" && k != "match" && !written[k] {
			t.Errorf("no sample of pairSamples writes %q", k)
		}
	}
}
