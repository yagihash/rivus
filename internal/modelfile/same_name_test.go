package modelfile

import (
	"slices"
	"testing"
)

// A user's file may be named as a bundled one: each is left out, read and pointed at on its own.
func TestFilesOfOneName(t *testing.T) {
	const (
		bundledModel = head + "library: {module: example.com/v}\nchecked: [{package: example.com/v, versions: \"1.0.0\", checked_with: \"1.0.0\", how: compared_with_bodies, on: 2026-01-01}]\n" +
			"bodies: {default: replaced_by_rows, packages: [example.com/v/x]}\n" +
			"entries:\n- function: example.com/v.F\n  moves: [{from: arg0, to: result0}]\n"
		ownModel = userHead + "entries:\n- function: a.G\n  moves: [{from: arg0, to: result0}]\n"
	)
	rule := func(id string) string {
		// The function that the rule names gives the rule file sinks of its own.
		return "rules:\n- rule: " + id + "\n  pairs: [{pair: input, value_from: {any_except: [store.read]}, " +
			"used_as: [{label: sql.statement}, {function: a." + id + ", at: arg0}]}]\n"
	}
	bundled, own := FileID{"m.yaml", true}, FileID{"m.yaml", false}
	bundledRules, ownRules := FileID{"r.yaml", true}, FileID{"r.yaml", false}
	files := []File{
		{Name: "m.yaml", Data: []byte(bundledModel), Bundled: true},
		{Name: "m.yaml", Data: []byte(ownModel)},
		{Name: "r.yaml", Data: []byte(rule("sql")), Bundled: true},
		{Name: "r.yaml", Data: []byte(rule("xss"))},
	}
	for _, c := range []struct {
		out    []FileID
		rows   []FileID // of the rows in use
		rules  []FileID // of the rules in use
		bodies string
	}{
		{nil, []FileID{own, bundled}, []FileID{bundledRules, ownRules}, BodiesReplaced}, // rows by function, rules by id
		{[]FileID{bundled}, []FileID{own}, []FileID{bundledRules, ownRules}, BodiesRead},
		{[]FileID{own}, []FileID{bundled}, []FileID{bundledRules, ownRules}, BodiesReplaced},
		{[]FileID{bundledRules}, []FileID{own, bundled}, []FileID{ownRules}, BodiesReplaced},
		{[]FileID{ownRules}, []FileID{own, bundled}, []FileID{bundledRules}, BodiesReplaced},
	} {
		slices.Reverse(files) // the order of loading says nothing
		set, err := Load(files)
		if err != nil {
			t.Fatal(err)
		}
		l, err := set.Layer(Options{Excluded: c.out})
		if err != nil {
			t.Fatal(err)
		}
		var all, rows, rules, outFiles []FileID
		for _, r := range l.Rows {
			rows = append(rows, r.Parts[0].File)
		}
		for _, r := range l.Rules {
			rules = append(rules, r.From[0].File)
		}
		for _, f := range l.Files {
			all = append(all, f.FileID)
			if f.Out == ExcludedByFlag {
				outFiles = append(outFiles, f.FileID)
			}
		}
		if !slices.Equal(rows, c.rows) || !slices.Equal(rules, c.rules) || !slices.Equal(outFiles, c.out) {
			t.Errorf("without %v: rows %v, rules %v, files left out %v", c.out, rows, rules, outFiles)
		}
		if want := []FileID{bundled, own, bundledRules, ownRules}; !slices.Equal(all, want) {
			t.Errorf("without %v: files %v", c.out, all)
		}
		for _, u := range l.Unused {
			if !slices.Contains(c.out, u.Ref.File) {
				t.Errorf("without %v: unused %+v", c.out, u)
			}
		}
		got := l.BodiesOf(BodyQuery{Language: "go", Module: "example.com/v", Package: "example.com/v/x"})
		if got.Value != c.bodies || got.Value == BodiesReplaced && got.Ref.File != bundled {
			t.Errorf("without %v: bodies = %+v", c.out, got)
		}
		// The rows of a rule set are those of the one file that is asked for.
		for file, function := range map[FileID]string{bundled: "example.com/v.F", own: "a.G"} {
			if slices.Contains(c.out, file) {
				continue
			}
			rs, err := l.RuleSet(file)
			if err != nil {
				t.Fatal(err)
			}
			if len(rs.Propagators) != 1 || rs.Propagators[0].Symbol != function {
				t.Errorf("without %v: rule set of %+v = %+v", c.out, file, rs.Propagators)
			}
		}
		for file, function := range map[FileID]string{bundledRules: "a.sql", ownRules: "a.xss"} {
			if slices.Contains(c.out, file) {
				continue
			}
			rs, err := l.RuleSet(file)
			if err != nil {
				t.Fatal(err)
			}
			if len(rs.Sinks) != 1 || rs.Sinks[0].Symbol != function {
				t.Errorf("without %v: rule set of %+v = %+v", c.out, file, rs.Sinks)
			}
		}
	}
}

// NotLoaded names what rivus brings, so a user's file of the same name is loaded.
func TestNotLoadedOfOneName(t *testing.T) {
	row := func(fn string) []byte {
		return []byte(userHead + "entries:\n- function: " + fn + "\n  moves: [{from: arg0, to: result0}]\n")
	}
	set, err := Load([]File{{Name: "m.yaml", Data: row("a.F"), Bundled: true}, {Name: "m.yaml", Data: row("a.G")}})
	if err != nil {
		t.Fatal(err)
	}
	l, err := set.Layer(Options{NotLoaded: []string{"m.yaml"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Rows) != 1 || l.Rows[0].Name != "a.G" || l.Files[0].Out != NotLoadedTarget || l.Files[1].Out != "" {
		t.Errorf("rows = %+v, files = %+v", l.Rows, l.Files)
	}
}
