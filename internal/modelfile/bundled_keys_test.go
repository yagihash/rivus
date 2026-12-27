package modelfile

import (
	"strings"
	"testing"
)

// `signature` and `decision` are for the files that rivus embeds: in a user's file nothing reads them, so each is refused
// with its line, wherever it is written. A bundled file is read as before.
func TestBundledOnlyKeys(t *testing.T) {
	const (
		fn     = "entries:\n- function: a.F\n  moves: none\n  "
		extend = "entries:\n- extend: a.F\n  add: {moves: [{from: arg0, to: result}]}\n  "
		cancel = "entries:\n- cancel: a.F\n  "
		noSink = "rules:\n- rule: x\n  pairs: [{pair: p, value_from: [{label: http.request}], used_as: [{label: sql.statement}]}]\n  "
		same   = "rules:\n- extend: x\n  add: {not_reported_when_checked: [html.escaped]}\n  "
		gone   = "rules:\n- cancel: x\n  "
	)
	model := func(body, line string) string { return head + body + line + "\n" }
	rules := func(body, line string) string { return body + line + "\n" }
	const signature, decision = "signature: func(string)", "decision: d1"
	for _, c := range []struct {
		name, data, user, bundled string
	}{
		{"signature of a function", model(fn, signature),
			`f.yaml:6: E-bundled-only: "signature" is only for bundled files`, ""},
		{"signature of an extend", model(extend, signature),
			`f.yaml:6: E-unknown-field: an entry has no key "signature"`, "f.yaml:4: E-user-only"},
		{"decision of a new row", model(fn, decision), `f.yaml:6: E-bundled-only: "decision" is only for bundled files`, ""},
		{"decision of a new rule", rules(noSink, decision), `f.yaml:4: E-bundled-only`, ""},
		{"decision of a cancel row", model(cancel, decision), `f.yaml:5: E-bundled-only`, "f.yaml:4: E-user-only"},
		{"decision of a cancel rule", rules(gone, decision), `f.yaml:3: E-bundled-only`, "f.yaml:2: E-user-only"},
		{"decision of an extend row", model(extend, decision), `f.yaml:6: E-bundled-only`, "f.yaml:4: E-user-only"},
		{"decision of an extend rule", rules(same, decision), `f.yaml:4: E-bundled-only`, "f.yaml:2: E-user-only"},
	} {
		for _, side := range []struct {
			bundled bool
			want    string
		}{{false, c.user}, {true, c.bundled}} {
			got := ""
			if _, err := Load([]File{{Name: "f.yaml", Data: []byte(c.data), Bundled: side.bundled}}); err != nil {
				got = err.Error()
			}
			if (side.want == "") != (got == "") || !strings.HasPrefix(got, side.want) {
				t.Errorf("%s, bundled %t: got %q, want %q", c.name, side.bundled, got, side.want)
			}
		}
	}
}
