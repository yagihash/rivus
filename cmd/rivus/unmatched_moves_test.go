package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A row that only says how values pass through a function (moves, numeric_moves, calls) is in summary.unmatched_rules when the
// program does not have the name, in each language, as a `function:` of its own and as what an `extend` adds. A row that says a
// use or a source too is told of once. The rows of names that the program has, and the bundled rows, are not told of.
func TestUnmatchedMoves(t *testing.T) {
	t.Parallel()
	forms := []struct{ name, row, base string }{
		{"none", "moves: none", ""},
		{"list", "moves: [{from: arg0, to: result}]", ""},
		{"numeric", "moves: none; numeric_moves: [{from: arg0, to: result}]", "moves: none"},
		{"calls", "calls: [{function_at: arg0}]", ""},
		{"reorders", "moves: none; reorders: true", "moves: none"},
	}
	// what an extend adds where the base row already says `moves: none`
	alone := map[string]string{"numeric": "numeric_moves: [{from: arg0, to: result}]", "reorders": "reorders: true"}
	const use = "used_as: [{label: file.path, at: arg0}]"
	for lang, prefix := range map[string]string{"go": "example.com/q/lib.", "dart": "package:q/lib.dart#", "rust": "q::lib::"} {
		t.Run(lang, func(t *testing.T) {
			t.Parallel()
			head := "language: " + lang + "\nentries:\n"
			own, base, ext := "model: test/own\n"+head, "model: test/base\n"+head, "model: test/ext\n"+head
			var called, want []string
			add := func(out *string, key, name, row string) {
				*out += fmt.Sprintf("- %s: %q\n", key, name)
				if key == "extend" {
					*out += "  add: {" + strings.ReplaceAll(row, "; ", ", ") + "}\n"
					return
				}
				for _, item := range strings.Split(row, "; ") {
					*out += "  " + item + "\n"
				}
			}
			for _, f := range forms {
				for _, has := range []bool{true, false} {
					end := "Gone"
					if has {
						end = "Here"
					}
					newName, extName := prefix+f.name+end, prefix+f.name+"Ext"+end
					baseRow, extRow := use, f.row
					if f.base != "" {
						baseRow, extRow = f.base, alone[f.name]
					}
					add(&own, "function", newName, f.row)
					add(&base, "function", extName, baseRow)
					add(&ext, "extend", extName, extRow)
					if has {
						called = append(called, newName, extName)
						continue
					}
					baseRole := "sink"
					if f.base != "" {
						baseRole = "propagator"
					}
					want = append(want, "base.yaml "+baseRole+" "+extName, "ext.yaml propagator "+extName, "own.yaml propagator "+newName)
				}
			}
			// with a use or a source too, the row is told of as that and not a second time
			add(&own, "function", prefix+"used", "moves: none; "+use)
			add(&own, "function", prefix+"sourced", "moves: none; value_from: [{label: http.request, at: result}]")
			want = append(want, "own.yaml sink "+prefix+"used", "own.yaml source "+prefix+"sourced")
			if lang == "dart" {
				// a field row that is met, beside a row of a function of the same name that is not: the field is not the function
				add(&own, "field", prefix+"T.x", "value_from: [{label: http.request}]")
				add(&own, "function", prefix+"T.x", "moves: none")
				want = append(want, "own.yaml propagator "+prefix+"T.x")
				add(&own, "field", prefix+"T.y", "value_from: [{label: http.request}]")
				add(&own, "function", prefix+"T.y", "reads_config: true")
				want = append(want, "own.yaml config_read "+prefix+"T.y")
			}
			if lang == "go" {
				// an extend of a bundled row: the user's is told of, the bundled one is not
				add(&ext, "extend", "strings.ToLower", "moves: [{from: arg0, to: result}]")
				want = append(want, "ext.yaml propagator strings.ToLower")
			}

			// a function that is only passed as a value, or only a candidate of a call of a value, is one that the program has: a
			// row of it takes effect there
			passed, candidate := prefix+"passed", prefix+"candidate"
			add(&own, "function", passed, "moves: none")
			add(&own, "function", candidate, use)
			var instrs, locals []string
			for i, name := range called {
				locals = append(locals, `{"class":"other"}`)
				instrs = append(instrs, fmt.Sprintf(`{"op":"call","dsts":[%d],"args":[0],"callee":{"kind":"static","func":%q,"symbol":%q}}`, i, name, name))
			}
			for _, in := range []string{
				fmt.Sprintf(`{"op":"make_closure","dsts":[%d],"func":%q}`, len(called), passed),
				fmt.Sprintf(`{"op":"call","dsts":[%d],"args":[0],"callee":{"kind":"value","candidates":[%q]}}`, len(called)+1, candidate),
			} {
				instrs, locals = append(instrs, in), append(locals, `{"class":"other"}`)
			}
			if lang == "dart" {
				for _, field := range []string{"x", "y"} {
					instrs = append(instrs, fmt.Sprintf(`{"op":"field_load","dsts":[%d],"args":[0],"field":%q}`, len(locals), field))
					locals = append(locals, `{"class":"other"}`)
				}
				locals[0] = fmt.Sprintf(`{"class":"pointer","type":%q}`, prefix+"T")
			}
			dir := t.TempDir()
			writeTree(t, dir, map[string]string{
				"p.jsonl":  `{"schema_version":"rivus.ir/13"}` + "\n" + fmt.Sprintf(`{"kind":"func","func":{"id":"%smain","locals":[%s],"blocks":[{"id":0,"instrs":[%s],"term":{"kind":"return"}}],"roots":[0]}}`, prefix, strings.Join(locals, ","), strings.Join(instrs, ",")) + "\n",
				"own.yaml": own, "base.yaml": base, "ext.yaml": ext,
			})
			got, stderr := atRules(t, dir, "-ir", "p.jsonl", "-rules", "own.yaml", "-rules", "base.yaml", "-rules", "ext.yaml")
			slices.Sort(want)
			if !slices.Equal(got, want) {
				b, _ := json.MarshalIndent(got, "", " ")
				t.Errorf("unmatched_rules = %s, want %q\n%s", b, want, stderr)
			}
			if !strings.Contains(stderr, fmt.Sprintf("%d row(s) of your model or rule files met nothing", len(want))) || !strings.Contains(stderr, "moves "+prefix) {
				t.Errorf("stderr does not say them:\n%s", stderr)
			}
		})
	}
}
