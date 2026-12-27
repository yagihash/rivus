package main

import (
	"os"
	"strings"
)

// writeRules writes the rules of a fixture of the language to path and gives the flags of rivus that pass them. rules is
// what l.Rules gave; where that is a model file, l.RuleFile is written beside it and passed too.
func writeRules(l Lang, path, rules string) ([]string, error) {
	if err := os.WriteFile(path, []byte(rules), 0o600); err != nil {
		return nil, err
	}
	flags := []string{"-rules", path}
	if l.RuleFile == "" {
		return flags, nil
	}
	pair := strings.TrimSuffix(path, ".rules.yaml") + ".pair.rules.yaml"
	if err := os.WriteFile(pair, []byte(l.RuleFile), 0o600); err != nil {
		return nil, err
	}
	return append(flags, "-rules", pair), nil
}
