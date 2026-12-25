package modelfile

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// readAt is the labels that reading the field key gives under the rules of the files, one rule set for each file.
func readAt(t *testing.T, files codeCase, o Options, key string) []string {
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
		rs, err := l.RuleSet(FileID{Name: f.Name, Bundled: f.Bundled})
		if err != nil {
			t.Fatal(err)
		}
		sets = append(sets, rs)
	}
	var out []string
	for _, s := range model.FieldSources(model.Merge(sets...).Fields, key) {
		out = append(out, s.Labels...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// fieldRows is a model file of field rows, each a name and its value_from.
func fieldRows(model string, rows ...string) string {
	out := "model: " + model + "\nlanguage: go\nentries:\n"
	for i := 0; i < len(rows); i += 2 {
		out += "- field: " + rows[i] + "\n  value_from: " + rows[i+1] + "\n"
	}
	return out
}

const (
	fromRequest = "[{label: http.request}]"
	fromFile    = "[{label: file.content}]"
)

func TestFieldSpecificity(t *testing.T) {
	both := []string{"file_content", "user_input"}
	every := []string{"user_input"}
	one := []string{"file_content"}
	// every field is from a request, the field F from a file: in each of the four ways the two can be shared out
	wide := func(m string) string { return fieldRows(m, "a.T.*", fromRequest) }
	narrow := func(m string) string { return fieldRows(m, "a.T.F", fromFile) }
	bundledAll := func(rest ...string) codeCase {
		return append(codeCase{"bundled.yaml", wide("a/b"), "bundled-f.yaml", narrow("a/f")}, rest...)
	}
	for _, c := range []struct {
		name  string
		files codeCase
		opts  Options
		key   string
		want  []string
	}{
		{"both bundled", bundledAll(), Options{}, "a.T.F", one},
		{"both the user's", codeCase{"m.yaml", wide("c/d"), "n.yaml", narrow("c/f")}, Options{}, "a.T.F", one},
		{"the field bundled, every field the user's", codeCase{"bundled.yaml", narrow("a/b"), "m.yaml", wide("c/d")}, Options{}, "a.T.F", one},
		{"the field the user's, every field bundled", codeCase{"bundled.yaml", wide("a/b"), "m.yaml", narrow("c/d")}, Options{}, "a.T.F", one},
		{"another field", bundledAll(), Options{}, "a.T.G", every},
		{"a field with a longer name", bundledAll(), Options{}, "a.T.F2", every},
		{"a field of that name of another type", bundledAll(), Options{}, "a.U.F", nil},
		{"none", codeCase{"bundled.yaml", wide("a/b"), "m.yaml", fieldRows("c/d", "a.T.F", "none")}, Options{}, "a.T.F", nil},
		{"none leaves the others", codeCase{"bundled.yaml", wide("a/b"), "m.yaml", fieldRows("c/d", "a.T.F", "none")}, Options{}, "a.T.F2", every},
		{"a label added by extend", bundledAll("m.yaml", "model: c/d\nlanguage: go\nentries:\n- extend: a.T.F\n  add: {value_from: "+fromRequest+"}\n"), Options{}, "a.T.F", both},
		{"a label added to every field", codeCase{"bundled.yaml", narrow("a/b"), "bundled-w.yaml", wide("a/w"), "m.yaml", "model: c/d\nlanguage: go\nentries:\n- extend: a.T.*\n  add: {value_from: [{label: file.content}]}\n"}, Options{}, "a.T.F", one},
		{"none on every field", codeCase{"m.yaml", fieldRows("c/d", "a.T.*", "none")}, Options{}, "a.T.G", nil},
		{"sources of a field under a none on every field", codeCase{"bundled.yaml", fieldRows("a/b", "a.T.*", "none"), "m.yaml", narrow("c/d")}, Options{}, "a.T.F", one},
		{"the user's none on every field leaves the bundled field", codeCase{"bundled.yaml", narrow("a/b"), "m.yaml", fieldRows("c/d", "a.T.*", "none")}, Options{}, "a.T.F", one},
		{"the field cancelled", bundledAll("m.yaml", "model: c/d\nlanguage: go\nentries:\n- cancel: a.T.F\n"), Options{}, "a.T.F", every},
		{"a none cancelled", codeCase{"bundled.yaml", wide("a/b"), "bundled-f.yaml", fieldRows("a/f", "a.T.F", "none"), "m.yaml", "model: c/d\nlanguage: go\nentries:\n- cancel: a.T.F\n"}, Options{}, "a.T.F", every},
		{"the file of the field left out by a flag", bundledAll(), Options{Excluded: []FileID{{Name: "bundled-f.yaml", Bundled: true}}}, "a.T.F", every},
		{"the user's none over the bundled field", bundledAll("m.yaml", fieldRows("c/d", "a.T.F", "none")), Options{}, "a.T.F", nil},
		{"the user's sources over the bundled none", codeCase{"bundled.yaml", fieldRows("a/b", "a.T.*", fromRequest, "a.T.F", "none"), "m.yaml", narrow("c/d")}, Options{}, "a.T.F", one},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := readAt(t, c.files, c.opts, c.key); !slices.Equal(got, c.want) {
				t.Errorf("labels of %s = %q, want %q", c.key, got, c.want)
			}
		})
	}
}
