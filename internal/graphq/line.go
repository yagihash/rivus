package graphq

import (
	"fmt"
	"slices"

	"github.com/yagihash/rivus/internal/graphdb"
)

// lineCalls is what a line that was asked about stands for in the code: a line of a file of the code is itself, and a
// line of a file that //line directives name is every position that they give it.
type lineCalls struct {
	// calls are in the order of the code.
	calls []lineCall
	// lines are the lines of the code.
	lines []codeLine
}

type codeLine struct {
	file string
	line int
}

// lineCall is a call on the line; column is where it begins as the asked file counts, 0 when a directive gives none.
type lineCall struct {
	graphdb.CallRow
	column int
}

func (e *Engine) codeLine(file string, line int) (lineCalls, error) {
	rows, err := e.db.CallRowsAt(file, line)
	at := lineCalls{lines: []codeLine{{file, line}}}
	for _, r := range rows {
		at.calls = append(at.calls, lineCall{r, r.Col})
	}
	return at, err
}

func (e *Engine) directedLine(file string, line int) (lineCalls, error) {
	var at lineCalls
	places, err := e.db.DirectedPlaces(file, line)
	if err != nil {
		return at, err
	}
	var rows []graphdb.CallRow
	for _, p := range places {
		if l := (codeLine{p.File, p.Line}); !slices.Contains(at.lines, l) {
			at.lines = append(at.lines, l)
			if rows, err = e.db.CallRowsAt(p.File, p.Line); err != nil {
				return at, err
			}
		}
		// the places are in the order of the code, so rows are those of the line of p
		for _, r := range rows {
			if r.Col == p.Col {
				at.calls = append(at.calls, lineCall{r, p.DirectiveCol})
			}
		}
	}
	return at, nil
}

// atColumn is the calls that a column names (0: the whole line): those that begin there, or else those that begin at the
// last column before it, the innermost call that has begun at that point. The builtin calls are looked at for that only
// with includeBuiltin (--include-builtin). note says that another column than the asked one was taken.
func (at lineCalls) atColumn(col int, includeBuiltin bool) (rows []graphdb.CallRow, note string) {
	take := func(column int, builtin bool) {
		for _, c := range at.calls {
			if col == 0 || c.column == column && (builtin || c.Kind != graphdb.KindBuiltin) {
				rows = append(rows, c.CallRow)
			}
		}
	}
	if take(col, true); len(rows) > 0 || col == 0 {
		return rows, ""
	}
	before := -1
	for _, c := range at.calls {
		if c.column <= col && (includeBuiltin || c.Kind != graphdb.KindBuiltin) {
			before = max(before, c.column)
		}
	}
	if before < 0 {
		return nil, ""
	}
	take(before, includeBuiltin)
	if before == 0 {
		return rows, "; the //line directive gives no column, so the column narrows nothing"
	}
	return rows, fmt.Sprintf("; no call begins at column %d, the call that begins at column %d is taken", col, before)
}
