package modelfile

import (
	"strings"
	"testing"
)

const serverCall = "google.golang.org/grpc.NewServer"

const markerRow = "entries:\n- marker: \"mustEmbedUnimplemented*\"\n  value_from: [{label: http.request, as: parameter, marker_call: " + serverCall + "}]\n"

// markerSource is the current form of markerRow.
func markerSource(more, labels string) string {
	return "{kind: param, match: implementations, marker: \"mustEmbedUnimplemented*\"" + more + ", labels: [" + labels + "]}"
}

const withServer = ", marker_call: " + serverCall

func TestRuleSetOfMarkerRows(t *testing.T) {
	const set = "ruleset: a/b\n"
	one := set + "sources: [" + markerSource(withServer, "user_input") + "]\n"
	extend := func(add string) string {
		return userHead + "entries:\n- extend: \"mustEmbedUnimplemented*\"\n  add: {value_from: [" + add + "]}\n"
	}
	cancel := func(of string) string { return userHead + "entries:\n- cancel: \"" + of + "\"\n" }
	const sameName = "- function: \"mustEmbedUnimplemented*\"\n  value_from: [{label: http.request, at: result}]\n" +
		"- type: \"mustEmbedUnimplemented*\"\n  value_from: [{label: http.request, as: parameter}]\n"
	cases := []struct {
		name    string
		file    codeCase
		current string
	}{
		{"a user's file", userModel(markerRow), one},
		{"a bundled file", bundledModel(markerRow), one},
		{"no marker_call",
			userModel("entries:\n- marker: \"mustEmbedUnimplemented*\"\n  value_from: [{label: http.request, as: parameter}]\n"),
			set + "sources: [" + markerSource("", "user_input") + "]\n"},
		{"two labels are one rule",
			userModel("entries:\n- marker: \"mustEmbedUnimplemented*\"\n  value_from:\n" +
				"  - {label: http.request, as: parameter, marker_call: " + serverCall + "}\n" +
				"  - {label: file.content, as: parameter, marker_call: " + serverCall + "}\n"),
			set + "sources: [" + markerSource(withServer, "file_content, user_input") + "]\n"},
		{"two calls are two rules",
			userModel("entries:\n- marker: \"mustEmbedUnimplemented*\"\n  value_from:\n" +
				"  - {label: http.request, as: parameter, marker_call: " + serverCall + "}\n" +
				"  - {label: file.content, as: parameter}\n"),
			set + "sources: [" + markerSource(withServer, "user_input") + ", " + markerSource("", "file_content") + "]\n"},
		{"extend adds a label",
			codeCase{"bundled.yaml", head + markerRow, "m.yaml", extend("{label: file.content, as: parameter, marker_call: " + serverCall + "}")},
			set + "sources: [" + markerSource(withServer, "file_content, user_input") + "]\n"},
		{"cancel takes the marker",
			codeCase{"bundled.yaml", head + markerRow, "m.yaml", cancel("mustEmbedUnimplemented*")},
			set},
		// the name is taken as written: a pattern of it takes nothing of the other marker
		{"cancel is no pattern",
			codeCase{"bundled.yaml", head + markerRow + "- marker: \"mustEmbed*\"\n  value_from: [{label: file.content, as: parameter}]\n",
				"m.yaml", cancel("mustEmbed*")},
			one},
		// of a function, a type and a marker of one name, the function is what is cancelled or extended
		{"cancel of a shared name",
			codeCase{"bundled.yaml", head + markerRow + sameName, "m.yaml", cancel("mustEmbedUnimplemented*")},
			set + "sources: [" + markerSource(withServer, "user_input") + ", {kind: param_type, type: \"mustEmbedUnimplemented*\", labels: [user_input]}]\n"},
		{"extend of a shared name",
			codeCase{"bundled.yaml", head + markerRow + sameName, "m.yaml", extend("{label: file.content, at: result}")},
			set + "sources: [" + markerSource(withServer, "user_input") + ", {kind: call_result, symbol: \"mustEmbedUnimplemented*\", labels: [file_content, user_input]}, " +
				"{kind: param_type, type: \"mustEmbedUnimplemented*\", labels: [user_input]}]\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { same(t, c.file, c.current) })
	}
}

// A marker row makes no sinks: a rule that names a function of the same name gives them as with no row.
func TestFunctionNamedLikeAMarkerRow(t *testing.T) {
	files := codeCase{
		"bundled-rules.yaml", oneRule(everySource, "{function: \"mustEmbedUnimplemented*\", at: arg0}", ""),
		"m.yaml", head + markerRow,
	}
	rs, err := lower(t, files, "bundled-rules.yaml", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rs.Sinks) != 1 {
		t.Errorf("sinks %+v, want one", rs.Sinks)
	}
}

func TestMarkerRowsRefuse(t *testing.T) {
	row := func(marker, item string) codeCase {
		return userModel("entries:\n- marker: " + marker + "\n  value_from: [" + item + "]\n")
	}
	ok := "{label: http.request, as: parameter}"
	with := func(key string) codeCase {
		return userModel("entries:\n- marker: M*\n  value_from: [" + ok + "]\n  " + key + "\n")
	}
	call := func(v string) codeCase { return row("M*", "{label: http.request, as: parameter, marker_call: "+v+"}") }
	extend := func(add string) codeCase {
		return codeCase{
			"bundled.yaml", head + markerRow + "- function: a.F\n  moves: none\n- field: a.T.F\n  value_from: [{label: http.request}]\n",
			"m.yaml", userHead + "entries:\n- extend: " + add + "\n",
		}
	}
	marker := "\"mustEmbedUnimplemented*\"\n  add:\n    "
	cases := []struct {
		name string
		file codeCase
		want []string
	}{
		{"moves", with("moves: none"), []string{"m.yaml:6: E-unknown-field", `"moves"`}},
		{"used_as", with("used_as: [{label: file.path, at: arg0}]"), []string{"m.yaml:6: E-unknown-field", `"used_as"`}},
		{"adds_check", with("adds_check: [{label: checked.for_every_rule, at: result}]"), []string{"m.yaml:6: E-unknown-field", `"adds_check"`}},
		{"match", with("match: implementations"), []string{"m.yaml:6: E-unknown-field", `"match"`}},
		{"max_implementations", with("max_implementations: 3"), []string{"m.yaml:6: E-unknown-field", `"max_implementations"`}},
		{"a broken glob", row(`"mustEmbed["`, ok), []string{"m.yaml:4: E-value", "not a glob"}},
		{"empty", row(`""`, ok), []string{"m.yaml:4: E-value", "empty"}},
		{"not a method name", row("a.B*", ok), []string{"m.yaml:4: E-value", "not a method name"}},
		{"dart", codeCase{"m.yaml", "model: a/b\nlanguage: dart\nentries:\n- marker: M*\n  value_from: [" + ok + "]\n"}, []string{"m.yaml:4: E-value", "only for Go"}},
		{"empty marker_call", call(`""`), []string{"m.yaml:5: E-value", "marker_call"}},
		{"a marker_call with a space", call(`"a.F ()"`), []string{"m.yaml:5: E-value", "not the symbol"}},
		{"a space after an unpaired bracket", call(`"a.F] x"`), []string{"m.yaml:5: E-value", "not the symbol"}},
		{"a space before the method of a generic type", call(`"(*a.T[K, V]) .M"`), []string{"m.yaml:5: E-value", "not the symbol"}},
		{"a marker_call of any major", call(`"a/v*.F"`), []string{"m.yaml:5: E-value", "not the symbol"}},
		{"no as", row("M*", "{label: http.request}"), []string{"m.yaml:5: E-missing-field", `"as"`}},
		{"subtype_parameter", row("M*", "{label: http.request, as: subtype_parameter}"), []string{"m.yaml:5: E-value", "as"}},
		{"at", row("M*", "{label: http.request, as: parameter, at: arg0}"), []string{"m.yaml:5: E-unknown-field", `"at"`}},
		{"with_param_type", row("M*", "{label: http.request, as: parameter, with_param_type: a.T}"), []string{"m.yaml:5: E-unknown-field", `"with_param_type"`}},
		{"store", row("M*", "{label: datastore.row, as: parameter, store: {key: {fixed: a}}}"), []string{"m.yaml:5: E-unknown-field", `"store"`}},
		{"siblings", row("M*", "{label: http.request, as: parameter, siblings: true}"), []string{"m.yaml:5: E-unknown-field", `"siblings"`}},
		{"reorders added to a marker", extend(marker + "reorders: true"), []string{"m.yaml:4: E-unknown-field", "only value_from"}},
		{"no value_from", userModel("entries:\n- marker: M*\n"), []string{"m.yaml:4: E-missing-field", "value_from"}},
		{"two rows", userModel("entries:\n- marker: M*\n  value_from: [" + ok + "]\n- marker: M*\n  value_from: [{label: file.content, as: parameter}]\n"), []string{"m.yaml:6: E-duplicate-row"}},
		{"at added to a marker", extend(marker + "value_from: [{label: file.content, as: parameter, at: result}]"), []string{"m.yaml:6: E-unknown-field", "take `at` out"}},
		{"no as added to a marker", extend(marker + "value_from: [{label: file.content}]"), []string{"m.yaml:6: E-missing-field", "add `as: parameter`"}},
		{"another as added to a marker", extend(marker + "value_from: [{label: file.content, as: subtype_parameter}]"), []string{"m.yaml:6: E-value", "`as` is parameter"}},
		{"another key added to a marker", extend(marker + "moves: none"), []string{"m.yaml:4: E-unknown-field", "only value_from"}},
		{"as added to a function", extend("a.F\n  add:\n    value_from: [{label: file.content, at: result, as: parameter}]"), []string{"m.yaml:6: E-unknown-field", `"as"`}},
		{"marker_call added to a field", extend("a.T.F\n  add:\n    value_from: [{label: file.content, marker_call: a.F}]"), []string{"m.yaml:6: E-unknown-field", `"marker_call"`}},
		{"a glob that names no marker", extend("\"mustEmbed*\"\n  add:\n    value_from: [{label: file.content, as: parameter}]"), []string{"m.yaml:4: E-no-extend-target"}},
	}
	for _, c := range cases {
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

// A symbol can have spaces: a generic one of Go inside its brackets, and one of Rust anywhere.
func TestMarkerCallWithSpaces(t *testing.T) {
	const call = "\"(*a.T[K, V]).M\""
	same(t, userModel("entries:\n- marker: M*\n  value_from: [{label: http.request, as: parameter, marker_call: "+call+"}]\n"),
		"ruleset: a/b\nsources: [{kind: param, match: implementations, marker: M*, marker_call: "+call+", labels: [user_input]}]\n")

	const trait = "\"<a::T as b::Tr>::f\""
	same(t, codeCase{"m.yaml", "model: a/b\nlanguage: rust\nentries:\n- type: a::C\n  value_from: [{label: http.request, as: subtype_parameter, with_param_type: \"a::D\", marker_call: " + trait + "}]\n"},
		"ruleset: a/b\nself_first: true\nsources: [{kind: param, extends: a::C, with_param_type: \"a::D\", marker_call: "+trait+", labels: [user_input]}]\n")
}
