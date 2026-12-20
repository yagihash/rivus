package sites

import (
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// Two rows for one type that say the same labels in another order are one set of labels: the String parameter that comes with the
// type is one source site, not one for each row.
func TestSiblingsLabelsAreASetNotAList(t *testing.T) {
	rules := callbackRules(t, `
sources:
  - kind: param_type
    type: "*net/http.Request"
    labels: [a, b]
    siblings: true
  - kind: param_type
    type: "*net/http.Request"
    labels: [b, a]
    siblings: true
`)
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
