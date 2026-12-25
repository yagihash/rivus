package modelfile

import (
	"strings"
	"testing"
)

const subtypeRow = "entries:\n- type: \"package:a/a.dart#Service\"\n  value_from:\n  - "

const withCall = "with_param_type: \"package:a/a.dart#Call\""

// Each key of `as: subtype_parameter` makes what the rule file that means the same makes, in a file of the user's and
// in a bundled one.
func TestRuleSetOfSubtypeParameter(t *testing.T) {
	const current = "ruleset: a/b\nsources: [{kind: param, extends: \"package:a/a.dart#Service\", " + withCall
	for _, tc := range []struct{ name, keys, current string }{
		{"with_param_type", "", ""},
		{"exclude_methods", ", exclude_methods: [\"*_Pre\", x]", ", exclude_methods: [\"*_Pre\", x]"},
		{"marker_call", ", marker_call: \"package:a/a.dart#Server.create\"", ", marker_call: \"package:a/a.dart#Server.create\""},
	} {
		body := subtypeRow + "{label: rpc.request.message, as: subtype_parameter, " + withCall + tc.keys + "}\n"
		for name, file := range map[string]codeCase{"user": userModel(body), "bundled": bundledModel(body)} {
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				same(t, file, current+tc.current+", labels: [user_input]}]\n")
			})
		}
	}
}

// The items of one row that pick the same methods are one rule; those that do not stay apart, and `as: parameter`
// stays a rule of the type.
func TestRuleSetGroupsSubtypeParameters(t *testing.T) {
	same(t, userModel(subtypeRow+
		"{label: rpc.request.message, as: subtype_parameter, "+withCall+"}\n  - "+
		"{label: cli.argument, as: subtype_parameter, "+withCall+"}\n  - "+
		"{label: file.content, as: subtype_parameter, "+withCall+", exclude_methods: [x]}\n  - "+
		"{label: http.request, as: parameter}\n"),
		"ruleset: a/b\nsources:\n"+
			"- {kind: param_type, type: \"package:a/a.dart#Service\", labels: [user_input]}\n"+
			"- {kind: param, extends: \"package:a/a.dart#Service\", "+withCall+", labels: [user_input]}\n"+
			"- {kind: param, extends: \"package:a/a.dart#Service\", "+withCall+", exclude_methods: [x], labels: [file_content]}\n")
}

func TestRuleSetCancelTakesSubtypeParameters(t *testing.T) {
	bundled := bundledModel(subtypeRow + "{label: rpc.request.message, as: subtype_parameter, " + withCall + "}\n")
	user := userModel("entries:\n- cancel: \"package:a/a.dart#Service\"\n")
	rs, err := lower(t, append(bundled, user...), bundled[0], Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rs.Sources) != 0 {
		t.Errorf("a cancelled type still gives values: %s", canonical(rs.Sources))
	}
}

func TestLoadRefusesSubtypeKeys(t *testing.T) {
	for _, tc := range []struct {
		body string
		code Code
		want string
	}{
		{subtypeRow + "{label: rpc.request.message, as: subtype_parameter}\n", CodeMissingField, "with_param_type"},
		{subtypeRow + "{label: rpc.request.message, as: parameter, " + withCall + "}\n", CodeKeyConflict, "with_param_type"},
		{subtypeRow + "{label: rpc.request.message, as: parameter, exclude_methods: [x]}\n", CodeKeyConflict, "exclude_methods"},
		{subtypeRow + "{label: rpc.request.message, as: parameter, marker_call: a.F}\n", CodeKeyConflict, "marker_call"},
		{subtypeRow + "{label: rpc.request.message, as: subtype_parameter, at: arg0, " + withCall + "}\n", CodeUnknownField, "\"at\""},
		{subtypeRow + "{label: rpc.request.message, as: subtype_parameter, " + withCall + ", exclude_methods: []}\n", CodeEmptyList, "exclude_methods"},
		{subtypeRow + "{label: rpc.request.message, as: subtype_parameter, " + withCall + ", exclude_methods: [\"[*_Pre\"]}\n", CodeValue, "exclude_methods"},
		{subtypeRow + "{label: rpc.request.message, as: subtype_parameter, " + withCall + ", exclude_methods: [\"x*[\"]}\n", CodeValue, "exclude_methods"},
		{subtypeRow + "{label: rpc.request.message, as: subtype, " + withCall + "}\n", CodeValue, "subtype"},
		{"entries:\n- function: a.F\n  value_from: [{label: rpc.request.message, at: result0, " + withCall + "}]\n", CodeUnknownField, "with_param_type"},
	} {
		for name, file := range map[string]codeCase{"user": userModel(tc.body), "bundled": bundledModel(tc.body)} {
			_, _, err := layer(t, file, Options{})
			errs, ok := err.(Errors)
			if !ok || len(errs) != 1 || errs[0].Code != tc.code || errs[0].Line == 0 || errs[0].Fix == "" || !strings.Contains(errs[0].What, tc.want) {
				t.Errorf("%s %q: got %v, want one %s about %s with a line and a fix", name, tc.body, err, tc.code, tc.want)
			}
		}
	}
}
