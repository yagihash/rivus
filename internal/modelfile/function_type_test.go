package modelfile

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

const (
	bundledFunc  = "- function: a.F\n  moves: [{from: arg0, to: result0}]\n"
	quietFunc    = "- function: a.F\n  used_as: [{label: file.path, at: arg2}]\n"
	bundledType  = "- type: a.F\n  value_from: [{label: http.request, as: parameter}]\n"
	bundledField = "- field: a.F\n  value_from: [{label: file.content}]\n"
)

func kinds(l *Layered) []RowKind {
	var out []RowKind
	for _, r := range l.Rows {
		out = append(out, r.Kind)
	}
	slices.Sort(out)
	return out
}

func refLines(by []Ref) []string {
	var out []string
	for _, r := range by {
		out = append(out, fmt.Sprintf("%s:%d", r.File.Name, r.Line))
	}
	return out
}

func TestCancelOfFunctionAndType(t *testing.T) {
	bundled := func(rows string) []string { return []string{"bundled.yaml", head + "entries:\n" + rows} }
	own := func(rows string) []string { return []string{"m.yaml", userHead + "entries:\n" + rows} }
	const cancel = "- cancel: a.F\n"
	for _, c := range []struct {
		name  string
		files [][]string
		left  []RowKind
		// of the change lists, for the one target
		cancelled, added, unused int
	}{
		{"both bundled", [][]string{bundled(bundledFunc + bundledType), own(cancel)}, nil, 1, 0, 0},
		{"a field of the name stays", [][]string{bundled(bundledFunc + bundledType + bundledField), own(cancel)}, []RowKind{RowField}, 1, 0, 0},
		{"the function only", [][]string{bundled(bundledFunc), own(cancel)}, nil, 1, 0, 0},
		{"the type only", [][]string{bundled(bundledType), own(cancel)}, nil, 1, 0, 0},
		{"the type and a field", [][]string{bundled(bundledType + bundledField), own(cancel)}, []RowKind{RowField}, 1, 0, 0},
		{"the field only", [][]string{bundled(bundledField), own(cancel)}, nil, 1, 0, 0},
		{"bundled function, own type", [][]string{bundled(bundledFunc), own(bundledType + cancel)}, []RowKind{RowType}, 1, 0, 0},
		{"own function, bundled type", [][]string{bundled(bundledType), own(bundledFunc + cancel)}, []RowKind{RowFunction}, 1, 0, 0},
		{"both own", [][]string{own(bundledFunc + bundledType + cancel)}, []RowKind{RowFunction, RowType}, 0, 1, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := codeCase{}
			for i := 0; i < len(c.files); i++ {
				files = append(files, c.files[i]...)
			}
			l := layered(t, files, Options{})
			if got := kinds(l); !slices.Equal(got, c.left) {
				t.Errorf("rows of kinds %v, want %v", got, c.left)
			}
			if len(l.Cancelled) != c.cancelled || len(l.Added) != c.added || len(l.Unused) != c.unused || len(l.Overridden) != 0 {
				t.Errorf("cancelled %+v, added %+v, unused %+v, overridden %+v", l.Cancelled, l.Added, l.Unused, l.Overridden)
			}
		})
	}
}

// A user's row of one kind and a bundled one of the other stand together: the user's replaces and cancels nothing.
func TestAddedBesideTheOtherKind(t *testing.T) {
	l := layered(t, codeCase{"bundled.yaml", head + "entries:\n" + bundledFunc, "m.yaml", userHead + "entries:\n" + bundledType}, Options{})
	if len(l.Added) != 1 || !slices.Equal(refLines(l.Added[0].By), []string{"m.yaml:4"}) || len(l.Overridden) != 0 {
		t.Errorf("added %+v, overridden %+v", l.Added, l.Overridden)
	}
}

