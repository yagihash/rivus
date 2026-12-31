package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/taint"
)

// A number sorts before every name that rivus ships; the file's path need not.
func TestCheckedFlowFilesSortByName(t *testing.T) {
	t.Parallel()
	names := ruleNames{model.NewFileNames(strings.NewReplacer("#file000000", "+a.yaml", "#file000001", "zz.yaml"))}
	flow := &taint.CheckedFlow{Checks: []taint.SourceCheck{
		{Label: "a", File: "#file000000", Line: 3},
		{Label: "b", File: "#file000001", Line: 1},
		{Label: "c", File: "rivus/go/std.yaml", Line: 2},
	}}
	names.checks([]*taint.CheckedFlow{flow})
	var got []string
	for _, c := range flow.Checks {
		got = append(got, c.Label+" "+c.File)
	}
	if want := []string{"a +a.yaml", "c rivus/go/std.yaml", "b zz.yaml"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
