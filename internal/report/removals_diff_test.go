package report

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// rivus diff says that two results differ where the same project rule file takes other things out.
func TestDiffWarnsOfOtherRemovals(t *testing.T) {
	name := model.RowName{Language: "go", Name: "os/exec.Command"}
	of := func(r model.Removals) *Report {
		return &Report{ProjectRules: []ProjectRules{{File: "p.yaml", Removals: r}}}
	}
	none := of(model.Removals{})
	for _, c := range []struct {
		removals model.Removals
		want     string
	}{
		{model.Removals{CancelledRows: []model.RowName{name}}, "p.yaml cancels go os/exec.Command"},
		{model.Removals{CancelledRules: []string{"xss"}}, "p.yaml cancels rule xss"},
		{model.Removals{ReplacedRows: []model.ReplacedRow{{RowName: name, Dropped: []string{"moves none"}}}}, "p.yaml replaces go os/exec.Command (drops: moves none)"},
		{model.Removals{ExtendedRows: []model.ExtendedRow{{RowName: name, Checks: []string{"acme/check.a"}}}}, "p.yaml extends go os/exec.Command (checks: acme/check.a; moves: false)"},
		{model.Removals{ExtendedRules: []model.RuleCheck{{Rule: "xss", Check: "acme/check.a"}}}, "p.yaml adds check acme/check.a to rule xss"},
		{model.Removals{RemovedSources: []model.RowName{name}}, "p.yaml says no source of go os/exec.Command"},
	} {
		differs := func(old, cur *Report) []string {
			return slices.DeleteFunc(diffWarnings(old, cur), func(w string) bool { return !strings.HasPrefix(w, "the results differ") })
		}
		got := differs(none, of(c.removals))
		if !slices.ContainsFunc(got, func(w string) bool { return strings.Contains(w, "project rule files") && strings.Contains(w, c.want) }) {
			t.Errorf("warnings %q, want one with %q", got, c.want)
		}
		if same := differs(of(c.removals), of(c.removals)); len(same) != 0 {
			t.Errorf("warnings %q for the same removals", same)
		}
	}
}
