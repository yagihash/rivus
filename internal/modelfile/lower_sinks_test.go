package modelfile

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// everySource picks every source that the analysis has.
const everySource = "{any_except: [store.read]}"

// oneRule is a rule file of one rule with one pair.
func oneRule(from, to, rest string) string {
	return "rules:\n- rule: sql\n  pairs: [{pair: input, value_from: " + from + ", used_as: [" + to + "]}]\n" + rest
}

func ruled(rule, entry string) codeCase {
	return codeCase{"bundled-rules.yaml", rule, "m.yaml", head + "entries:\n- function: a.F\n  " + entry}
}

const sqlUse = "{label: sql.statement}"

func TestRuleSetOfAUse(t *testing.T) {
	const http = "{label: http.request.body}, {label: http.request}"
	allInput := "{any_except: [file.content]}"
	for _, c := range []struct {
		name  string
		files codeCase
		want  []model.Sink
	}{
		{"one argument", ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: arg1}]\n"),
			[]model.Sink{{Symbol: "a.F", Args: []int{1}, Category: "sql"}}},
		{"every argument", ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: arg1}, {label: sql.statement, at: args}]\n"),
			[]model.Sink{{Symbol: "a.F", Category: "sql"}}},
		// no position would be every argument (model.NoArgs)
		{"the receiver alone", ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: recv}]\n"),
			[]model.Sink{{Symbol: "a.F", Recv: true, Args: model.NoArgs(), Category: "sql"}}},
		{"the receiver and an argument", ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: recv}, {label: sql.statement, at: arg0}]\n"),
			[]model.Sink{{Symbol: "a.F", Recv: true, Args: []int{0}, Category: "sql"}}},
		{"the receiver and every argument", ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: recv}, {label: sql.statement, at: args}]\n"),
			[]model.Sink{{Symbol: "a.F", Recv: true, Category: "sql"}}},
		{"the receiver and a variadic argument", ruled(oneRule(everySource, sqlUse, ""), "used_as: [{label: sql.statement, at: recv}, {label: sql.statement, at: vararg0}]\n"),
			[]model.Sink{{Symbol: "a.F", Recv: true, Varargs: model.VarargSet{Index: []int{0}}, Category: "sql"}}},
		{"two arguments, a prefix", ruled(oneRule(everySource, "{label: sql.*}", ""), "used_as: [{label: sql.statement, at: arg2}, {label: sql.bind_value, at: arg0}]\n"),
			[]model.Sink{{Symbol: "a.F", Args: []int{0, 2}, Category: "sql"}}},
		{"some sources", ruled(oneRule(allInput, sqlUse, ""), "used_as: [{label: sql.statement, at: arg0}]\n"),
			[]model.Sink{{Symbol: "a.F", Args: []int{0}, Category: "sql", Accepts: []string{"user_input"}}}},
		{"two rules at one argument", ruled(oneRule(everySource, sqlUse, "- rule: other\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: sql.*}]}]\n"),
			"used_as: [{label: sql.statement, at: arg0}]\n"),
			[]model.Sink{{Symbol: "a.F", Args: []int{0}, Category: "other"}, {Symbol: "a.F", Args: []int{0}, Category: "sql"}}},
		{"xss first", ruled(oneRule(everySource, sqlUse, "- rule: ssrf\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: sql.*}]}]\n- rule: xss\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: sql.*}]}]\n"),
			"used_as: [{label: sql.statement, at: arg0}]\n"),
			[]model.Sink{{Symbol: "a.F", Args: []int{0}, Category: "xss"}, {Symbol: "a.F", Args: []int{0}, Category: "sql"}, {Symbol: "a.F", Args: []int{0}, Category: "ssrf"}}},
		// the first category decides whether the finding has the note of an escaping function
		{"css_injection first", ruled(oneRule(everySource, sqlUse, "- rule: aaa\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: sql.*}]}]\n- rule: css_injection\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: sql.*}]}]\n"),
			"used_as: [{label: sql.statement, at: arg0}]\n"),
			[]model.Sink{{Symbol: "a.F", Args: []int{0}, Category: "css_injection"}, {Symbol: "a.F", Args: []int{0}, Category: "aaa"}, {Symbol: "a.F", Args: []int{0}, Category: "sql"}}},
		{"two rules at two arguments", ruled(oneRule(everySource, sqlUse, "- rule: path\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: file.path}]}]\n"),
			"used_as: [{label: sql.statement, at: arg0}, {label: file.path, at: arg1}]\n"),
			[]model.Sink{{Symbol: "a.F", Args: []int{0}, Category: "sql"}, {Symbol: "a.F", Args: []int{1}, Category: "path"}}},
		{"different sources at two parts", ruled(oneRule(everySource, sqlUse, "- rule: other\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: file.path}]}]\n"),
			"used_as: [{label: sql.statement, at: arg0.A}, {label: file.path, at: arg0.B}]\n"),
			[]model.Sink{{Symbol: "a.F", Parts: []model.SinkPart{{Arg: new(0), Field: "A"}}, Category: "sql"},
				{Symbol: "a.F", Parts: []model.SinkPart{{Arg: new(0), Field: "B"}}, Category: "other", Accepts: []string{"user_input"}}}},
		{"different sources at two variadic arguments", ruled(oneRule(everySource, sqlUse, "- rule: other\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: file.path}]}]\n"),
			"used_as: [{label: sql.statement, at: vararg0}, {label: file.path, at: vararg1}]\n"),
			[]model.Sink{{Symbol: "a.F", Varargs: model.VarargSet{Index: []int{0}}, Category: "sql"},
				{Symbol: "a.F", Varargs: model.VarargSet{Index: []int{1}}, Category: "other", Accepts: []string{"user_input"}}}},
		{"no rule", ruled(oneRule(allInput, sqlUse, ""), "used_as: [{label: file.path, at: arg0}]\n"), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			rs, err := lower(t, c.files, "m.yaml", Options{})
			if err != nil {
				t.Fatal(err)
			}
			var got []model.Sink
			for _, s := range rs.Sinks {
				s.Provenance = model.Provenance{}
				s.UsersUse, s.OfRow = false, false
				got = append(got, s)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
	t.Run("part of one current source", func(t *testing.T) {
		if _, err := lower(t, ruled(oneRule("["+http+"]", sqlUse, ""), "used_as: [{label: sql.statement, at: arg0}]\n"), "m.yaml", Options{}); err == nil {
			t.Error("no error")
		}
	})
}

func TestRuleSetRefusesAUse(t *testing.T) {
	const use = "used_as: [{label: sql.statement, at: arg0}]\n"
	plain := oneRule(everySource, sqlUse, "")
	for _, c := range []struct {
		name  string
		files codeCase
		key   string
	}{
		{"two rules that take different sources", ruled(plain+"- rule: other\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: sql.*}]}]\n", use), "take different sources at the same"},
		{"one rule that takes different sources at two places", codeCase{"bundled-rules.yaml", oneRule("{any_except: [file.content]}", sqlUse, ""),
			"m.yaml", head + "entries:\n- function: a.F\n  " + use,
			"r.yaml", "rules:\n- extend: sql\n  add:\n    pairs: [{pair: files, value_from: [{label: file.content}], used_as: [{function: a.F, at: arg1}]}]\n"}, "at two places"},
		// `args` gives the receiver nothing: its sources are not added to those of the receiver, which would widen them
		{"the receiver with fewer sources than every argument", codeCase{"bundled-rules.yaml", oneRule("{any_except: [file.content]}", sqlUse, ""),
			"m.yaml", head + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: recv}]\n",
			"r.yaml", "rules:\n- extend: sql\n  add:\n    pairs: [{pair: all, value_from: {any_except: [store.read]}, used_as: [{function: a.F, at: args}]}]\n"}, "at two places"},
		{"a part of every argument", ruled(plain, "used_as: [{label: sql.statement, at: args.Query}]\n"), "used_as.at"},
		{"a part of the variadic arguments", ruled(plain, "used_as: [{label: sql.statement, at: \"varargs[]\"}]\n"), "used_as.at"},
		{"every argument and a part of the receiver", ruled(plain, "used_as: [{label: sql.statement, at: args}, {label: sql.statement, at: recv.Query}]\n"), "used_as.at"},
		{"two rules, one at a named argument", ruled(plain+"- rule: other\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: file.path}]}]\n",
			"used_as: [{label: sql.statement, at: arg0}, {label: file.path, at: named.path}]\n"), "take different sources at the same"},
		{"two rules, one at a part of a named argument", ruled(plain+"- rule: other\n  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: file.path}]}]\n",
			"used_as: [{label: sql.statement, at: arg0}, {label: file.path, at: named.request.url}]\n"), "take different sources at the same"},
		{"a condition", ruled(plain, "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_type_is, of: arg0, types: [a.W]}]}]\n"), "not_when"},
		{"also reported", ruled(oneRule(everySource, sqlUse, "  also_report_when_checked: [url.host_fixed]\n"), use), "also_report_when_checked"},
		{"a source without a current name", ruled(oneRule("[{label: store.read}]", sqlUse, ""), use), "no name"},
		{"a type", codeCase{"bundled-rules.yaml", plain,
			"m.yaml", head + "entries:\n- type: a.T\n  value_from: [{label: http.request, as: parameter}]\n",
			"n.yaml", "model: c/d\nlanguage: go\nentries:\n- extend: a.T\n  add:\n    " + use}, "not a use"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := lower(t, c.files, "m.yaml", Options{})
			if err == nil || !strings.Contains(err.Error(), c.key) {
				t.Errorf("got %v, want an error about %q", err, c.key)
			}
		})
	}
}

