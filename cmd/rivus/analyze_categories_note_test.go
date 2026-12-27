package main

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// A check that hides from every rule is warned of in the words of a model file: `neutralises` is a key that no file has.
func TestWarningOfACheckForEveryRule(t *testing.T) {
	sans := []model.Sanitizer{{Symbol: "a.Every"}, {Symbol: "a.Some", Neutralises: &[]string{"xss"}}}
	var out strings.Builder
	noteUnscopedSanitizers(&out, &model.Rules{Sets: []*model.RuleSet{{Project: true, Sanitizers: sans}}})
	got := out.String()
	if !strings.Contains(got, "1 check(s) of the project's model files (a.Every ...) add checked.for_every_rule") || strings.Contains(got, "neutralises") {
		t.Errorf("warning: %q", got)
	}
}
