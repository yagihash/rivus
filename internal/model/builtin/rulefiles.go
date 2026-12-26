package builtin

import (
	"embed"
	"fmt"
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// The rule files that the model files were converted from. No run reads them: they stay for the tools that compare the
// two forms (scripts/modelconv).
//
//go:embed *.yaml
var ruleFiles embed.FS

// LoadRuleFiles parses every one of them, in file name order.
func LoadRuleFiles() ([]*model.RuleSet, error) {
	entries, err := ruleFiles.ReadDir(".")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	slices.Sort(names)
	var out []*model.RuleSet
	for _, n := range names {
		f, err := ruleFiles.Open(n)
		if err != nil {
			return nil, err
		}
		rs, err := model.ParseBuiltin(f, n)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("built-in rules are invalid: %w", err)
		}
		out = append(out, rs)
	}
	// the files of generated rows (`<name>.adopt.gen.yaml`; `*.yaml` embeds them) are checked with the hand file of their package
	if err := model.CheckAdoption(out...); err != nil {
		return nil, fmt.Errorf("built-in rules are invalid: %w", err)
	}
	return out, nil
}

// Source is the text of the rule file that is named so, for the tools that need what parsing drops (comments).
func Source(name string) ([]byte, error) { return ruleFiles.ReadFile(name) }
