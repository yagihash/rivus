package modelfile

import (
	"fmt"
	"go/types"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// oneImpl is a program in which (*a.T).M, and nothing else, implements (a.I).M.
type oneImpl struct{}

func (oneImpl) Implementations(symbol string) ([]string, error) {
	if symbol == "(a.I).M" {
		return []string{"(*a.T).M"}, nil
	}
	return nil, nil
}
func (oneImpl) PackagePaths() []string          { return nil }
func (oneImpl) TypesPackages() []*types.Package { return nil }
func (oneImpl) CallsFunction(string) bool       { return false }

// The rules that ask for the uses of the rows below: each label of a use has its rule.
const twoUses = "rules:\n" +
	"- rule: sql\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: sql.statement}]}]\n" +
	"- rule: path\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, used_as: [{label: file.path}]}]\n"

// fitted is what the rows of the files say of the implementation (*a.T).M, one line for each fact.
func fitted(t *testing.T, files codeCase, o Options, more ...*model.RuleSet) []string {
	t.Helper()
	l, _, err := layer(t, files, o)
	if err != nil {
		t.Fatal(err)
	}
	var sets []*model.RuleSet
	for _, f := range l.Files {
		if f.Out != "" {
			continue
		}
		rs, err := l.RuleSet(f.FileID)
		if err != nil {
			t.Fatal(err)
		}
		sets = append(sets, rs)
	}
	r := model.Merge(append(sets, more...)...)
	if _, err := r.Fit(&ir.Program{}, oneImpl{}, 0); err != nil {
		t.Fatal(err)
	}
	const sym = "(*a.T).M"
	var out []string
	flows := func(kind string, fs []model.Flow) {
		for _, f := range fs {
			out = append(out, fmt.Sprintf("%s %s>%s", kind, f.From, f.To))
		}
	}
	for _, p := range r.Propagators[sym] {
		flows("move", p.Flows)
		if p.Pure {
			out = append(out, "moves none")
		}
		if p.ReadsBody {
			out = append(out, "reads body")
		}
	}
	for _, s := range r.Sanitizers[sym] {
		flows("checked "+strings.Join(s.Adds, ",")+" move", s.Flows)
	}
	for _, s := range r.Sinks[sym] {
		out = append(out, fmt.Sprintf("used %s %v", s.Category, s.Args))
	}
	for _, s := range r.CallSources[sym] {
		out = append(out, fmt.Sprintf("result %v %v", s.Labels, s.Out))
	}
	for _, s := range r.ParamFuncs[sym] {
		if len(s.Labels) > 0 && !s.Overridden(r.ParamFuncs[sym], true, 1) {
			out = append(out, fmt.Sprintf("parameter %v %v", s.Labels, s.Params))
		}
	}
	if r.Replacing(sym) != nil {
		out = append(out, "body replaced")
	}
	slices.Sort(out)
	return out
}

func ifaceRow(says string) string {
	return "- function: (a.I).M\n  match: implementations\n  " + says + "\n"
}
func ownImplRow(says string) string {
	return "- function: (*a.T).M\n  " + says + "\n"
}

// matchFiles are the row of the interface method in a user's file, and the row of the implementation itself, if any, in a
// bundled file or in another user's one.
func matchFiles(iface, own string, bundledOwn bool) codeCase {
	files := codeCase{"bundled-rules.yaml", twoUses, "m.yaml", userHead + "entries:\n" + ifaceRow(iface)}
	switch {
	case own == "":
	case bundledOwn:
		files = append(files, "bundled.yaml", head+"entries:\n"+ownImplRow(own))
	default:
		files = append(files, "n.yaml", "model: e/f\nlanguage: go\nentries:\n"+ownImplRow(own))
	}
	return files
}

// besideMatch is a case of the table of which file wins with the row of the implementation in a user's file, and also in a
// bundled one.
func besideMatch(iface, own string, facts ...string) precedenceCase {
	return precedenceCase{files: matchFiles(iface, own, false), also: matchFiles(iface, own, true), facts: facts}
}

// The row of a method itself wins over the copy of a `match: implementations` row, one kind of fact at a time (moves and
// checks, uses, what a call gives, parameters), whether the method's row is bundled or a user's.
func TestMatchImplementationsBesideTheOwnRow(t *testing.T) {
	const (
		move      = "moves: [{from: arg0, to: result}]"
		otherMove = "moves: [{from: arg1, to: result}]"
		none      = "moves: none"
		checked   = move + "\n  adds_check: [{label: html.escaped, at: result}]"
		used      = "used_as: [{label: sql.statement, at: arg0}]"
		otherUsed = "used_as: [{label: file.path, at: arg1}]"
		result    = "value_from: [{label: http.request, at: result}]"
		otherRes  = "value_from: [{label: file.content, at: result}]"
		argument  = "value_from: [{label: http.request, at: arg0}]"
		param     = "value_from: [{label: http.request, at: arg0, as: parameter}]"
		otherPar  = "value_from: [{label: file.content, at: arg0, as: parameter}]"
		nothing   = "value_from: none"
	)
	lines := func(s ...string) []string { return s }
	moved, checkedMove := lines("move arg0>result"), lines("checked html_escaped move arg0>result")
	usedSQL, usedPath := lines("used sql [0]"), lines("used path [1]")
	fromRequest, fromFile := lines("result [user_input] []"), lines("result [file_content] []")
	parRequest, parFile := lines("parameter [user_input] [0]"), lines("parameter [file_content] [0]")
	for _, c := range []struct {
		name, iface, own string
		want             []string
	}{
		{"a move, no row", move, "", moved},
		{"a move, the same", move, move, moved},
		{"a move, another", move, otherMove, lines("move arg1>result")},
		{"a move, none", move, none, lines("moves none")},
		{"a move, a check", move, checked, checkedMove},
		{"none, no row", none, "", lines("moves none")},
		{"none, the same", none, none, lines("moves none")},
		{"none, a move", none, move, moved},
		{"none, a check", none, checked, checkedMove},
		{"a check, no row", checked, "", checkedMove},
		{"a check, the same", checked, checked, checkedMove},
		{"a check, the move unchecked", checked, move, moved},
		{"a check, none", checked, none, lines("moves none")},
		{"a use, no row", used, "", usedSQL},
		{"a use, the same", used, used, usedSQL},
		{"a use, another", used, otherUsed, usedPath},
		{"a result, no row", result, "", fromRequest},
		{"a result, the same", result, result, fromRequest},
		{"a result, another", result, otherRes, fromFile},
		{"a result, an argument filled", result, argument, lines("result [user_input] [0]")},
		{"a result, none", result, nothing, nil},
		{"an argument filled, a result", argument, otherRes, fromFile},
		{"a parameter, no row", param, "", parRequest},
		{"a parameter, the same", param, param, parRequest},
		{"a parameter, another", param, otherPar, parFile},
		{"a parameter, none", param, nothing, nil},
		// a row says nothing of the kinds that it does not have
		{"a move beside a use", move, used, slices.Concat(moved, usedSQL)},
		{"a use beside a move", used, move, slices.Concat(moved, usedSQL)},
		{"a check beside a result", checked, result, slices.Concat(checkedMove, fromRequest)},
		{"a result beside a move", result, move, slices.Concat(moved, fromRequest)},
		{"a result beside a parameter", result, param, slices.Concat(parRequest, fromRequest)},
		{"a parameter beside a result", param, result, slices.Concat(parRequest, fromRequest)},
	} {
		for _, bundled := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, bundled %t", c.name, bundled), func(t *testing.T) {
				want := slices.Sorted(slices.Values(c.want))
				if got := fitted(t, matchFiles(c.iface, c.own, bundled), Options{}); !slices.Equal(got, want) {
					t.Errorf("got %q, want %q", got, want)
				}
			})
		}
	}
}