func TestUnruledUses(t *testing.T) {
	l := layered(t, ruled(oneRule(everySource, sqlUse, ""),
		"used_as: [{label: sql.statement, at: arg0}, {label: file.path, at: arg1}]\n"), Options{})
	got := l.UnruledUses()
	if len(got) != 1 || got[0].Name != "a.F" || got[0].Label != "file.path" || got[0].At != "arg1" {
		t.Errorf("got %+v", got)
	}
	// a rule that names the function is about the use at the place it names, and at what that place takes
	for _, c := range []struct {
		ruled, at string
		listed    bool
	}{
		{"named.a", "named.b", true},
		{"named.b", "named.b", false},
		{"args", "named.b", false},
		{"args", "varargs", false},
		{"args", "arg1.SQL", false},
		{"args", "recv.SQL", true},
		{"varargs", "vararg0", false},
		{"vararg0", "varargs", true},
	} {
		l := layered(t, ruled(oneRule(everySource, "{function: a.F, at: "+c.ruled+"}", ""), "used_as: [{label: file.path, at: "+c.at+"}]\n"), Options{})
		if got := l.UnruledUses(); (len(got) == 1) != c.listed {
			t.Errorf("a rule at %s, a use at %s: got %+v, listed %t wanted", c.ruled, c.at, got, c.listed)
		}
	}
	l = layered(t, ruled(oneRule(everySource, "{function: a.F, at: args}", ""), "used_as: [{label: file.path, at: arg1}]\n"), Options{})
	if got := l.UnruledUses(); got != nil {
		t.Errorf("got %+v", got)
	}
}

