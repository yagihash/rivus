package main

import (
	"strings"
	"testing"
)

// A program called "total" keeps its own row and does not stand in for the total.
func TestRowsWithTotalKeepsProgramNamedTotal(t *testing.T) {
	rows := rowsWithTotal(map[string]int{"total": 1, "a": 2}, 3)
	if len(rows) != 3 || rows[0].Name != "a" || rows[1].Name != "total" || rows[1].Total || rows[1].Counts != 1 || !rows[2].Total || rows[2].Counts != 3 {
		t.Fatalf("rows = %+v", rows)
	}
}

func TestProgSummaryProgramNamedTotal(t *testing.T) {
	fc := &progLangCounts{Programs: map[string]*progFlowCounts{"total": newProgFlowCounts()}, Total: newProgFlowCounts()}
	fc.Programs["total"].Classes["match"] = 1
	fc.Total.Classes["match"] = 5
	var sb strings.Builder
	if err := WriteProgSummary(&sb, progJSON{Languages: []string{"go"}, Flow: map[string]*progLangCounts{"go": fc}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sb.String(), "| total | 1 | 1 |") || !strings.Contains(sb.String(), "| total | 5 | 5 |") {
		t.Fatalf("both rows expected:\n%s", sb.String())
	}
}
