package report

import (
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A rule file that comes with the analysed code can remove detections of that code. The report
// says that it was read, and counts what it can remove.
func TestProjectRulesAreCounted(t *testing.T) {
	build := func(name string, rs model.RuleSet) *model.RuleSet {
		got, err := model.Build(rs, name, false)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	project := build(".rivus/rules/x.yaml", model.RuleSet{
		Sources: []model.Source{{Symbol: "example.com/a.In", Labels: []string{"user_input"}}},
		Sanitizers: []model.Sanitizer{
			{Symbol: "example.com/a.Clean", Drops: []string{"*"}},
			{Symbol: "example.com/a.Escape", Drops: []string{"user_input"}},
		},
		Propagators: []model.Propagator{
			{Symbol: "example.com/a.Quiet", Pure: true},
			{Symbol: "example.com/a.Pass", Flows: []model.Flow{{From: "args", To: "result"}}},
		},
	})
	project.From = model.FromProject
	own := build("extra.yaml", model.RuleSet{Sanitizers: []model.Sanitizer{{Symbol: "example.com/b.C", Drops: []string{"*"}}}})
	own.From = model.FromUser
	merged := model.Merge(project, own, project) // a file that was given twice is one
	got := ruleFileSummaries(merged, model.FromProject)
	if len(got) != 1 {
		t.Fatalf("%d project rule files, want 1 (only what the analysed directory brought): %+v", len(got), got)
	}
	p := got[0]
	if p.File != ".rivus/rules/x.yaml" || p.Sources != 1 || p.Sanitizers != 2 || p.DropAll != 1 || p.Propagators != 2 || p.PureModels != 1 {
		t.Errorf("counts: %+v", p)
	}
	given := ruleFileSummaries(merged, model.FromUser)
	if len(given) != 1 || given[0].File != "extra.yaml" || given[0].Sanitizers != 1 || given[0].DropAll != 1 {
		t.Errorf("rule files of -rules: %+v, want extra.yaml alone", given)
	}
}
