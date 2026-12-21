package main

import (
	"fmt"
	"io"
	"sort"
)

// rowTypes gives the types of the rows (Truth.Type), "int" first, then the others in the order of the names.
func rowTypes(rows []Row) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range rows {
		if !seen[r.Type] {
			seen[r.Type] = true
			out = append(out, r.Type)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if (out[i] == "int") != (out[j] == "int") {
			return out[i] == "int"
		}
		return out[i] < out[j]
	})
	return out
}

// writeByType prints the table and the notes of the rows once for each type of the value (int, string): a section "## type: <type>" holds the table of
// the rows of that type, with its notes. The string row is a row of its own beside the int row of the same variant, so the tables are not added up;
// the counts of both are in the TSV (the type column) and in the ratchet.
func writeByType(w io.Writer, rows []Row) error {
	for _, typ := range rowTypes(rows) {
		var part []Row
		for _, r := range rows {
			if r.Type == typ {
				part = append(part, r)
			}
		}
		if _, err := fmt.Fprintf(w, "\n## type: %s (%d rows)\n\n", typ, len(part)); err != nil {
			return err
		}
		ty := NewTally(part)
		if err := WriteSummary(w, ty); err != nil {
			return err
		}
		if err := WriteNotes(w, ty); err != nil {
			return err
		}
	}
	return nil
}