func TestExtendOfFunctionAndType(t *testing.T) {
	// The function row says nothing of moves, which `moves: none` would contradict.
	const bundled = head + "entries:\n" + quietFunc + bundledType + bundledField
	extend := func(add string) string { return userHead + "entries:\n- extend: a.F\n  add: " + add + "\n" }
	// Every key that Load lets an `extend` of a function say, and the line of the `extend` for the type.
	for _, c := range []struct{ add, want string }{
		{"{moves: none}", "moves: a type cannot say it"},
		{"{moves: [{from: arg1, to: result0}]}", "moves: a type cannot say it"},
		{"{adds_check: [{label: html.escaped, at: result0}]}", "adds_check: a type cannot say it"},
		{"{moves: none, reorders: true}", "reorders: a type cannot say it"},
		{"{removes_check: [{label: html.escaped, at: result0}]}", "removes_check: a type cannot say it"},
		{"{value_from: [{label: file.content, at: result0}]}", "value_from.at: a type gives values as parameters"},
		{"{used_as: [{label: sql.statement, at: arg0}]}", "used_as: a type is not a use"},
	} {
		t.Run(c.add, func(t *testing.T) {
			files := codeCase{"bundled.yaml", bundled, "m.yaml", extend(c.add),
				"r.yaml", "rules:\n- rule: sql\n  pairs: [{pair: p, value_from: {any_except: [store.read]}, used_as: [{label: sql.statement}]}]\n"}
			l := layered(t, files, Options{})
			if len(l.Extended) != 1 || len(l.Unused) != 0 {
				t.Errorf("extended %+v, unused %+v", l.Extended, l.Unused)
			}
			for _, r := range l.Rows {
				has := slices.ContainsFunc(r.Parts, func(p RowPart) bool { return p.Extend })
				if has != (r.Kind != RowField) {
					t.Errorf("row of kind %v has the extend: %v", r.Kind, has)
				}
			}
			_, err := l.RuleSet(FileID{"bundled.yaml", true})
			var es Errors
			if !errors.As(err, &es) {
				t.Fatalf("err = %v, want %s", err, c.want)
			}
			if !slices.ContainsFunc(es, func(e *Error) bool { return e.File == "m.yaml" && strings.HasPrefix(e.What, c.want) }) {
				t.Errorf("errors %v, want %q at m.yaml", es, c.want)
			}
			for i, e := range es {
				if slices.ContainsFunc(es[:i], func(before *Error) bool { return *before == *e }) {
					t.Errorf("said twice: %v", e)
				}
			}
		})
	}
}

// The type row has sources, so `value_from: none` cannot be added to the name.
func TestExtendNoneOfFunctionAndType(t *testing.T) {
	wantCode(t, codeCase{"bundled.yaml", head + "entries:\n" + bundledFunc + bundledType, "m.yaml", userHead + "entries:\n- extend: a.F\n  add: {value_from: none}\n"},
		Options{}, string(CodeValueFromConflict))
}

func TestExtendOfOneKind(t *testing.T) {
	extend := userHead + "entries:\n- extend: a.F\n  add: {used_as: [{label: file.path, at: arg1}]}\n"
	for _, c := range []struct {
		name, rows string
		want       RowKind
	}{
		{"the function", bundledFunc, RowFunction},
		{"the function and a field", bundledFunc + "- field: a.F\n  value_from: [{label: file.content}]\n", RowFunction},
	} {
		l := layered(t, codeCase{"bundled.yaml", head + "entries:\n" + c.rows, "m.yaml", extend}, Options{})
		for _, r := range l.Rows {
			has := slices.ContainsFunc(r.Parts, func(p RowPart) bool { return p.Extend })
			if has != (r.Kind == c.want) {
				t.Errorf("%s: row of kind %v has the extend: %v", c.name, r.Kind, has)
			}
		}
		if _, err := l.RuleSet(FileID{"bundled.yaml", true}); err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if len(l.UnruledUses()) != 1 {
			t.Errorf("%s: unruled %+v", c.name, l.UnruledUses())
		}
	}
}

// A use that no rule is about is in both rows and listed once, as a redundant fact of the function row is.
func TestExtendOfBothListedOnce(t *testing.T) {
	l := layered(t, codeCase{
		"bundled.yaml", head + "entries:\n" + bundledFunc + bundledType,
		"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {used_as: [{label: file.path, at: arg1}]}\n",
	}, Options{})
	if got := l.UnruledUses(); len(got) != 1 {
		t.Errorf("unruled %+v", got)
	}
	// The user's two rows and an extend: the fact is redundant in the function row.
	l = layered(t, codeCase{
		"bundled.yaml", head + "entries:\n" + bundledFunc + bundledType,
		"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {moves: [{from: arg0, to: result0}]}\n",
	}, Options{})
	if len(l.Redundant) != 1 || len(l.Extended) != 1 {
		t.Errorf("redundant %+v, extended %+v", l.Redundant, l.Extended)
	}
}

// A flag that leaves out the file of one kind leaves the `extend` to the other.
func TestExtendWithOneKindNotLoaded(t *testing.T) {
	l := layered(t, codeCase{
		"bundled-f.yaml", head + "entries:\n" + quietFunc,
		"bundled-t.yaml", head + "entries:\n" + bundledType,
		"m.yaml", userHead + "entries:\n- extend: a.F\n  add: {moves: none}\n",
	}, Options{NotLoaded: []string{"bundled-t.yaml"}})
	if len(l.Extended) != 1 || len(l.Unused) != 0 || !slices.Equal(kinds(l), []RowKind{RowFunction}) {
		t.Errorf("extended %+v, unused %+v", l.Extended, l.Unused)
	}
}

// With no function of the name, what only a function can say is refused too.
func TestExtendOfATypeOnly(t *testing.T) {
	l := layered(t, codeCase{"bundled.yaml", head + "entries:\n" + bundledType, "m.yaml", userHead + "entries:\n- extend: a.F\n  add: {moves: none}\n"}, Options{})
	_, err := l.RuleSet(FileID{"bundled.yaml", true})
	var es Errors
	if !errors.As(err, &es) || len(es) != 1 || es[0].File != "m.yaml" || !strings.HasPrefix(es[0].What, "moves: a type cannot say it") {
		t.Errorf("err = %v", err)
	}
}
