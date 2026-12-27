package graphdb

import "database/sql"

// FuncsOnLine is the functions with a body that have code on a line of a file, outer before inner. A line inside a closure is
// the closure's alone; on the line where a closure begins or ends, and on a line that holds several functions, each of them
// has a part, so each is given. When no function with a known end holds the line, the answer is that of EnclosingFunc.
func (d *DB) FuncsOnLine(file string, line int) ([]Func, error) {
	all, err := d.funcs(`WHERE fl.path = ? AND f.has_body = 1 AND f.line <= ? AND f.end_line >= ? ORDER BY f.line, f.col, f.end_line DESC, f.end_col DESC, f.fid`, file, line, line)
	if err != nil {
		return nil, err
	}
	var out []Func
	for i := range all {
		covered := false
		for j := range all {
			// all[j] stands inside all[i] and has the whole line: nothing on the line is left to all[i]
			if g := &all[j]; g.Line < line && g.EndLine > line && inside(g, &all[i]) {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, all[i])
		}
	}
	if len(out) > 0 {
		return out, nil
	}
	f, err := d.EnclosingFunc(file, line)
	if err != nil || f == nil {
		return nil, err
	}
	return []Func{*f}, nil
}

// inside reports whether g's range is within f's and is not the same one.
func inside(g, f *Func) bool {
	before := func(l1, c1, l2, c2 int) bool { return l1 < l2 || l1 == l2 && c1 < c2 }
	if before(g.Line, g.Col, f.Line, f.Col) || before(f.EndLine, f.EndCol, g.EndLine, g.EndCol) {
		return false
	}
	return g.Line != f.Line || g.Col != f.Col || g.EndLine != f.EndLine || g.EndCol != f.EndCol
}

// FileSum is the SHA-256 the file had when the graph was made, "" when the graph has none for it.
func (d *DB) FileSum(path string) (string, error) {
	var sum sql.NullString
	err := d.db.QueryRow(`SELECT sha256 FROM files WHERE path = ?`, path).Scan(&sum)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return sum.String, err
}
