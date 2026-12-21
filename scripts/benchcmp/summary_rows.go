package main

import "sort"

// countRow is a row of a summary table: the counts of one program, fixture or shape, or the total of all of them.
// The total is a row of its own kind, never a name, so a program called "total" is still a program.
type countRow[C any] struct {
	Name   string
	Counts C
	Total  bool
}

// rowsWithTotal lists the named rows in name order and the total row last.
func rowsWithTotal[C any](named map[string]C, total C) []countRow[C] {
	names := make([]string, 0, len(named))
	for n := range named {
		names = append(names, n)
	}
	sort.Strings(names)
	rows := make([]countRow[C], 0, len(names)+1)
	for _, n := range names {
		rows = append(rows, countRow[C]{Name: n, Counts: named[n]})
	}
	return append(rows, countRow[C]{Name: "total", Counts: total, Total: true})
}

// rowsOf lists the named rows in name order, with no total.
func rowsOf[C any](named map[string]C) []countRow[C] {
	rows := rowsWithTotal(named, *new(C))
	return rows[:len(rows)-1]
}
