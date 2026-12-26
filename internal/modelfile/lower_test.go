package modelfile

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

func lower(t *testing.T, c codeCase, file string, o Options) (*model.RuleSet, error) {
	t.Helper()
	return layered(t, c, o).RuleSet(c.id(file))
}

// rules is a rule set without what two ways of writing it can differ in: where it comes from, the order of its rules
// and BySpecificity, which a rule file cannot write (TestFieldSpecificity has it).
func rules(rs *model.RuleSet) model.RuleSet {
	out := model.RuleSet{
		Name: strings.TrimSuffix(rs.Name, "@1"), SelfFirst: rs.SelfFirst, Pack: rs.Pack, ReplacesBodies: rs.ReplacesBodies,
		BodyReplaced: rs.BodyReplaced, BodyReplacedTypes: rs.BodyReplacedTypes, VerifiedVersions: rs.VerifiedVersions,
	}
	for _, s := range rs.Sources {
		s.Provenance, s.BySpecificity, s.ArgsCountRecv = model.Provenance{}, false, false
		out.Sources = append(out.Sources, s)
	}
	for _, s := range rs.Sanitizers {
		s.Provenance = model.Provenance{}
		out.Sanitizers = append(out.Sanitizers, s)
	}
	for _, p := range rs.Propagators {
		p.Provenance = model.Provenance{}
		out.Propagators = append(out.Propagators, p)
	}
	for _, g := range rs.Globals {
		g.Provenance = model.Provenance{}
		out.Globals = append(out.Globals, g)
	}
	for _, r := range rs.Runs {
		r.Provenance = model.Provenance{}
		out.Runs = append(out.Runs, r)
	}
	for _, r := range rs.Roles {
		r.Provenance = model.Provenance{}
		out.Roles = append(out.Roles, r)
	}
	for _, c := range rs.ConfigReads {
		c.Provenance = model.Provenance{}
		out.ConfigReads = append(out.ConfigReads, c)
	}
	return out
}

// allUserInput is the list of the labels of value_from that the analysis calls user_input.
func allUserInput() string {
	var labels []string
	for label, name := range currentNames[RoleSource] {
		if name == "user_input" {
			labels = append(labels, label)
		}
	}
	slices.Sort(labels)
	return "[" + strings.Join(labels, ", ") + "]"
}

// same checks that a model file and the rule file that means the same make one rule set.
func same(t *testing.T, c codeCase, current string) {
	t.Helper()
	got, err := lower(t, c, c[0], Options{})
	if err != nil {
		t.Fatal(err)
	}
	parse := model.Parse
	if strings.HasPrefix(c[0], "bundled") {
		parse = model.ParseBuiltin
	}
	want, err := parse(strings.NewReader(current), "want.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if g, w := rules(got), rules(want); !reflect.DeepEqual(g, w) {
		t.Errorf("got\n%s\nwant\n%s", canonical(g), canonical(w))
	}
}

