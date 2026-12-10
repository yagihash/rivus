package main

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The order of the contexts is kept in two places (comboCtxOrder and cb_ctxs of combos.jq); this checks that they are the same list.
func TestComboCtxOrderMatchesPagesJq(t *testing.T) {
	b, err := os.ReadFile("../ci/pages/combos.jq")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`def cb_ctxs: \[([^\]]*)\] as \$o`).FindSubmatch(b)
	if m == nil {
		t.Fatal("cb_ctxs not found in combos.jq")
	}
	var got []string
	for _, f := range strings.Split(string(m[1]), ",") {
		got = append(got, strings.Trim(strings.TrimSpace(f), `"`))
	}
	if !slices.Equal(got, comboCtxOrder) {
		t.Errorf("combos.jq cb_ctxs = %q, comboCtxOrder = %q", got, comboCtxOrder)
	}
}
