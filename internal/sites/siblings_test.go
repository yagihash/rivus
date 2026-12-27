package sites

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/testutil"
)

// Two rows for one type that say the same labels in another order are one set of labels: the String parameter that comes with the
// type is one source site, not one for each row.
func TestSiblingsLabelsAreASetNotAList(t *testing.T) {
	one := `model: t/siblings1
language: go
labels:
  value_from: [{name: t/area.a, means: a}, {name: t/area.b, means: b}]
entries:
- type: "*net/http.Request"
  value_from:
  - {label: t/area.a, as: parameter, siblings: true}
  - {label: t/area.b, as: parameter, siblings: true}
`
	two := `model: t/siblings2
language: go
labels:
  value_from: [{name: t/area.a, means: a}, {name: t/area.b, means: b}]
entries:
- type: "*net/http.Request"
  value_from:
  - {label: t/area.b, as: parameter, siblings: true}
  - {label: t/area.a, as: parameter, siblings: true}
`
	reversed := modelSets(t, two)
	// a model file gives its labels sorted, so the other order is made here
	slices.Reverse(reversed[0].Sources[0].Labels)
	rules := model.Merge(append(modelSets(t, one), reversed...)...)
	res := enumerateGo(t, testutil.Testdata(), []string{"./cases/siblings"}, rules)
	n := 0
	for _, s := range res.Sites {
		if s.Role == RoleSource && s.IR != nil && s.IR.Param == 1 {
			n++
		}
	}
	if n != 1 {
		t.Errorf("source sites on the String parameter: %d, want 1", n)
	}
}