// A function that a rule names and no row is about is a use in the rule set of the rule file, once whatever files name it.
func TestRuleSetOfANamedFunction(t *testing.T) {
	files := codeCase{
		"bundled-rules.yaml", oneRule("{any_except: [file.content]}", sqlUse, ""),
		"r.yaml", "rules:\n- extend: sql\n  add:\n    to_pair:\n      input: {used_as: [{function: a.Raw, at: arg0}, {function: a.Raw, at: arg1}]}\n",
		"m.yaml", head + "entries: []\n",
	}
	for file, want := range map[string][]model.Sink{
		"bundled-rules.yaml": nil,
		"m.yaml":             nil,
		"r.yaml":             {{Symbol: "a.Raw", Args: []int{0, 1}, Category: "sql", Accepts: []string{"user_input"}}},
	} {
		rs, err := lower(t, files, file, Options{})
		if err != nil {
			t.Fatal(err)
		}
		var got []model.Sink
		for _, s := range rs.Sinks {
			if s.Origin != model.OriginHuman {
				t.Errorf("%s: origin %q", file, s.Origin)
			}
			s.Provenance = model.Provenance{}
			s.UsersUse, s.OfRow = false, false
			got = append(got, s)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", file, got, want)
		}
	}
}

// The sinks of a function that rules of several files name keep their order when the sets are merged, xss first, and
// each keeps the origin of its rule.
func TestRuleSetOfAFunctionNamedByTwoFiles(t *testing.T) {
	rule := func(id string) string {
		return "- rule: " + id + "\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{function: a.Raw, at: arg0}]}]\n"
	}
	l := layered(t, codeCase{
		"bundled-rules.yaml", "rules:\n" + rule("sql") + rule("ssrf"),
		"r.yaml", "rules:\n" + rule("xss"),
	}, Options{})
	var sets []*model.RuleSet
	for _, file := range []string{"bundled-rules.yaml", "r.yaml"} {
		rs, err := l.RuleSet(FileID{file, strings.HasPrefix(file, "bundled")})
		if err != nil {
			t.Fatal(err)
		}
		sets = append(sets, rs)
	}
	var got []string
	for _, s := range model.Merge(sets...).Sinks["a.Raw"] {
		got = append(got, s.Category+" "+s.Origin)
	}
	want := []string{"xss " + model.OriginHuman, "sql " + model.OriginBuiltin, "ssrf " + model.OriginBuiltin}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
