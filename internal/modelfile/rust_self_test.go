package modelfile

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A model file of Rust counts self as arg0, as a rule file with self_first does, and reads recv as arg0.
func TestRustCountsSelfAsArg0(t *testing.T) {
	const head = "model: a/b\nlanguage: rust\n"
	const entries = `entries:
- function: a::T::read
  value_from: [{label: http.request, at: arg0}]
- function: a::T::fill
  moves: [{from: SELF, to: result}, {from: arg1, to: SELF.content}]
  adds_check: [{label: checked.for_every_rule, at: result}]
- function: a::T::each
  callbacks: [{function_at: arg1, value_from: [{label: http.request, at: arg0}]}]
- function: a::T::run
  calls: [{function_at: arg1, with: [SELF], return_to: SELF}]
- function: a::T::exec
  used_as: [{label: sql.statement, at: SELF}]
`
	const current = `ruleset: a/b
self_first: true
sources:
- {kind: callback_param, symbol: "a::T::each", operand: 1, from: 0, to: 0, labels: [user_input]}
- {symbol: "a::T::read", out: [0], labels: [user_input]}
sanitizers: [{symbol: "a::T::fill", drops: ["*"], flows: [{from: arg0, to: result}]}]
propagators:
- {symbol: "a::T::fill", flows: [{from: arg1, to: arg0.content}]}
- {symbol: "a::T::run", calls: [{fn: arg1, with: [arg0], ret: arg0}]}
`
	rule := oneRule(everySource, sqlUse, "")
	for _, self := range []string{"arg0", "recv"} {
		t.Run(self, func(t *testing.T) {
			files := codeCase{"m.yaml", head + strings.ReplaceAll(entries, "SELF", self), "bundled-rules.yaml", rule}
			same(t, files, current)
			// same leaves the sinks out
			rs, err := lower(t, files, "m.yaml", Options{})
			if err != nil {
				t.Fatal(err)
			}
			want := []model.Sink{{Symbol: "a::T::exec", Args: []int{0}, Category: "sql"}}
			for i := range rs.Sinks {
				rs.Sinks[i].Provenance = model.Provenance{}
				rs.Sinks[i].UsersUse = false
			}
			if !reflect.DeepEqual(rs.Sinks, want) {
				t.Errorf("sinks: got %+v, want %+v", rs.Sinks, want)
			}
		})
	}
}

// A function that is called can be named recv too: it is the same operand as arg0.
func TestRustCallsSelf(t *testing.T) {
	const current = "ruleset: a/b\nself_first: true\npropagators: [{symbol: \"a::T::call\", calls: [{fn: arg0, with: [arg1]}]}]\n"
	for _, self := range []string{"arg0", "recv"} {
		same(t, codeCase{"m.yaml", "model: a/b\nlanguage: rust\nentries:\n- function: a::T::call\n  calls: [{function_at: " + self + ", with: [arg1]}]\n"}, current)
	}
}

// A callback has no self: recv is no position of what it receives, in Rust as in the other languages.
func TestRustCallbackHasNoRecv(t *testing.T) {
	c := codeCase{"m.yaml", "model: a/b\nlanguage: rust\nentries:\n- function: a::f\n" +
		"  callbacks: [{function_at: arg1, value_from: [{label: http.request, at: recv}]}]\n"}
	_, err := Load(c.files())
	var errs Errors
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Code != CodePosition {
		t.Errorf("Load = %v, want one %s", err, CodePosition)
	}
}

// The rule of a parameter counts self as arg0, and `recv` is read as arg0 there too.
func TestRustParameterCountsSelf(t *testing.T) {
	for _, self := range []string{"arg0", "recv"} {
		rs, err := lower(t, codeCase{"m.yaml", "model: a/b\nlanguage: rust\nentries:\n- function: a::T::read\n" +
			"  value_from: [{label: http.request, at: " + self + ", as: parameter}]\n"}, "m.yaml", Options{})
		if err != nil {
			t.Fatal(err)
		}
		if len(rs.Sources) != 1 || rs.Sources[0].Kind != model.KindParam || !rs.Sources[0].ArgsCountRecv ||
			!slices.Equal(rs.Sources[0].Params, []int{0}) {
			t.Errorf("%s: %+v", self, rs.Sources)
		}
	}
}