// One case for each key of the model files that makes rules.
func TestRuleSetOfEachKey(t *testing.T) {
	const entry = "entries:\n- function: a.F\n  "
	const set = "ruleset: a/b\n"
	cases := []struct {
		name    string
		file    codeCase
		current string
	}{
		{"value_from at the result",
			userModel(entry + "value_from: [{label: http.request.body, at: result0}, {label: cli.argument, at: result}]\n"),
			set + "sources: [{symbol: a.F, labels: [user_input]}]\n"},
		{"value_from at arguments",
			userModel(entry + "value_from: [{label: file.content, at: arg0}, {label: file.content, at: arg2}, {label: cli.stdin, at: arg1}]\n"),
			set + "sources:\n- {symbol: a.F, out: [0, 2], labels: [file_content]}\n- {symbol: a.F, out: [1], labels: [user_input]}\n"},
		{"value_from of parameters, beside a result and a write",
			userModel(entry + "value_from: [{label: file.content, at: recv, as: parameter}, {label: cli.stdin, at: result}]\n"),
			set + "sources:\n- {symbol: a.F, labels: [user_input]}\n- {kind: param, symbol: a.F, recv: true, labels: [file_content]}\n"},
		{"one argument written and received",
			userModel(entry + "value_from: [{label: file.content, at: arg0}, {label: cli.stdin, at: arg0, as: parameter}, {label: cli.stdin, at: arg2, as: parameter}]\n"),
			set + "sources:\n- {symbol: a.F, out: [0], labels: [file_content]}\n- {kind: param, symbol: a.F, params: [0, 2], labels: [user_input]}\n"},
		{"value_from of a type",
			userModel("entries:\n- type: a.T\n  value_from: [{label: http.request, as: parameter}]\n"),
			set + "sources: [{kind: param_type, type: a.T, labels: [user_input]}]\n"},
		{"a user's label",
			userModel("labels: {value_from: [{name: a/queue.message, means: x}]}\n" + entry + "value_from: [{label: a/queue.message, at: result0}]\n"),
			set + "sources: [{symbol: a.F, labels: [a/queue.message]}]\n"},
		{"moves",
			userModel(entry + "moves: [{from: arg0, to: \"result0[].value\"}, {from: recv, to: result}]\n"),
			set + "propagators: [{symbol: a.F, flows: [{from: arg0, to: \"result0[].value\"}, {from: recv, to: result}]}]\n"},
		{"moves none",
			userModel(entry + "moves: none\n"),
			set + "propagators: [{symbol: a.F, pure: true}]\n"},
		{"callbacks",
			userModel(entry + "callbacks:\n  - {function_at: arg1, value_from: [{label: validation.target, at: arg0}, {label: cli.argument, at: args}]}\n"),
			set + "sources:\n- {kind: callback_param, symbol: a.F, operand: 1, from: 0, to: 0, labels: [user_input]}\n- {kind: callback_param, symbol: a.F, operand: 1, labels: [user_input]}\n"},
		{"adds_check",
			userModel(entry + "moves: [{from: arg0, to: result0}, {from: arg1, to: arg2}]\n  adds_check: [{label: html.escaped, at: result0}]\n"),
			set + "sanitizers: [{symbol: a.F, drops: [file_content, user_input], adds: [html_escaped], neutralises: [], flows: [{from: arg0, to: result0}]}]\n" +
				"propagators: [{symbol: a.F, flows: [{from: arg1, to: arg2}]}]\n"},
		{"two checks, on some values, with a caveat",
			userModel(entry + "moves: [{from: args, to: result0}]\n  adds_check:\n" +
				"  - {label: html.escaped, at: result0, only_on_values_from: [file.content], caveat: {when_used_as: [\"html.*\"], says: not in a script, confirm: where it goes}}\n" +
				"  - {label: js.string_escaped, at: result0, only_on_values_from: [file.content]}\n"),
			set + "sanitizers: [{symbol: a.F, drops: [file_content], adds: [html_escaped, js_escaped], neutralises: [], flows: [{from: args, to: result0, context_dependent: \"not in a script (confirm: where it goes)\"}]}]\n"},
		{"a check on every value, a user's label too",
			userModel("labels: {value_from: [{name: a/queue.message, means: x}]}\n" + entry + "moves: [{from: arg0, to: result0}]\n  adds_check: [{label: json.encoded, at: result0}]\n"),
			set + "sanitizers: [{symbol: a.F, drops: [a/queue.message, file_content, user_input], adds: [json_escaped], neutralises: [], flows: [{from: arg0, to: result0}]}]\n"},
		{"a check on every label of one name",
			userModel(entry + "moves: [{from: arg0, to: result0}]\n  adds_check: [{label: html.escaped, at: result0, only_on_values_from: " + allUserInput() + "}]\n"),
			set + "sanitizers: [{symbol: a.F, drops: [user_input], adds: [html_escaped], neutralises: [], flows: [{from: arg0, to: result0}]}]\n"},
		{"a check for every rule",
			userModel(entry + "moves: [{from: arg0, to: result0}]\n  adds_check: [{label: checked.for_every_rule, at: result0}]\n"),
			set + "sanitizers: [{symbol: a.F, drops: [\"*\"], flows: [{from: arg0, to: result0}]}]\n"},
		{"checked, library and a replaced module",
			bundledModel("library: {module: example.com/v}\n" +
				"checked: [{package: example.com/v, versions: \">=1.0.0 <2.0.0\", checked_with: v1.2.0, how: compared_with_bodies, on: 2026-01-02}]\n" +
				"bodies: {default: replaced_by_rows, reason: too heavy}\nentries: []\n"),
			set + "pack: {name: b, lang: go, dependencies: [example.com/v]}\n" +
				"verified_versions: [{package: example.com/v, versions: \">=1.0.0 <2.0.0\", checked_with: v1.2.0, checked: 2026-01-02}]\n" +
				"body_replaced_packages: [{package: example.com/v/..., reason: too heavy}]\n"},
		{"a replaced function",
			userModel("bodies: {replaced_by_rows: [{function: a.F}]}\nentries:\n- function: a.F\n  moves: [{from: arg0, to: result0}]\n- function: a.G\n  moves: none\n"),
			set + "replaces_bodies: true\npropagators: [{symbol: a.F, flows: [{from: arg0, to: result0}]}, {symbol: a.G, pure: true, reads_body: true}]\n"},
		{"a replaced function in a replaced module",
			codeCase{"m.yaml", "model: a/b\nlanguage: go\nlibrary: {module: example.com/v}\nbodies: {default: replaced_by_rows, reason: r, replaced_by_rows: [{function: other.X}]}\n" +
				"entries:\n- function: other.X\n  moves: none\n- function: other.Y\n  moves: none\n- function: example.com/v.F\n  moves: none\n"},
			set + "replaces_bodies: true\nbody_replaced_packages: [{package: example.com/v/..., own_code: true, reason: r}]\n" +
				"propagators: [{symbol: example.com/v.F, pure: true}, {symbol: other.X, pure: true}, {symbol: other.Y, pure: true, reads_body: true}]\n"},
		{"a replaced function and type",
			userModel("bodies: {replaced_by_rows: [{type: a.T}, {function: b.X}], reason: r}\nentries:\n- function: b.X\n  moves: none\n- function: (*a.T).M\n  moves: none\n- function: a.G\n  moves: none\n- function: (*x/a.T).M\n  moves: none\n"),
			set + "replaces_bodies: true\nbody_replaced_types: [{type: a.T, own_code: true, reason: r}]\n" +
				"propagators: [{symbol: \"(*a.T).M\", pure: true}, {symbol: \"(*x/a.T).M\", pure: true, reads_body: true}, {symbol: a.G, pure: true, reads_body: true}, {symbol: b.X, pure: true}]\n"},
		{"a trait method of a replaced Rust type",
			codeCase{"m.yaml", "model: a/b\nlanguage: rust\nbodies: {replaced_by_rows: [{type: foo::T}, {function: other::x}], reason: r}\n" +
				"entries:\n- function: other::x\n  moves: none\n- function: \"<foo::T as std::io::Read>::read\"\n  moves: none\n- function: foo::free\n  moves: none\n"},
			set + "self_first: true\nreplaces_bodies: true\nbody_replaced_types: [{type: \"foo::T\", own_code: true, reason: r}]\n" +
				"propagators: [{symbol: \"<foo::T as std::io::Read>::read\", pure: true}, {symbol: \"foo::free\", pure: true, reads_body: true}, {symbol: \"other::x\", pure: true}]\n"},
		{"a replaced crate with a hyphen",
			codeCase{"m.yaml", "model: a/b\nlanguage: rust\nlibrary: {module: actix-web}\nbodies: {default: replaced_by_rows, reason: r, replaced_by_rows: [{function: other::x}]}\n" +
				"entries:\n- function: other::x\n  moves: none\n- function: actix_web::y\n  moves: none\n"},
			set + "self_first: true\nreplaces_bodies: true\nbody_replaced_packages: [{package: actix-web, own_code: true, reason: r}]\n" +
				"propagators: [{symbol: \"actix_web::y\", pure: true}, {symbol: \"other::x\", pure: true}]\n"},
		{"crates that only share a name with the replaced one",
			codeCase{"m.yaml", "model: a/b\nlanguage: rust\nlibrary: {module: http}\nbodies: {default: replaced_by_rows, reason: r, replaced_by_rows: [{function: other::x}]}\n" +
				"entries:\n- function: other::x\n  moves: none\n- function: tower_http::y\n  moves: none\n- function: \"<mine::T as http::X>::m\"\n  moves: none\n"},
			set + "self_first: true\nreplaces_bodies: true\nbody_replaced_packages: [{package: http, own_code: true, reason: r}]\n" +
				"propagators: [{symbol: \"<mine::T as http::X>::m\", pure: true, reads_body: true}, {symbol: \"other::x\", pure: true}, {symbol: \"tower_http::y\", pure: true, reads_body: true}]\n"},
		{"a replaced type",
			userModel("bodies: {replaced_by_rows: [{type: a.T}], reason: r}\nentries: []\n"),
			set + "body_replaced_types: [{type: a.T, own_code: true, reason: r}]\n"},
		{"read_anyway in a replaced module",
			codeCase{"m.yaml", "model: a/b\nlanguage: go\nlibrary: {module: example.com/v}\nbodies: {default: replaced_by_rows, reason: r, read_anyway: [{function: example.com/v.F}]}\nentries:\n- function: example.com/v.F\n  moves: [{from: arg0, to: result0}]\n"},
			set + "body_replaced_packages: [{package: example.com/v/..., own_code: true, reason: r}]\npropagators: [{symbol: example.com/v.F, reads_body: true, flows_unless_body: true, flows: [{from: arg0, to: result0}]}]\n"},
		{"what extend adds",
			codeCase{"bundled.yaml", head + entry + "moves: [{from: arg0, to: result0}]\n",
				"m.yaml", "model: c/d\nlanguage: go\nentries:\n- extend: a.F\n  add: {adds_check: [{label: url.percent_encoded, at: result0}]}\n"},
			set + "sanitizers: [{symbol: a.F, drops: [file_content, user_input], adds: [url_encoded], neutralises: [], flows: [{from: arg0, to: result0}]}]\n"},
		{"two modules load one pack",
			bundledModel("library: {modules: [example.com/v, example.com/w]}\nentries: []\n"),
			set + "pack: {name: b, lang: go, dependencies: [example.com/v, example.com/w]}\n"},
		{"bodies of every module are replaced",
			bundledModel("library: {modules: [example.com/v, example.com/w]}\n" +
				"checked: [{package: example.com/v, versions: \">=1.0.0 <2.0.0\", checked_with: v1.2.0, how: compared_with_bodies, on: 2026-01-02}]\n" +
				"bodies: {default: replaced_by_rows, reason: too heavy}\nentries: []\n"),
			set + "pack: {name: b, lang: go, dependencies: [example.com/v, example.com/w]}\n" +
				"verified_versions: [{package: example.com/v, versions: \">=1.0.0 <2.0.0\", checked_with: v1.2.0, checked: 2026-01-02}]\n" +
				"body_replaced_packages: [{package: example.com/v/..., reason: too heavy}, {package: example.com/w/..., reason: too heavy}]\n"},
		{"used_as and record_only make no rules",
			bundledModel("record_only: {}\n" + entry + "used_as: [{label: sql.statement, at: arg0}]\n"),
			set},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { same(t, c.file, c.current) })
	}
}

