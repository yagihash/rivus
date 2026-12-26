package packs

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/yagihash/rivus/internal/model"
)

// The rule files that the model files of the packs were converted from. No run reads them: they stay for the tools that
// compare the two forms (scripts/modelconv). `all:` lets a file that starts with a dot keep the directory in the embed
// when no pack is in it.
//
//go:embed all:files
var ruleFiles embed.FS

// LoadRuleFiles parses every one of them, in file name order.
func LoadRuleFiles() ([]*model.RuleSet, error) {
	sub, err := fs.Sub(ruleFiles, "files")
	if err != nil {
		return nil, err
	}
	names, err := yamlNames(sub)
	if err != nil {
		return nil, err
	}
	var out []*model.RuleSet
	for _, n := range names {
		f, err := sub.Open(n)
		if err != nil {
			return nil, err
		}
		rs, err := model.ParseBuiltin(f, n)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("a built-in pack is invalid: %w", err)
		}
		out = append(out, rs)
	}
	return out, nil
}

// Source is the text of the rule file that is named so, for the tools that need what parsing drops (comments).
func Source(name string) ([]byte, error) { return ruleFiles.ReadFile("files/" + name) }
