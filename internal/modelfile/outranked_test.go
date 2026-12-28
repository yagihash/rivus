package modelfile

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// manyImpls is a program in which the methods named, and nothing else, implement (a.I).M.
type manyImpls struct {
	oneImpl
	methods []string
}

func (p manyImpls) Implementations(symbol string) ([]string, error) {
	if symbol == "(a.I).M" {
		return p.methods, nil
	}
	return nil, nil
}

// outranked is what the rows of match: implementations of the files lose in a program with the implementations impls, one
// line for each fact at each function, then one that says so for a row that lost a fact everywhere.
func outranked(t *testing.T, files codeCase, impls ...string) []string {
	t.Helper()
	l := layered(t, files, Options{})
	var sets []*model.RuleSet
	for _, f := range l.Files {
		if f.Out != "" {
			continue
		}
		rs, err := l.RuleSet(f.FileID)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case f.Bundled:
			rs.From = model.FromBuiltin
		case strings.HasPrefix(f.Name, "project"):
			rs.From = model.FromProject
		default:
			rs.From = model.FromUser
		}
		sets = append(sets, rs)
	}
	r := model.Merge(sets...)
	if _, err := r.Fit(&ir.Program{}, manyImpls{methods: impls}, 0); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, rs := range sets {
		for _, row := range r.Outranked(rs) {
			for _, f := range row.Functions {
				for _, lost := range f.Lost {
					out = append(out, fmt.Sprintf("%s %s to %s", f.Name, lost.Fact, lost.To))
				}
			}
			if row.MoreFunctions > 0 {
				out = append(out, fmt.Sprintf("%d more", row.MoreFunctions))
			}
			if row.LostEverywhere() {
				out = append(out, "everywhere")
			}
		}
	}
	return out
}

// What a user's row with match: implementations loses is said for each fact and function, with whose row won, and a row
// whose fact is in effect at no implementation is told apart.
func TestOutrankedRows(t *testing.T) {
	const (
		move    = "moves: [{from: arg0, to: result}]"
		checked = move + "\n  adds_check: [{label: html.escaped, at: result}]"
		used    = "used_as: [{label: sql.statement, at: arg0}]"
		result  = "value_from: [{label: http.request, at: result}]"
		none    = "moves: none"
		noValue = "value_from: none"
	)
	const t1, t2 = "(*a.T).M", "(*a.U).M"
	for _, c := range []struct {
		name string
		// match is what the row of the interface method says, own what the rows of the implementations say, other what
		// a row of an implementation says of another fact only.
		match, own, other string
		facts             []string
	}{
		{"moves", move, none, used, []string{"moves"}},
		{"used_as", used, "used_as: [{label: file.path, at: arg1}]", none, []string{"used_as"}},
		{"value_from", result, noValue, none, []string{"value_from"}},
		{"adds_check", checked, none, used, []string{"moves", "adds_check"}},
	} {
		for _, winner := range []string{"bundled", "user"} {
			for _, at := range []struct {
				name string
				own  []string // the implementations that have the row that wins
			}{{"some", []string{t1}}, {"all", []string{t1, t2}}, {"none", nil}} {
				t.Run(c.name+"/"+winner+"/"+at.name, func(t *testing.T) {
					rows := ""
					for _, sym := range []string{t1, t2} {
						says := c.other
						if slices.Contains(at.own, sym) {
							says = c.own
						}
						rows += "- function: " + sym + "\n  " + says + "\n"
					}
					file, header := "n.yaml", "model: e/f\nlanguage: go\n"
					if winner == "bundled" {
						file, header = "bundled.yaml", head
					}
					files := codeCase{"bundled-rules.yaml", twoUses, "m.yaml", userHead + "entries:\n" + ifaceRow(c.match), file, header + "entries:\n" + rows}
					var want []string
					for _, sym := range at.own {
						for _, fact := range c.facts {
							want = append(want, sym+" "+fact+" to "+winner)
						}
					}
					if at.name == "all" {
						want = append(want, "everywhere")
					}
					if got := outranked(t, files, t1, t2); !slices.Equal(got, want) {
						t.Errorf("got %q, want %q", got, want)
					}
				})
			}
		}
	}
}

// Where a parameter comes from is decided for each parameter, so a row can lose a part of what it says of them.
func TestOutrankedParameters(t *testing.T) {
	const sym = "(*a.T).M"
	param := func(at ...string) string {
		var items []string
		for _, a := range at {
			items = append(items, "{label: http.request, at: "+a+", as: parameter}")
		}
		return "value_from: [" + strings.Join(items, ", ") + "]"
	}
	lost := []string{sym + " value_from to user"}
	everywhere := append(slices.Clone(lost), "everywhere")
	for _, c := range []struct {
		name, match, own string
		want             []string
	}{
		{"the one parameter", param("arg0"), param("arg0"), everywhere},
		{"one of two parameters", param("arg0", "arg1"), param("arg0"), lost},
		{"another parameter", param("arg1"), param("arg0"), nil},
		{"the row says none", param("arg0"), "value_from: none", everywhere},
		{"the match row says none, the own row a parameter", "value_from: none", param("arg0"), lost},
		{"the match row says none, the own row a result", "value_from: none", "value_from: [{label: http.request, at: result}]", everywhere},
		{"both say none", "value_from: none", "value_from: none", everywhere},
		{"the match row says none, the own row moves", "value_from: none", "moves: none", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := outranked(t, matchFiles(c.match, c.own, false), sym); !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// The rows of the project are the user's too, and only the first functions of a row are named.
func TestOutrankedRowsOfTheUser(t *testing.T) {
	const move, none = "moves: [{from: arg0, to: result}]", "moves: none"
	const sym = "(*a.T).M"
	project := codeCase{"project.yaml", userHead + "entries:\n" + ifaceRow(move), "bundled.yaml", head + "entries:\n" + ownImplRow(none)}
	if got, want := outranked(t, project, sym), []string{sym + " moves to bundled", "everywhere"}; !slices.Equal(got, want) {
		t.Errorf("project: got %q, want %q", got, want)
	}
	var impls []string
	rows := ""
	for i := range 22 {
		impls = append(impls, fmt.Sprintf("(*a.T%02d).M", i))
		rows += "- function: " + impls[i] + "\n  " + none + "\n"
	}
	got := outranked(t, codeCase{"m.yaml", userHead + "entries:\n" + ifaceRow(move), "n.yaml", "model: e/f\nlanguage: go\nentries:\n" + rows}, impls...)
	if len(got) != 22 || got[0] != impls[0]+" moves to user" || got[19] != impls[19]+" moves to user" || got[20] != "2 more" {
		t.Errorf("22 implementations: got %q", got)
	}
}
