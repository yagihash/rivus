package modelfile

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const (
	notJSON  = "not_when: [{fact: argument_constant_is, of: arg1, values: [json]}]"
	notPlain = "not_when: [{fact: argument_constant_is, of: arg1, values: [plain]}]"
	ofString = "only_when: [{fact: argument_type_is, of: arg0, types: [string]}]"
	ofBytes  = "only_when: [{fact: argument_type_is, of: arg0, types: [bytes]}]"
)

// usesCase is a bundled row of a.F with one use, and a user's `extend` of it with another.
func usesCase(bundled, user string) codeCase {
	use := func(cond string) string {
		if cond != "" {
			cond = ", " + cond
		}
		return "{label: sql.statement, at: arg0" + cond + "}"
	}
	return codeCase{"bundled-rules.yaml", sharedRules,
		"bundled-a.yaml", head + "entries:\n- function: a.F\n  used_as: [" + use(bundled) + "]\n",
		"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {used_as: [" + use(user) + "]}\n"}
}

// Uses of one place with different conditions stand together: each set of facts makes a sink of its own, and the same
// conditions make one.
func TestUsesWithDifferentFactsMakeTheirOwnSinks(t *testing.T) {
	for _, tc := range []struct {
		name, bundled, user string
		want                []string // the values of not_when of each sink
	}{
		{"two not_when", notJSON, notPlain, []string{"[json]", "[plain]"}},
		{"a use with none beside one with some", notJSON, "", []string{"[]", "[json]"}},
		{"the same", notJSON, notJSON, []string{"[json]"}},
		{"the same type, other facts", ofString + ", " + notJSON, ofString, []string{"[]", "[json]"}},
	} {
		c := usesCase(tc.bundled, tc.user)
		rs, err := layered(t, c, Options{}).RuleSet(c.id("bundled-a.yaml"))
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		var got []string
		for _, s := range rs.Sinks {
			var values []string
			if v := s.Unless.ArgValue; v != nil {
				values = v.Values
			}
			got = append(got, fmt.Sprint(values))
			if s.Category != "sql" || !slices.Equal(s.Args, []int{0}) {
				t.Errorf("%s: sink %s %v, want sql [0]", tc.name, s.Category, s.Args)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: not_when of the sinks = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// Uses of a rule with different argument_type_is are refused at the user's use, with the other one and the way out: the
// row written whole after a cancel, which is accepted.
func TestUsesWithDifferentTypesSayHowToFix(t *testing.T) {
	for _, tc := range []struct{ name, bundled, user string }{
		{"two types", ofString, ofBytes},
		{"a use with none beside one with a type", ofString, ""},
		{"a type added to a use with none", "", ofString},
		{"other facts do not make it one", ofString + ", " + notJSON, ofBytes + ", " + notPlain},
	} {
		c := usesCase(tc.bundled, tc.user)
		_, err := layered(t, c, Options{}).RuleSet(c.id("bundled-a.yaml"))
		if err == nil {
			t.Errorf("%s: no error", tc.name)
			continue
		}
		for _, want := range []string{"m.yaml:4: ", "different argument_type_is", "bundled-a.yaml:4", "`cancel` a.F"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: error = %v, want %q", tc.name, err, want)
			}
		}
	}
	c := usesCase(ofString, "")
	c[5] = userHead + "entries:\n- cancel: a.F\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0}]\n"
	if _, err := layered(t, c, Options{}).RuleSet(c.id("m.yaml")); err != nil {
		t.Errorf("cancel and a whole row: %v", err)
	}
}

// The sinks of one rule at a call are one site, so they take the same sources also where their conditions differ.
func TestUsesWithDifferentFactsTakeTheSameSources(t *testing.T) {
	c := codeCase{"bundled-rules.yaml", "rules:\n- rule: sql\n  pairs:\n" +
		"  - {pair: input, value_from: [{label: file.content}], used_as: [{label: sql.statement}]}\n" +
		"  - {pair: other, value_from: {any_except: [store.read]}, used_as: [{label: file.path}]}\n",
		"bundled-a.yaml", head + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0, " + notJSON + "}, {label: file.path, at: arg0, " + notPlain + "}]\n"}
	_, err := layered(t, c, Options{}).RuleSet(c.id("bundled-a.yaml"))
	if err == nil || !strings.Contains(err.Error(), "takes different sources at two uses of a.F that have different conditions") {
		t.Errorf("error = %v", err)
	}
}

// A bundled rule that names the function can be the second of the two uses: the error is at the user's.
func TestUsesWithDifferentTypesAreRefusedAtTheUsers(t *testing.T) {
	c := codeCase{"bundled-rules.yaml", "rules:\n- rule: sql\n  pairs:\n" +
		"  - {pair: input, value_from: [{label: file.content}], used_as: [{label: sql.statement}, {function: a.F, at: arg1}]}\n",
		"m.yaml", userHead + "entries:\n- function: a.F\n  used_as: [{label: sql.statement, at: arg0, " + ofString + "}]\n"}
	_, err := layered(t, c, Options{}).RuleSet(c.id("m.yaml"))
	if err == nil || !strings.Contains(err.Error(), "m.yaml:4: ") || !strings.Contains(err.Error(), "the one at bundled-rules.yaml:") {
		t.Errorf("error = %v, want one at m.yaml that names the rule file", err)
	}
}
