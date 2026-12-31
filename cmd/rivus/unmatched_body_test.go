package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A `moves: none` of a function of the project whose body is read takes no flow of the body away in a direct call, and is
// listed in summary.unmatched_rules with body_read. A row that moves or calls something adds it to the body, a row of a
// dependency stands for its body, and a function that `bodies` leaves out has no body: none of those is listed.
func TestUnmatchedBodyRead(t *testing.T) {
	t.Parallel()
	rows := []struct{ name, row string }{
		{"none", "  moves: none\n"},
		{"list", "  moves: [{from: arg0, to: result}]\n"},
		{"calls", "  calls: [{function_at: arg0}]\n"},
	}
	const use = "  used_as: [{label: file.path, at: arg0}]\n"
	for lang, prefix := range map[string]string{"go": "example.com/q/lib.", "dart": "package:q/lib.dart#", "rust": "q::lib::"} {
		t.Run(lang, func(t *testing.T) {
			t.Parallel()
			head := "language: " + lang + "\n"
			own, ext := "entries:\n", "entries:\n"
			var replaced, funcs, called, want []string
			fn := func(id, symbol string, dep bool) {
				funcs = append(funcs, fmt.Sprintf(`{"kind":"func","func":{"id":%q,"symbol":%q,"dep":%t,"locals":[{"class":"string"}],"blocks":[{"id":0,"instrs":[],"term":{"kind":"return"}}],"roots":[0]}}`, id, symbol, dep))
			}
			body := func(name string, dep bool) { fn(name, name, dep) }
			for _, kind := range []string{"own", "dep", "unread"} {
				for _, inBodies := range []bool{false, true} {
					for _, r := range rows {
						for _, used := range []bool{false, true} {
							name := fmt.Sprintf("%s%s_%s_%t_%t", prefix, kind, r.name, inBodies, used)
							own += "- function: \"" + name + "\"\n" + r.row
							if used {
								own += use
							}
							if inBodies {
								replaced = append(replaced, fmt.Sprintf("{function: %q}", name))
							}
							if kind != "unread" {
								body(name, kind == "dep")
							}
							called = append(called, name)
							if kind == "own" && r.name == "none" && !inBodies {
								want = append(want, "own.yaml propagator "+name+" body_read")
							}
						}
					}
				}
			}
			// the wrappers of a method value and of a method expression have the symbol of the method and stay in the program
			// when `bodies` leaves the method out: they are not its body
			for name, suffix := range map[string]string{"own_none_true_false": "$bound", "own_none_true_true": "$thunk"} {
				fn(prefix+name+suffix, prefix+name, false)
			}
			// what else is beside a `moves: none` of a function of the project: a list of numbers, or what an extend adds, is
			// something the row adds; a reorder is not a move
			for _, f := range []struct {
				name, row, add string
				listed         bool
			}{
				{"numeric", "  moves: none\n  numeric_moves: [{from: arg0, to: result}]\n", "", false},
				{"extendedCalls", "  moves: none\n", "{calls: [{function_at: arg0}]}", false},
				{"extendedUse", "  moves: none\n", "{used_as: [{label: file.path, at: arg0}]}", true},
				{"reorders", "  moves: none\n  reorders: true\n", "", true},
				{"sourced", "  moves: none\n  value_from: [{label: http.request, at: result}]\n", "", true},
				{"useOnly", use, "", false},
			} {
				name := prefix + f.name
				own += "- function: \"" + name + "\"\n" + f.row
				if f.add != "" {
					ext += "- extend: \"" + name + "\"\n  add: " + f.add + "\n"
				}
				body(name, false)
				called = append(called, name)
				if f.listed {
					want = append(want, "own.yaml propagator "+name+" body_read")
				}
			}
			// a row that names the function through an alias of the program is the same row
			own += "- function: \"" + prefix + "public\"\n  moves: none\n"
			body(prefix+"defined", false)
			called = append(called, prefix+"defined")
			want = append(want, "own.yaml propagator "+prefix+"public body_read")
			var instrs, locals []string
			for i, name := range called {
				locals = append(locals, `{"class":"string"}`)
				instrs = append(instrs, fmt.Sprintf(`{"op":"call","dsts":[%d],"args":[0],"callee":{"kind":"static","func":%q,"symbol":%q}}`, i, name, name))
			}
			main := fmt.Sprintf(`{"kind":"func","func":{"id":"%smain","locals":[%s],"blocks":[{"id":0,"instrs":[%s],"term":{"kind":"return"}}],"roots":[0]}}`, prefix, strings.Join(locals, ","), strings.Join(instrs, ","))
			dir := t.TempDir()
			writeTree(t, dir, map[string]string{
				"p.jsonl":  `{"schema_version":"rivus.ir/12"}` + "\n" + fmt.Sprintf(`{"kind":"type_alias","type_alias":{"name":"%[1]spublic","target":"%[1]sdefined"}}`, prefix) + "\n" + strings.Join(append(funcs, main), "\n") + "\n",
				"own.yaml": "model: test/own\n" + head + "bodies:\n  replaced_by_rows: [" + strings.Join(replaced, ", ") + "]\n" + own,
				"ext.yaml": "model: test/ext\n" + head + ext,
			})
			got, stderr := atRules(t, dir, "-ir", "p.jsonl", "-rules", "own.yaml", "-rules", "ext.yaml")
			got = slices.DeleteFunc(got, func(s string) bool { return !strings.HasSuffix(s, " body_read") })
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("body_read rows =\n%s\nwant\n%s\nstderr:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"), stderr)
			}
			line := fmt.Sprintf("%d row(s) of your model or rule files say `moves: none` of a function of the project whose body is read", len(want))
			if !strings.Contains(stderr, line) {
				t.Errorf("stderr does not say %q:\n%s", line, stderr)
			}
		})
	}
}
