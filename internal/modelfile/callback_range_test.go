package modelfile

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/testutil"
)

const callbackRangePackage = "example.com/cases/cases/callbackrange"

// callbackRow is a row of the function of the case that calls what it is given, with the items written.
func callbackRow(items ...string) string {
	return "callbacks:\n  - {function_at: arg0, value_from: [" + strings.Join(items, ", ") + "]}\n"
}

func received(label, at string) string { return "{label: " + label + ", at: " + at + "}" }

// Which parameters of the functions that are given to a function are sources, by where the row says the values are.
func TestCallbackArgumentRanges(t *testing.T) {
	prog, err := goir.Load(testutil.Testdata(), []string{"./cases/callbackrange"}, gossa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(prog.LoadErrors) != 0 {
		t.Fatalf("load errors: %v", prog.LoadErrors)
	}
	code, err := goir.Extract(prog, goir.Options{All: true})
	if err != nil {
		t.Fatal(err)
	}
	// sources are "function parameter label" for each source that the rows of the files make
	sources := func(t *testing.T, c codeCase) []string {
		t.Helper()
		// the row is of the first file; a second one extends it
		rs, err := lower(t, c, c[0], Options{})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		rules := model.Merge(rs)
		rules.ExpandInstances(code.InstancesWithCanonical())
		res := sites.Enumerate(ir.MemSource(code), goir.NewTexts(prog), rules)
		for _, s := range res.Sites {
			if s.Role != sites.RoleSource {
				continue
			}
			name := string(s.IR.Func.ID)[strings.LastIndex(string(s.IR.Func.ID), ".")+1:]
			for _, l := range s.Labels {
				out = append(out, name+" "+strconv.Itoa(s.IR.Param)+" "+l)
			}
		}
		slices.Sort(out)
		return slices.Compact(out)
	}
	// from is what a row that starts at the argument n makes sources of
	from := func(n int, label string) []string {
		var out []string
		for _, f := range []struct {
			name  string
			arity int
		}{{"none", 0}, {"one", 1}, {"two", 2}, {"three", 3}, {"twelve", 12}} {
			for i := n; i < f.arity; i++ {
				out = append(out, f.name+" "+strconv.Itoa(i)+" "+label)
			}
		}
		slices.Sort(out)
		return out
	}
	entry := "entries:\n- function: " + callbackRangePackage + ".Handle\n  "
	model := func(items ...string) codeCase {
		return userModel(entry + "moves: none\n  " + callbackRow(items...))
	}
	http, cli := "http.request", "file.content"
	both := func(a, b []string) []string {
		out := append(a, b...)
		slices.Sort(out)
		return out
	}
	// the labels as the analysis calls them
	user := currentNames[RoleSource][http]
	argument := currentNames[RoleSource][cli]
	if user == "" || argument == "" || user == argument {
		t.Fatalf("labels %q and %q, want two names", user, argument)
	}
	first := func(label string) []string {
		return slices.DeleteFunc(from(0, label), func(s string) bool { return !strings.Contains(s, " 0 ") })
	}
	for _, tc := range []struct {
		name string
		c    codeCase
		want []string
	}{
		{"args", model(received(http, "args")), from(0, user)},
		{"from the first", model(received(http, "arg0...")), from(0, user)},
		{"from the second", model(received(http, "arg1...")), from(1, user)},
		{"from the fourth", model(received(http, "arg3...")), from(3, user)},
		{"from the eleventh", model(received(http, "arg10...")), from(10, user)},
		{"beyond every function", model(received(http, "arg12...")), nil},
		{"the first beside the rest", model(received(cli, "arg0"), received(http, "arg1...")), both(first(argument), from(1, user))},
		{"added by extend", codeCase{"bundled.yaml", head + entry + "moves: none\n", "m.yaml",
			head + "entries:\n- extend: " + callbackRangePackage + ".Handle\n  add:\n    " +
				"callbacks: [{function_at: arg0, value_from: [" + received(http, "arg1...") + "]}]\n"}, from(1, user)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := sources(t, tc.c); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("sources:\n got %v\nwant %v", got, tc.want)
			}
		})
	}
}

// A range of arguments that is written wrong, or where nothing reads one, is refused with its line.
func TestCallbackArgumentRangeRefused(t *testing.T) {
	const callback = "callbacks: [{function_at: arg0, value_from: [{label: http.request, at: '%s'}]}]"
	const notPosition = "not a position"
	const elsewhere = "read only in callbacks[].value_from[].at"
	rows := []struct{ row, says string }{}
	add := func(format, at, says string) {
		rows = append(rows, struct{ row, says string }{fmt.Sprintf(format, at), says})
	}
	for _, at := range []string{"args...", "recv...", "result...", "varargs...", "named.x...", "arg...", "arg1..", "arg1....", "arg1.Field...", "arg1...Field", "arg1...[]", "arg01..."} {
		add(callback, at, notPosition)
	}
	for _, format := range []string{
		"moves: [{from: '%s', to: result}]",
		"moves: [{from: arg0, to: '%s'}]",
		"used_as: [{label: sql.statement, at: '%s'}]",
		"calls: [{function_at: '%s'}]",
		"calls: [{function_at: arg0, with: ['%s']}]",
		"calls: [{function_at: arg0, with: [arg1], return_to: '%s'}]",
		"value_from: [{label: http.request, at: '%s'}]",
		"moves: [{from: arg0, to: result}]\n  adds_check: [{label: html.escaped, at: '%s'}]",
		"callbacks: [{function_at: '%s', value_from: [{label: http.request, at: arg0}]}]",
	} {
		add(format, "arg1...", elsewhere)
	}
	for _, language := range []string{"go", "rust"} {
		for _, c := range rows {
			row := "entries:\n- function: a.F\n  " + c.row + "\n"
			// the row that is wrong is the last line of the file
			file := "model: a/b\nlanguage: " + language + "\n" + row
			line := fmt.Sprintf("m.yaml:%d:", strings.Count(file, "\n"))
			for who, files := range map[string]codeCase{"user": {"m.yaml", file}, "bundled": {"bundled.yaml", file}} {
				got := loadText(t, files)
				want := line
				if who == "bundled" {
					want = strings.Replace(line, "m.yaml", "bundled.yaml", 1)
				}
				if !strings.Contains(got, string(CodePosition)) || !strings.Contains(got, c.says) ||
					!strings.Contains(got, want) || strings.Count(got, "E-") != 1 {
					t.Errorf("%s %s %q: got %q, want one %s at %s that says %q", language, who, c.row, got, CodePosition, want, c.says)
				}
			}
		}
	}
	// the same in what extend adds
	got := loadText(t, userModel("entries:\n- extend: a.F\n  add:\n    "+fmt.Sprintf(callback, "args...")+"\n"))
	if !strings.Contains(got, string(CodePosition)) || !strings.Contains(got, "m.yaml:6:") || !strings.Contains(got, notPosition) {
		t.Errorf("extend: got %q, want %s at m.yaml:6", got, CodePosition)
	}
}
