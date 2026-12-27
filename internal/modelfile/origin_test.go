package modelfile

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// The sinks of a function come from where the rule that makes them is written, whoever wrote the row of the function and
// whether the rule picks the use by its label or names the function.
func TestSinkOriginIsThatOfTheRuleFile(t *testing.T) {
	row := "entries:\n- function: a.F\n  moves: none\n  used_as: [{label: sql.statement, at: arg0}]\n"
	for _, ruleFile := range []string{"bundled-rules.yaml", "r.yaml"} {
		for _, rowFile := range []string{"bundled.yaml", "m.yaml", ""} {
			for how, use := range map[string]string{"label": sqlUse, "named": "{function: a.F, at: arg0}"} {
				files := codeCase{ruleFile, oneRule(everySource, use, "")}
				switch rowFile {
				case "bundled.yaml":
					files = append(files, rowFile, head+row)
				case "m.yaml":
					files = append(files, rowFile, userHead+row)
				default:
					if how == "label" {
						continue // a label picks the uses of rows
					}
				}
				set := rowFile
				if set == "" {
					set = ruleFile
				}
				rs, err := lower(t, files, set, Options{})
				if err != nil {
					t.Fatal(err)
				}
				want := model.OriginHuman
				if ruleFile == "bundled-rules.yaml" {
					want = model.OriginBuiltin
				}
				if len(rs.Sinks) != 1 || rs.Sinks[0].Origin != want {
					t.Errorf("rule in %s, row in %q, by %s: %+v, want origin %s", ruleFile, rowFile, how, rs.Sinks, want)
				}
			}
		}
	}
}

// A label that no sink takes (store.read) is not a source that a user's file adds.
func TestSinkOriginBesideALabelWithoutAName(t *testing.T) {
	files := codeCase{
		"bundled-rules.yaml", oneRule("{any_except: [file.content, store.read]}", sqlUse, ""),
		"r.yaml", "rules:\n- extend: sql\n  add: {to_pair: {input: {value_from: {any_except: [file.content]}}}}\n",
		"bundled.yaml", head + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0}]\n",
	}
	rs, err := lower(t, files, "bundled.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rs.Sinks) != 1 || rs.Sinks[0].Origin != model.OriginBuiltin {
		t.Errorf("sinks %+v, want one of origin builtin", rs.Sinks)
	}
}

// What a user's `extend` of a bundled rule brings to a sink makes the sink the user's: a use, or a source of the pair.
func TestSinkOriginOfAnExtendedRule(t *testing.T) {
	base := oneRule("{any_except: [file.content]}", sqlUse, "")
	row := head + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0}]\n- function: a.G\n  used_as: [{label: file.path, at: arg0}]\n"
	for _, c := range []struct {
		name, add string
		want      map[string]string
	}{
		{"nothing for the sinks", "{not_reported_when_checked: [html.escaped]}", map[string]string{"a.F": model.OriginBuiltin}},
		{"a use", "{to_pair: {input: {used_as: [{label: file.path}]}}}", map[string]string{"a.F": model.OriginBuiltin, "a.G": model.OriginHuman}},
		{"a named use", "{to_pair: {input: {used_as: [{function: a.H, at: arg0}]}}}", map[string]string{"a.F": model.OriginBuiltin, "a.H": model.OriginHuman}},
		{"a source", "{to_pair: {input: {value_from: [{label: file.content}]}}}", map[string]string{"a.F": model.OriginHuman}},
		{"what is there already", "{to_pair: {input: {used_as: [{label: sql.statement}]}}}", map[string]string{"a.F": model.OriginBuiltin}},
		{"a source that is taken already", "{to_pair: {input: {value_from: [{label: http.request}]}}}", map[string]string{"a.F": model.OriginBuiltin}},
		{"a source by a pattern", "{to_pair: {input: {value_from: [{label: \"file.*\"}]}}}", map[string]string{"a.F": model.OriginHuman}},
		{"every source", "{to_pair: {input: {value_from: [{label: \"*\"}]}}}", map[string]string{"a.F": model.OriginHuman}},
		{"a pattern of what is taken", "{to_pair: {input: {value_from: [{label: \"http.*\"}]}}}", map[string]string{"a.F": model.OriginBuiltin}},
		{"exceptions that take nothing new", "{to_pair: {input: {value_from: {any_except: [file.content, http.request]}}}}", map[string]string{"a.F": model.OriginBuiltin}},
		{"the same exceptions", "{to_pair: {input: {value_from: {any_except: [file.content, file.content]}}}}", map[string]string{"a.F": model.OriginBuiltin}},
	} {
		files := codeCase{"bundled-rules.yaml", base, "r.yaml", "rules:\n- extend: sql\n  add: " + c.add + "\n", "bundled.yaml", row}
		got := map[string]string{}
		for _, file := range []string{"bundled.yaml", "bundled-rules.yaml", "r.yaml"} {
			rs, err := lower(t, files, file, Options{})
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			for _, s := range rs.Sinks {
				got[s.Symbol] = s.Origin
			}
		}
		if len(got) != len(c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
		for symbol, want := range c.want {
			if got[symbol] != want {
				t.Errorf("%s: %s is %q, want %q", c.name, symbol, got[symbol], want)
			}
		}
	}
}