func TestRuleSetRefusesWhatItCannotSay(t *testing.T) {
	const entry = "entries:\n- function: a.F\n  "
	const move = "moves: [{from: arg0, to: \"result0[].value\"}]\n  "
	const mod = "model: a/b\nlanguage: go\nlibrary: {module: example.com/v}\n"
	for _, c := range []struct {
		name string
		file codeCase
		key  string
	}{
		{"removes_check", userModel(entry + "removes_check: [{label: html.escaped, at: result0}]\n"), "removes_check"},
		{"a move from a content", userModel(entry + "moves: [{from: arg1.content, to: result0}]\n"), "moves.from"},
		{"a result and an argument", userModel(entry + "value_from: [{label: cli.stdin, at: result0}, {label: cli.stdin, at: arg0}]\n"), "value_from.at"},
		{"the second result", userModel(entry + "value_from: [{label: cli.stdin, at: result1}]\n"), "value_from.at"},
		{"a store", userModel(entry + "value_from: [{label: store.read, at: result0, store: {name: db, key: {fixed: k}}}]\n"), "value_from.store"},
		{"a check without a move", userModel(entry + "adds_check: [{label: html.escaped, at: result0}]\n"), "adds_check.at"},
		{"a check on a part of a move", userModel(entry + "moves: [{from: arg0, to: result0}]\n  adds_check: [{label: html.escaped, at: \"result0[]\"}]\n"), "adds_check.at"},
		{"a check on what a call returns", userModel(entry + move + "adds_check: [{label: checked.for_every_rule, at: result0}]\n  calls: [{function_at: arg1, with: [arg0], return_to: result0}]\n"), "adds_check.at"},
		{"a check on what a call without with returns", userModel(entry + move + "adds_check: [{label: checked.for_every_rule, at: result0}]\n  calls: [{function_at: arg1, return_to: result0}]\n"), "adds_check.at"},
		{"a check on some labels of one name", userModel(entry + move + "adds_check: [{label: checked.for_every_rule, at: result0, only_on_values_from: [http.request.query]}]\n"), "adds_check.only_on_values_from"},
		{"a reserved check", userModel(entry + move + "adds_check: [{label: url.host_fixed, at: result0}]\n"), "adds_check.label"},
		{"checks on different values", userModel(entry + move + "adds_check: [{label: html.escaped, at: result0}, {label: js.string_escaped, at: result0, only_on_values_from: [file.content]}]\n"), "adds_check"},
		{"a caveat for other uses", userModel(entry + move + "adds_check: [{label: html.escaped, at: result0, caveat: {when_used_as: [sql.statement], says: x, confirm: y}}]\n"), "adds_check.caveat.when_used_as"},
		{"a bundled function replaced", bundledModel("checked: [{package: a, versions: \">=1.0.0\", checked_with: \"1.0.0\", how: compared_with_bodies, on: 2026-01-01}]\nbodies: {replaced_by_rows: [{function: a.F}]}\n" + entry + "moves: none\n"), "bodies.replaced_by_rows"},
		{"a replaced function without moves", userModel("bodies: {replaced_by_rows: [{function: a.F}]}\nentries: []\n"), "bodies.replaced_by_rows"},
		{"a type read in a replaced module", codeCase{"m.yaml", mod + "bodies: {default: replaced_by_rows, read_anyway: [{type: example.com/v.T}]}\nentries: []\n"}, "bodies.read_anyway"},
		{"a method read of a replaced type", userModel("bodies: {replaced_by_rows: [{type: a.T}], read_anyway: [{function: (*a.T).M}]}\nentries: []\n"), "bodies.read_anyway"},
		{"a function without a row read in a replaced module", codeCase{"m.yaml", mod + "bodies: {default: replaced_by_rows, read_anyway: [{function: example.com/v.F}]}\nentries: []\n"}, "bodies.read_anyway"},
	} {
		t.Run(c.name, func(t *testing.T) {
			rs, err := lower(t, c.file, c.file[0], Options{})
			if rs != nil || err == nil {
				t.Fatalf("RuleSet = %v, %v; want an error", rs, err)
			}
			want := c.file[0] + ":"
			if got := err.Error(); !strings.HasPrefix(got, want) || !strings.Contains(got, ": E-no-current-form: "+c.key+": ") {
				t.Errorf("error = %q, want %s<line>: E-no-current-form: %s: ...", got, want, c.key)
			}
		})
	}
}

