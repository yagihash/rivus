package modelfile

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/packs"
)

// The sinks that the uses of a function make are the ones that model.Parse reads from the current form of the same.
func TestRuleSetOfAPlace(t *testing.T) {
	for _, c := range []struct {
		name    string
		at      []string
		current string // the keys of the current sink that say the positions
	}{
		{"a part", []string{"arg0.pushConfig.pushEndpoint"}, "parts: [{arg: 0, field: pushConfig.pushEndpoint}]"},
		{"two parts of one argument", []string{"arg0.view.query", "arg0.materializedView.query"},
			"parts: [{arg: 0, field: materializedView.query}, {arg: 0, field: view.query}]"},
		{"a part of an element", []string{"arg1[].SQL"}, `parts: [{arg: 1, field: "[].SQL"}]`},
		{"an element", []string{"arg1[]"}, `parts: [{arg: 1, field: "[]"}]`},
		{"a part of the receiver", []string{"recv.QueryConfig.Q"}, "parts: [{recv: true, field: QueryConfig.Q}]"},
		{"a field that is quoted", []string{`arg0."value"`}, "parts: [{arg: 0, field: value}]"},
		{"a whole argument and a part of another", []string{"arg0", "arg1.SQL"}, "args: [0], parts: [{arg: 1, field: SQL}]"},
		{"a named argument", []string{"named.body"}, "named: [body]"},
		{"named arguments and one by place", []string{"named.path", "arg1", "named.branch"}, "args: [1], named: [branch, path]"},
		{"a part of a named argument", []string{"named.request.url"}, "parts: [{named: request, field: url}]"},
		{"every argument, over the others", []string{"named.body", "args", "arg1.SQL", "varargs"}, "args: []"},
		{"the variadic arguments", []string{"arg0", "varargs"}, "args: [0], varargs: all"},
		{"some variadic arguments", []string{"vararg2", "vararg0"}, "varargs: [0, 2]"},
		{"all and one of the variadic arguments", []string{"vararg1", "varargs"}, "varargs: all"},
	} {
		t.Run(c.name, func(t *testing.T) {
			// the places are said by the row, by its label, or by the rule, by the function
			var byLabel, byName []string
			for _, at := range c.at {
				byLabel = append(byLabel, fmt.Sprintf("{label: sql.statement, at: '%s'}", at))
				byName = append(byName, fmt.Sprintf("{function: a.F, at: '%s'}", at))
			}
			current, err := model.Parse(strings.NewReader("ruleset: c\nsinks:\n- {symbol: a.F, category: sql, "+c.current+"}\n"), "c.yaml")
			if err != nil {
				t.Fatal(err)
			}
			for who, files := range map[string]codeCase{
				"row": ruled(oneRule(everySource, sqlUse, ""), "used_as: ["+strings.Join(byLabel, ", ")+"]\n"),
				// the row is there for another use, which no rule is about
				"rule": ruled(oneRule(everySource, strings.Join(byName, ", "), ""), "used_as: [{label: file.path, at: arg9}]\n"),
			} {
				rs, err := lower(t, files, "m.yaml", Options{})
				if err != nil {
					t.Fatal(err)
				}
				if got, want := positions(rs.Sinks), positions(current.Sinks); !reflect.DeepEqual(got, want) {
					t.Errorf("said by the %s: got %+v, want %+v", who, got, want)
				}
			}
		})
	}
}

// positions drops what does not come from the uses, and makes an empty list of arguments the same as none.
func positions(sinks []model.Sink) []model.Sink {
	out := slices.Clone(sinks)
	for i := range out {
		out[i].Provenance = model.Provenance{}
		if len(out[i].Args) == 0 {
			out[i].Args = nil
		}
	}
	return out
}

// Every position that a bundled sink has can be written in used_as, and comes back as the same parts of the call.
func TestPlacesOfTheBundledSinks(t *testing.T) {
	sets, err := builtin.Load()
	if err != nil {
		t.Fatal(err)
	}
	packed, err := packs.AllSets()
	if err != nil {
		t.Fatal(err)
	}
	var parts, named int
	for _, set := range append(sets, packed...) {
		for _, s := range set.Sinks {
			// the positions of s as used_as writes them
			var at []string
			for _, a := range s.Args {
				if s.Field == "" {
					at = append(at, fmt.Sprintf("arg%d", a))
				}
			}
			for _, n := range s.Named {
				if s.Field == "" {
					at = append(at, "named."+n)
				}
				named++
			}
			if s.WholeRecv() {
				at = append(at, "recv")
			}
			for _, k := range s.Varargs.Index {
				at = append(at, fmt.Sprintf("vararg%d", k))
			}
			if s.Varargs.All {
				at = append(at, "varargs")
			}
			for _, p := range s.PartList() {
				base := "recv"
				switch {
				case p.Named != "":
					base = "named." + p.Named
				case p.Arg != nil:
					base = fmt.Sprintf("arg%d", *p.Arg)
				}
				if !strings.HasPrefix(p.Field, "[]") {
					base += "."
				}
				at = append(at, base+p.Field)
				parts++
			}
			if len(at) == 0 {
				at = []string{"args"}
			}

			var places []sinkPlace
			for _, text := range at {
				p, code, why := parsePosition(text, slotUseAt)
				if code != "" {
					t.Fatalf("%s: %s: %s", s.Symbol, text, why)
				}
				place, why := placeOf(p)
				if why != "" {
					t.Fatalf("%s: %s: %s", s.Symbol, text, why)
				}
				places = append(places, place)
			}
			slices.SortFunc(places, comparePlaces)
			got, why := sinkAt(places)
			if why != "" {
				t.Fatalf("%s: %v: %s", s.Symbol, at, why)
			}
			if !slices.Equal(got.WholeArgs(8), sorted(s.WholeArgs(8))) || got.WholeRecv() != s.WholeRecv() ||
				!slices.Equal(partTexts(got), partTexts(s)) || !slices.Equal(sorted(got.Named), sorted(s.Named)) && s.Field == "" ||
				!reflect.DeepEqual(got.Varargs, s.Varargs) {
				t.Errorf("%s: %v: got %+v, want %+v", s.Symbol, at, got, s)
			}
		}
	}
	if parts == 0 || named == 0 {
		t.Errorf("%d parts and %d named arguments were read: the bundled sinks have both", parts, named)
	}
}

func sorted[T interface{ int | string }](x []T) []T {
	out := slices.Clone(x)
	slices.Sort(out)
	return out
}

func partTexts(s model.Sink) []string {
	var out []string
	for _, p := range s.PartList() {
		arg := -1
		if p.Arg != nil {
			arg = *p.Arg
		}
		out = append(out, fmt.Sprintf("%d %t %s %s", arg, p.Recv, p.Named, p.Field))
	}
	slices.Sort(out)
	return out
}