// A rule that names the implementation by its function is not a row of the method: its use adds up with the copy, as it
// adds up with the row of the method itself.
func TestMatchImplementationsBesideARuleThatNamesTheMethod(t *testing.T) {
	files := matchFiles("used_as: [{label: sql.statement, at: arg0}]", "", false)
	files = append(files, "r.yaml", "rules:\n- extend: path\n  add: {to_pair: {input: {used_as: [{function: (*a.T).M, at: arg1}]}}}\n")
	if got, want := fitted(t, files, Options{}), []string{"used path [1]", "used sql [0]"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// What `bodies` says is not part of a row: it stays where the copy of the row does not.
func TestMatchImplementationsKeepsTheBodiesSetting(t *testing.T) {
	const move = "moves: [{from: arg0, to: result}]"
	for key, line := range map[string]string{"replaced_by_rows": "body replaced", "read_anyway": "reads body"} {
		t.Run(key, func(t *testing.T) {
			files := codeCase{"bundled-rules.yaml", twoUses,
				"m.yaml", userHead + "bodies: {" + key + ": [{function: (a.I).M}]}\nentries:\n" + ifaceRow(move),
				"n.yaml", "model: e/f\nlanguage: go\nentries:\n" + ownImplRow("moves: [{from: arg1, to: result}]")}
			got := fitted(t, files, Options{})
			if !slices.Contains(got, line) || slices.Contains(got, "move arg0>result") {
				t.Errorf("got %q, want %q and no move of the copy", got, line)
			}
		})
	}
}

// The source that a query adds for a symbol is not a row of the method: it adds up with the copy.
func TestMatchImplementationsBesideAQueriedSource(t *testing.T) {
	files := matchFiles("value_from: [{label: http.request, at: result}]", "", false)
	queried := &model.RuleSet{Origin: "query", From: model.FromQuery,
		Sources: []model.Source{{Kind: model.KindCallResult, Symbol: "(*a.T).M", Labels: []string{"queried"}}}}
	got := fitted(t, files, Options{}, queried)
	if want := []string{"result [queried] []", "result [user_input] []"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