// What the user says of a module's bodies holds for the rules of the bundled file, and so does the flag.
func TestRuleSetFollowsTheBodiesThatHold(t *testing.T) {
	bundled := []string{"bundled.yaml", "model: a/b\nlanguage: go\nlibrary: {module: example.com/v}\n" +
		"checked: [{package: example.com/v, versions: \">=1.0.0\", checked_with: \"1.0.0\", how: compared_with_bodies, on: 2026-01-01}]\n" +
		"bodies: {default: replaced_by_rows}\nentries: []\n"}
	user := []string{"m.yaml", "model: c/d\nlanguage: go\nlibrary: {module: example.com/v}\nbodies: {default: read}\nentries: []\n"}
	for _, c := range []struct {
		name     string
		files    codeCase
		o        Options
		replaced int
	}{
		{"bundled alone", bundled, Options{}, 1},
		{"the user reads them", append(codeCase(bundled), user...), Options{}, 0},
		{"the flag reads them", bundled, Options{ReadDeclaredBodies: true}, 0},
	} {
		rs, err := lower(t, c.files, "bundled.yaml", c.o)
		if err != nil {
			t.Fatal(err)
		}
		if len(rs.BodyReplaced) != c.replaced {
			t.Errorf("%s: %d replaced packages, want %d", c.name, len(rs.BodyReplaced), c.replaced)
		}
	}
}

