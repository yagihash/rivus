package main

import (
	"os"
	"strings"
)

// benchRuleFile is the rule file of the model files of the fixtures: one rule for the labels of bench, the same in every
// language (the file of Dart holds it).
var benchRuleFile = dartRuleFile

// writeRules writes the rules of a fixture of the language to path and gives the flags of rivus that pass them. rules is
// the model file that l.Rules gave; l.RuleFile is written beside it and passed too.
func writeRules(l Lang, path, rules string) ([]string, error) {
	if err := os.WriteFile(path, []byte(rules), 0o600); err != nil {
		return nil, err
	}
	pair := strings.TrimSuffix(path, ".rules.yaml") + ".pair.rules.yaml"
	if err := os.WriteFile(pair, []byte(l.RuleFile), 0o600); err != nil {
		return nil, err
	}
	return []string{"-rules", path, "-rules", pair}, nil
}
