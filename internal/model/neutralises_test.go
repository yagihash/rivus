package model

import (
	"strings"
	"testing"
)

func TestNeutralisesNeedsAddsAndNoDropAll(t *testing.T) {
	for name, src := range map[string]string{
		"no adds": "ruleset: t@1\nsanitizers:\n  - symbol: f\n    drops: [user_input]\n    neutralises: [xss]\n",
		"drop *":  "ruleset: t@1\nsanitizers:\n  - symbol: f\n    drops: [\"*\"]\n    adds: [a]\n    neutralises: [xss]\n",
		"empty":   "ruleset: t@1\nsanitizers:\n  - symbol: f\n    drops: [user_input]\n    adds: [a]\n    neutralises: [\"\"]\n",
	} {
		if _, err := Parse(strings.NewReader(src), "t.yaml"); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	rs, err := Parse(strings.NewReader("ruleset: t@1\nsanitizers:\n  - symbol: f\n    drops: [user_input]\n    adds: [a]\n    neutralises: []\n"), "t.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if rs.Sanitizers[0].Neutralises == nil || len(*rs.Sanitizers[0].Neutralises) != 0 {
		t.Errorf("an empty list is written, and is not the same as none: %v", rs.Sanitizers[0].Neutralises)
	}
}

func TestLabelNamesHaveNoAmpersand(t *testing.T) {
	for name, src := range map[string]string{
		"adds":   "ruleset: t@1\nsanitizers:\n  - symbol: f\n    drops: [user_input]\n    adds: [a&b]\n    neutralises: []\n",
		"drops":  "ruleset: t@1\nsanitizers:\n  - symbol: f\n    drops: [\"a&b\"]\n    adds: [c]\n",
		"source": "ruleset: t@1\nsources:\n  - symbol: f\n    labels: [\"a&b\"]\n",
	} {
		if _, err := Parse(strings.NewReader(src), "t.yaml"); err == nil {
			t.Errorf("%s: a label name with & must be refused", name)
		}
	}
}

func TestPlainLabelNamesAreAccepted(t *testing.T) {
	if _, err := Parse(strings.NewReader("ruleset: t@1\nsources:\n  - symbol: f\n    labels: [a]\nsanitizers:\n  - symbol: g\n    drops: [a]\n    adds: [c]\n"), "t.yaml"); err != nil {
		t.Fatal(err)
	}
}
