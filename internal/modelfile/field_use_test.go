package modelfile

import (
	"slices"
	"strings"
	"testing"
)

// fieldUse is a rule and a user's model file of one field row with the use.
func fieldUse(language, field, use string) codeCase {
	return codeCase{"bundled-rules.yaml", oneRule(everySource, "{label: sql.statement}", ""),
		"m.yaml", "model: c/d\nlanguage: " + language + "\nentries:\n- field: \"" + field + "\"\n  used_as: [" + use + "]\n"}
}

// A `field:` row with `used_as` alone makes a sink of an assignment under the rule of its label; with `value_from` it
// makes the source as well.
func TestSinkOfAFieldRow(t *testing.T) {
	const use = "{label: sql.statement, at: value}"
	for _, c := range []struct {
		name    string
		file    codeCase
		sources int
	}{
		{"used_as alone", fieldUse("go", "a.T.F.G", use), 0},
		{"with value_from", codeCase{"bundled-rules.yaml", oneRule(everySource, "{label: sql.statement}", ""),
			"m.yaml", head + "entries:\n- field: a.T.F.G\n  value_from: [{label: http.request}]\n  used_as: [" + use + "]\n"}, 1},
		{"a major of a module", fieldUse("go", "a/v*.T.F.G", use), 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			rs, err := lower(t, c.file, "m.yaml", Options{})
			if err != nil {
				t.Fatal(err)
			}
			if len(rs.Sinks) != 1 || !rs.Sinks[0].FieldWrite || rs.Sinks[0].Category != "sql" || len(rs.Sinks[0].Args) != 0 || len(rs.Sources) != c.sources {
				t.Errorf("sinks %+v, sources %+v", rs.Sinks, rs.Sources)
			}
		})
	}
}

// A use that no rule takes is listed, as a use of a function is.
func TestUseOfAFieldThatNoRuleTakes(t *testing.T) {
	l := layered(t, fieldUse("go", "a.T.F", "{label: url.request_target, at: value}"), Options{})
	if u := l.UnruledUses(); !slices.ContainsFunc(u, func(u UnruledUse) bool { return u.Name == "a.T.F" && u.At == "value" }) {
		t.Errorf("unruled uses %+v", u)
	}
}

func TestSinkOfAFieldRowRefuses(t *testing.T) {
	const use = "{label: sql.statement, at: value}"
	for _, c := range []struct {
		name string
		file codeCase
		want []string
	}{
		{"Dart", fieldUse("dart", "package:a/a.dart#T.f", use), []string{"m.yaml:5: E-value", "only in Go"}},
		{"Rust", fieldUse("rust", "a::T.f", use), []string{"m.yaml:5: E-value", "only in Go"}},
		{"every field", fieldUse("go", "a.T.*", use), []string{"m.yaml:4: E-value", "names alone"}},
		{"an element", fieldUse("go", "a.T.F[].G", use), []string{"m.yaml:4: E-value", "names alone"}},
		{"another position", fieldUse("go", "a.T.F", "{label: sql.statement, at: arg0}"), []string{"m.yaml:5: E-position", "at: value"}},
		{"no position", fieldUse("go", "a.T.F", "{label: sql.statement}"), []string{"m.yaml:5: E-missing-field"}},
		{"a condition", fieldUse("go", "a.T.F", "{label: sql.statement, at: value, not_when: []}"), []string{"m.yaml:5: E-unknown-field", "not_when"}},
		{"a function", ruled(oneRule(everySource, "{label: sql.statement}", ""), "used_as: [{label: sql.statement, at: value}]\n"), []string{"E-position"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := layer(t, c.file, Options{})
			if err == nil {
				t.Fatal("accepted")
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("%v: no %q", err, w)
				}
			}
		})
	}
}

// `on: return` makes a sink of the parameters of the function that is assigned to the field, apart from the sink of the
// assignment.
func TestSinkAtTheReturnOfAnAssignedFunction(t *testing.T) {
	rs, err := lower(t, fieldUse("go", "a.T.F", "{label: sql.statement, at: arg0.URL.Host, on: return}, {label: sql.statement, at: arg1, on: return}, {label: sql.statement, at: value}"), "m.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	var write, exit int
	for _, s := range rs.Sinks {
		switch {
		case s.FieldWrite && !s.OnReturn && len(s.Parts)+len(s.Args) == 0:
			write++
		case s.OnReturn && !s.FieldWrite && len(s.Parts) == 1 && *s.Parts[0].Arg == 0 && s.Parts[0].Field == "URL.Host" && slices.Equal(s.Args, []int{1}) && s.Where == "m.yaml:4":
			exit++
		}
	}
	if len(rs.Sinks) != 2 || write != 1 || exit != 1 {
		t.Errorf("sinks %+v", rs.Sinks)
	}
}

func TestSinkAtTheReturnRefuses(t *testing.T) {
	use := func(at, on string) string { return "{label: sql.statement, at: " + at + ", on: " + on + "}" }
	for _, c := range []struct {
		name string
		file codeCase
		want []string
	}{
		{"another value of on", fieldUse("go", "a.T.F", use("arg0", "entry")), []string{"m.yaml:5: E-value", "`on` is \"entry\""}},
		{"a function row", ruled(oneRule(everySource, "{label: sql.statement}", ""), "used_as: [{label: sql.statement, at: arg0, on: return}]\n"), []string{"E-unknown-field", "has no key \"on\""}},
		{"Dart", fieldUse("dart", "package:a/a.dart#T.f", use("arg0", "return")), []string{"m.yaml:5: E-value", "only in Go"}},
		{"Rust", fieldUse("rust", "a::T.f", use("arg0", "return")), []string{"m.yaml:5: E-value", "only in Go"}},
		{"the assigned value", fieldUse("go", "a.T.F", use("value", "return")), []string{"m.yaml:5: E-position"}},
		{"every argument", fieldUse("go", "a.T.F", use("args", "return")), []string{"m.yaml:5: E-position", "not a parameter"}},
		{"a result", fieldUse("go", "a.T.F", use("result", "return")), []string{"m.yaml:5: E-position"}},
		{"an element", fieldUse("go", "a.T.F", use("'arg0[].x'", "return")), []string{"m.yaml:5: E-position", "not a parameter"}},
		{"no position", fieldUse("go", "a.T.F", "{label: sql.statement, on: return}"), []string{"m.yaml:5: E-missing-field"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := layer(t, c.file, Options{})
			if err == nil {
				t.Fatal("accepted")
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("%v: no %q", err, w)
				}
			}
		})
	}
}