// A source, sanitizer or propagator that a user's `extend` of a bundled row adds to is the user's; one that it leaves
// alone stays bundled. (A sink is of its rule file.)
func TestOriginOfWhatAnExtendAdds(t *testing.T) {
	const (
		move    = "{from: arg0, to: result0}"
		request = "{label: http.request, at: result0}"
	)
	for _, c := range []struct {
		name, row, add string
	}{
		{"a move", "function: a.F\n  moves: [" + move + "]", "{moves: [{from: arg1, to: result0}]}"},
		{"a source", "function: a.F\n  value_from: [" + request + "]", "{value_from: [{label: cli.argument, at: result0}]}"},
		{"a source at another argument", "function: a.F\n  value_from: [{label: http.request, at: arg0}]", "{value_from: [{label: http.request, at: arg1}]}"},
		{"a parameter", "function: a.F\n  value_from: [{label: http.request, as: parameter, at: arg0}]", "{value_from: [{label: http.request, as: parameter, at: arg1}]}"},
		{"a second label at one argument", "function: a.F\n  value_from: [{label: http.request, at: arg0}]", "{value_from: [{label: cli.argument, at: arg0}]}"},
		{"a second label at one parameter", "function: a.F\n  value_from: [{label: http.request, as: parameter, at: arg0}]",
			"{value_from: [{label: cli.argument, as: parameter, at: arg0}]}"},
		{"a field", "field: a.T.F\n  value_from: [{label: http.request}]", "{value_from: [{label: cli.argument}]}"},
		{"a marker", "marker: \"mustEmbed*\"\n  value_from: [{label: http.request, as: parameter, marker_call: \"x*\"}]",
			"{value_from: [{label: file.content, as: parameter, marker_call: \"x*\"}]}"},
		{"a callback", "function: a.F\n  callbacks: [{function_at: arg0, value_from: [{label: http.request, at: arg0}]}]",
			"{callbacks: [{function_at: arg0, value_from: [{label: cli.argument, at: arg0}]}]}"},
		{"a checked move", "function: a.F\n  moves: [" + move + ", {from: arg1, to: result1}]\n  adds_check: [{label: html.escaped, at: result0}]",
			"{adds_check: [{label: html.escaped, at: result1}]}"},
		{"a move under a check", "function: a.F\n  moves: [" + move + "]\n  adds_check: [{label: html.escaped, at: result0}]", "{moves: [{from: arg1, to: result0}]}"},
		{"a call", "function: a.F\n  moves: [" + move + "]", "{calls: [{function_at: arg1}]}"},
		{"a numeric move", "function: a.F\n  moves: [" + move + "]", "{numeric_moves: [{from: arg1, to: result0}]}"},
		{"shared fields", "function: a.F\n  moves: [" + move + ", {from: arg0, to: result1}]", "{shared_fields: [0, 1]}"},
		{"a second check on one move", "function: a.F\n  moves: [" + move + "]\n  adds_check: [{label: html.escaped, at: result0}]",
			"{adds_check: [{label: js.string_escaped, at: result0}]}"},
		{"a receiver", "function: a.F\n  value_from: [{label: http.request, as: parameter, at: arg0}]", "{value_from: [{label: http.request, as: parameter, at: recv}]}"},
		{"a receiver beside itself", "function: a.F\n  value_from: [{label: http.request, as: parameter, at: recv}]",
			"{value_from: [{label: cli.argument, as: parameter, at: recv}]}"},
		{"reorders", "function: a.F\n  moves: [" + move + "]", "{reorders: true}"},
		{"stored data", "function: a.F\n  moves: [" + move + "]", "{value_from: [{label: store.read, at: result0}]}"},
	} {
		key, _, _ := strings.Cut(c.row, "\n")
		_, name, _ := strings.Cut(key, ": ")
		bundled := codeCase{"bundled.yaml", head + "entries:\n- " + c.row + "\n"}
		extended := append(codeCase{"m.yaml", userHead + "entries:\n- extend: " + name + "\n  add: " + c.add + "\n"}, bundled...)
		for want, files := range map[string]codeCase{model.OriginBuiltin: bundled, model.OriginHuman: extended} {
			rs, err := lower(t, files, "bundled.yaml", Options{})
			if err != nil {
				t.Errorf("%s: %v", c.name, err)
				continue
			}
			got := map[string]bool{}
			for _, s := range rs.Sources {
				got[s.Origin] = true
			}
			for _, s := range rs.Sanitizers {
				got[s.Origin] = true
			}
			for _, p := range rs.Propagators {
				got[p.Origin] = true
			}
			if !got[want] || want == model.OriginBuiltin && len(got) != 1 {
				t.Errorf("%s: origins %v, want %s", c.name, got, want)
			}
		}
	}
}

