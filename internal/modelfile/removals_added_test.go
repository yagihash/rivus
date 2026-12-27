package modelfile

import (
	"reflect"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// An `extend` adds to what rivus ships only what rivus does not ship already: a check said again as a built-in row says
// it, and a check on a rule that is not built in, take nothing out.
func TestRemovalsOfWhatIsShippedAlready(t *testing.T) {
	const check = "checked.for_every_rule"
	shippedRow := "entries:\n- function: a.F\n  moves: [{from: arg0, to: result}]\n  adds_check: [{label: " + check + ", at: result}]\n"
	rule := "rules:\n- rule: own\n  pairs: [{pair: input, value_from: [{label: http.request}], used_as: [{label: sql.statement}]}]\n"
	for _, c := range []struct {
		name  string
		files codeCase
		want  model.Removals
	}{
		{"a check that the row adds", codeCase{"bundled.yaml", head + shippedRow,
			"m.yaml", head + "entries:\n- extend: a.F\n  add: {adds_check: [{label: " + check + ", at: result}]}\n"}, model.Removals{}},
		{"a check that the row does not add", codeCase{"bundled.yaml", head + shippedRow,
			"m.yaml", head + "entries:\n- extend: a.F\n  add: {adds_check: [{label: " + check + ", at: arg0}]}\n"},
			model.Removals{ExtendedRows: []model.ExtendedRow{{RowName: model.RowName{Language: "go", Name: "a.F"}, Checks: []string{check}}}}},
		{"a check on a rule of the user's", codeCase{"m.yaml", rule + "- extend: own\n  add: {not_reported_when_checked: [" + check + "]}\n"}, model.Removals{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			l, _, err := layer(t, c.files, Options{})
			if err != nil {
				t.Fatal(err)
			}
			file := "m.yaml"
			if got := l.Removals(c.files.id(file)); !reflect.DeepEqual(got, c.want) {
				t.Errorf("removals %+v, want %+v", got, c.want)
			}
		})
	}
}
