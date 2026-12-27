package modelfile

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
)

// Every cell of the table of testdata/errors.md on `at` of a rule's use: a function of Rust is refused at `recv`, with a
// line that says arg0, and Go and Dart take the receiver as before. It is the same in the pairs of an extend.
func TestRuleUseAtReceiver(t *testing.T) {
	doc, err := os.ReadFile("testdata/errors.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile("(?m)^\\| `([^`]+)` \\| (ok|E-[a-z-]+) \\| (ok|E-[a-z-]+) \\| (ok|E-[a-z-]+) \\|$").FindAllStringSubmatch(string(doc), -1)
	if len(rows) != 5 {
		t.Fatalf("the table has %d rows, want 5", len(rows))
	}
	functions := []string{"a::T::run", "example.com/a.T.Run", "package:a/a.dart#T.run"}
	const base = "- rule: sql\n  pairs: [{pair: input, value_from: " + everySource + ", used_as: [{label: sql.statement}]}]\n"
	for _, row := range rows {
		at := row[1]
		for i, function := range functions {
			want := row[2+i]
			use := "[{function: \"" + function + "\", at: \"" + at + "\"}]"
			extend := func(add string) codeCase {
				return codeCase{"bundled-rules.yaml", "rules:\n" + base,
					"r.yaml", "rules:\n- extend: sql\n  add:\n    " + add + "\n"}
			}
			for name, files := range map[string]codeCase{
				"rule":    userRules("- rule: sql\n  pairs:\n  - {pair: input, value_from: " + everySource + ", used_as: " + use + "}\n"),
				"pairs":   extend("pairs:\n    - {pair: more, value_from: " + everySource + ", used_as: " + use + "}"),
				"to_pair": extend("to_pair:\n      input: {used_as: " + use + "}"),
			} {
				t.Run(name+"/"+function+"/"+at, func(t *testing.T) {
					if want == "ok" {
						rs, err := lower(t, files, "r.yaml", Options{})
						if err != nil {
							t.Fatal(err)
						}
						if len(rs.Sinks) != 1 || rs.Sinks[0].Symbol != function {
							t.Errorf("sinks = %+v, want one of %s", rs.Sinks, function)
						}
						return
					}
					// a refusal comes from the load, or for the whole receiver of Go and Dart from the lowering
					l, _, err := layer(t, files, Options{})
					if err == nil {
						_, err = l.RuleSet(files.id("r.yaml"))
					}
					var es Errors
					if !errors.As(err, &es) || len(es) != 1 {
						t.Fatalf("err = %v, want one %s", err, want)
					}
					e := es[0]
					rust := strings.HasPrefix(function, "a::")
					if string(e.Code) != want || e.File != "r.yaml" || rust != strings.Contains(e.Error(), "arg0 in place of recv") {
						t.Errorf("got %q, want %s in r.yaml, saying arg0: %v", e, want, rust)
					}
					// the line of `at`, which these files write on the line of the function
					content := files[len(files)-1]
					if line := 1 + strings.Count(content[:strings.Index(content, function)], "\n"); rust && e.Line != line {
						t.Errorf("got %q, want line %d", e, line)
					}
				})
			}
		}
	}
}