// The files of testdata/samples become rule sets, but for what the rule sets cannot say.
func TestRuleSetOfSamples(t *testing.T) {
	// validator.yaml reads the bodies of a type and of a function in a module whose bodies it replaces;
	// user-app.yaml moves a value from what a writer was given
	refused := map[string]string{"validator.yaml": "bodies.read_anyway", "user-app.yaml": "moves.from"}
	dir := "testdata/samples/"
	for _, name := range []string{"echo.yaml", "facts.yaml", "function-facts.yaml", "net-http.yaml", "others.yaml", "user-app.yaml", "validator.yaml"} {
		t.Run(name, func(t *testing.T) {
			var files []File
			add := func(name string, bundled bool) {
				data, err := os.ReadFile(dir + name)
				if err != nil {
					t.Fatal(err)
				}
				files = append(files, File{Name: name, Data: data, Bundled: bundled})
			}
			if name == "user-app.yaml" { // a user's file over the bundled rows that it extends and cancels
				add("others.yaml", true)
				add(name, false)
			} else {
				add(name, true)
			}
			set, err := Load(files)
			if err != nil {
				t.Fatal(err)
			}
			l, err := set.Layer(Options{})
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range files {
				rs, err := l.RuleSet(FileID{f.Name, f.Bundled})
				if key := refused[f.Name]; key != "" {
					if err == nil || !strings.Contains(err.Error(), ": E-no-current-form: "+key+": ") {
						t.Errorf("%s: %v, want %s refused", f.Name, err, key)
					}
					continue
				}
				if err != nil || rs == nil {
					t.Errorf("%s: %v", f.Name, err)
				}
			}
		})
	}
}

// Every label of labels.yaml that a row can give or add has a name in the analysis, but for those listed here.
func TestCurrentNames(t *testing.T) {
	without := []string{"checked.for_every_rule", "converted.number", "store.read", "url.host_fixed"}
	var got []string
	for _, role := range []Role{RoleSource, RoleCheck} {
		for _, label := range vocabulary[role] {
			if _, ok := currentName(role, label.Name); !ok {
				got = append(got, label.Name)
			}
		}
		for name := range currentNames[role] {
			if !slices.ContainsFunc(vocabulary[role], func(l Label) bool { return l.Name == name }) {
				t.Errorf("%s is not in labels.yaml", name)
			}
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, without) {
		t.Errorf("labels without a name %v, want %v", got, without)
	}
}
