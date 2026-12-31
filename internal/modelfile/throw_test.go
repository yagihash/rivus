package modelfile

import (
	"strings"
	"testing"
)

// `throw` and `throw.name` are read as the `to` of a flow in Go and Dart, and refused with their line everywhere else.
func TestThrowPosition(t *testing.T) {
	load := func(language, row string) error {
		_, err := Load([]File{{Name: "m.yaml", Data: []byte("model: example/throw\nlanguage: " + language +
			"\nentries:\n  - function: a.F\n    " + row + "\n")}})
		return err
	}
	for _, language := range []string{"go", "dart"} {
		for _, row := range []string{
			"moves: [{from: arg0, to: throw}]",
			"moves: [{from: arg0, to: throw.source, approximate: in part}]",
			`moves: [{from: arg0, to: 'throw."value"'}]`,
			"moves: [{from: arg0, to: throw, bare: true}]",
			"numeric_moves: [{from: arg0, to: throw}]",
		} {
			if err := load(language, row); err != nil {
				t.Errorf("%s %s: %v", language, row, err)
			}
		}
	}
	for _, c := range []struct{ language, row, why string }{
		{"rust", "moves: [{from: arg0, to: throw}]", "Rust has no exception"},
		{"rust", "numeric_moves: [{from: arg0, to: throw.source}]", "Rust has no exception"},
		{"dart", "moves: [{from: throw, to: result}]", "only from the `to`"},
		{"dart", "moves: [{from: throw.source, to: result}]", "only from the `to`"},
		{"dart", "used_as: [{at: throw, label: sql.statement}]", "only from the `to`"},
		{"dart", "calls: [{function_at: arg0, return_to: throw}]", "only from the `to`"},
		{"dart", "moves: [{from: arg0, to: throw.a.b}]", "one field"},
		{"dart", "moves: [{from: arg0, to: 'throw[]'}]", "one field"},
		{"dart", "moves: [{from: arg0, to: throw.value}]", "one field"},
		{"dart", "moves: [{from: arg0, to: throw.}]", "not a position"},
		{"dart", "moves: [{from: arg0, to: throw, keep_shape: true}]", "a flow to throw is a plain one"},
		{"dart", "moves: [{from: arg0, to: throw, same_shape: true}]", "a flow to throw is a plain one"},
		{"dart", "moves: [{from: arg0, to: throw, alias: true}]", "a flow to throw is a plain one"},
		{"go", "moves: [{from: arg0, to: throw, into_held: true}]", "a flow to throw is a plain one"},
		{"go", "moves: [{from: args, to: throw, error_operands: bare}]", "a flow to throw is a plain one"},
	} {
		err := load(c.language, c.row)
		if err == nil || !strings.Contains(err.Error(), c.why) || !strings.Contains(err.Error(), "m.yaml:5") {
			t.Errorf("%s %s: %v, want %q at line 5", c.language, c.row, err, c.why)
		}
	}
}
