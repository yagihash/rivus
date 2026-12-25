package modelfile

import (
	"strings"
	"testing"
)

const contextRow = "entries:\n- type: \"package:a/a.dart#Context\"\n  value_from:\n  - "

// Each key that picks the siblings makes what the rule file that means the same makes, in a file of the user's and in a
// bundled one.
func TestRuleSetOfSiblings(t *testing.T) {
	const current = "ruleset: a/b\nsources: [{kind: param_type, type: \"package:a/a.dart#Context\", labels: [user_input]"
	for _, tc := range []struct{ name, keys, current string }{
		{"siblings", ", siblings: true", ", siblings: true"},
		{"siblings false", ", siblings: false", ""},
		{"siblings_func", ", siblings: true, siblings_func: \"*/routes/*#onRequest\"", ", siblings: true, siblings_func: \"*/routes/*#onRequest\""},
	} {
		body := contextRow + "{label: http.request, as: parameter" + tc.keys + "}\n"
		for name, file := range map[string]codeCase{"user": userModel(body), "bundled": bundledModel(body)} {
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				same(t, file, current+tc.current+"}]\n")
			})
		}
	}
}

// The items of one row that pick the same parameters are one rule, and those that do not stay apart.
func TestRuleSetGroupsSiblings(t *testing.T) {
	same(t, userModel(contextRow+
		"{label: http.request, as: parameter, siblings: true}\n  - "+
		"{label: cli.argument, as: parameter, siblings: true}\n  - "+
		"{label: file.content, as: parameter}\n  - "+
		"{label: http.request, as: parameter, siblings: true, siblings_func: \"*#f\"}\n"),
		"ruleset: a/b\nsources:\n"+
			"- {kind: param_type, type: \"package:a/a.dart#Context\", labels: [user_input], siblings: true}\n"+
			"- {kind: param_type, type: \"package:a/a.dart#Context\", labels: [file_content]}\n"+
			"- {kind: param_type, type: \"package:a/a.dart#Context\", labels: [user_input], siblings: true, siblings_func: \"*#f\"}\n")
}

func TestLoadRefusesSiblingKeys(t *testing.T) {
	const item = contextRow + "{label: http.request, as: "
	for _, tc := range []struct {
		body string
		code Code
		want string
	}{
		{item + "parameter, siblings_func: \"*#f\"}\n", CodeKeyConflict, "siblings_func"},
		{item + "parameter, siblings: false, siblings_func: \"*#f\"}\n", CodeKeyConflict, "siblings_func"},
		{item + "subtype_parameter, " + withCall + ", siblings: true}\n", CodeKeyConflict, "\"siblings\""},
		{item + "subtype_parameter, " + withCall + ", siblings_func: \"*#f\"}\n", CodeKeyConflict, "siblings_func"},
		{item + "parameter, siblings: yes please}\n", CodeValue, "siblings"},
		{"entries:\n- function: a.F\n  value_from: [{label: http.request, at: result0, siblings: true}]\n", CodeUnknownField, "siblings"},
	} {
		for name, file := range map[string]codeCase{"user": userModel(tc.body), "bundled": bundledModel(tc.body)} {
			_, _, err := layer(t, file, Options{})
			errs, ok := err.(Errors)
			if !ok || len(errs) != 1 {
				t.Errorf("%s: %q: got %v, want one error", name, tc.body, err)
				continue
			}
			if e := errs[0]; e.Code != tc.code || e.Line == 0 || e.Fix == "" || !strings.Contains(e.Error(), tc.want) {
				t.Errorf("%s: %q: got %s %+v, want %s on %s with a line and a fix", name, tc.body, e.Code, e, tc.code, tc.want)
			}
		}
	}
}