// The new files have no key that says who wrote a row or a rule.
func TestProvenanceKeysAreRefused(t *testing.T) {
	const target = "- function: a.F\n  moves: none\n"
	for _, key := range []string{"origin: human", "decided_at: \"2026-01-01\"", "model_version: m"} {
		for _, side := range []string{"bundled", "user"} {
			modelHead, modelFile, ruleFile := head, "bundled.yaml", "bundled-rules.yaml"
			if side == "user" {
				modelHead, modelFile, ruleFile = userHead, "m.yaml", "r.yaml"
			}
			for name, c := range map[string]struct {
				file, text string
			}{
				"a function":    {modelFile, modelHead + "entries:\n- function: a.F\n  moves: none\n  " + key + "\n"},
				"a type":        {modelFile, modelHead + "entries:\n- type: a.T\n  value_from: [{label: http.request, as: parameter}]\n  " + key + "\n"},
				"a field":       {modelFile, modelHead + "entries:\n- field: a.T.F\n  value_from: none\n  " + key + "\n"},
				"a marker":      {modelFile, modelHead + "entries:\n- marker: \"mustEmbed*\"\n  value_from: [{label: http.request, as: parameter, marker_call: \"x*\"}]\n  " + key + "\n"},
				"a cancel":      {modelFile, modelHead + "entries:\n- cancel: a.F\n  " + key + "\n"},
				"an extend":     {modelFile, modelHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg0, to: result0}]}\n  " + key + "\n"},
				"a rule":        {ruleFile, oneRule(everySource, sqlUse, "  "+key+"\n")},
				"a rule extend": {ruleFile, "rules:\n- extend: sql\n  " + key + "\n  add: {not_reported_when_checked: [html.escaped]}\n"},
			} {
				files := codeCase{c.file, c.text}
				if strings.Contains(name, "extend") {
					if side == "bundled" {
						continue // `extend` is only for a user's file
					}
					files = append(files, "bundled.yaml", head+"entries:\n"+target, "bundled-rules.yaml", oneRule(everySource, sqlUse, ""))
				}
				if name == "a cancel" {
					files = append(files, "bundled.yaml", head+"entries:\n"+target)
					if side == "bundled" {
						continue // so is `cancel`
					}
				}
				_, _, err := layer(t, files, Options{})
				line := 0
				for i, l := range strings.Split(c.text, "\n") {
					if strings.TrimSpace(l) == key {
						line = i + 1
					}
				}
				es, _ := err.(Errors)
				found := false
				for _, e := range es {
					found = found || e.Code == CodeUnknownField && e.File == c.file && e.Line == line && strings.HasPrefix(e.Fix, "take it out") &&
						strings.Contains(e.Fix, "`checked`") == (side == "bundled" && c.file == modelFile)
				}
				if !found {
					t.Errorf("%s %s, %s: %v, want an error at %s:%d", side, name, key, err, c.file, line)
				}
			}
		}
	}
}

// A label that a user's file declares and a user's `extend` adds to the sources of a bundled rule makes the sink the user's.
func TestSinkOriginOfAUsersLabel(t *testing.T) {
	files := codeCase{
		"bundled-rules.yaml", oneRule("[{label: file.content}]", sqlUse, ""),
		"bundled.yaml", head + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0}]\n",
		"m.yaml", userHead + "labels: {value_from: [{name: acme/tok.x, means: x}]}\nentries:\n- function: a.G\n  value_from: [{label: acme/tok.x, at: result0}]\n",
		"r.yaml", "rules:\n- extend: sql\n  add: {to_pair: {input: {value_from: [{label: acme/tok.x}]}}}\n",
	}
	rs, err := lower(t, files, "bundled.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rs.Sinks) != 1 || rs.Sinks[0].Origin != model.OriginHuman {
		t.Errorf("sinks %+v, want one of the user's", rs.Sinks)
	}
}
