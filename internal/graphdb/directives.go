package graphdb

import (
	"database/sql"
	"fmt"

	"github.com/yagihash/rivus/internal/ir"
)

// The places that //line directives give (ir.Pos.Directive) are kept in one table, directives, by the place where the code
// is, which every other table holds. A directive is text of the source, so one place of the code has one place given to it;
// only the positions that have one add a row.

// codePlace is where code is, as a row of directives names it.
type codePlace struct {
	file      int64
	line, col int
}

// directiveRows adds the rows of directives in one transaction, each place once.
type directiveRows struct {
	tx   *sql.Tx
	seen map[codePlace]ir.DirectivePos
}

func newDirectiveRows(tx *sql.Tx) directiveRows {
	return directiveRows{tx: tx, seen: map[codePlace]ir.DirectivePos{}}
}

// load reads the rows that the file has, so that they are not added again.
func (w *directiveRows) load() error {
	rows, err := w.tx.Query(`SELECT file_id, line, col, dir_file, dir_line, dir_col FROM directives`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var k codePlace
		var d ir.DirectivePos
		if err := rows.Scan(&k.file, &k.line, &k.col, &d.File, &d.Line, &d.Column); err != nil {
			return err
		}
		w.seen[k] = d
	}
	return rows.Err()
}

// add keeps the place that a directive gives to a position of the file with the row fileID. A position under no directive
// adds nothing. Two places given to one position are an error: a reader could show only one of them.
func (w *directiveRows) add(fileID int64, p ir.Position) error {
	if p.Directive == (ir.DirectivePos{}) || fileID == 0 {
		return nil
	}
	k := codePlace{fileID, p.Line, p.Column}
	if old, ok := w.seen[k]; ok {
		if old != p.Directive {
			return fmt.Errorf("//line directives give %s:%d:%d two places: %s:%d:%d and %s:%d:%d",
				p.File, p.Line, p.Column, old.File, old.Line, old.Column, p.Directive.File, p.Directive.Line, p.Directive.Column)
		}
		return nil
	}
	if _, err := w.tx.Exec(`INSERT INTO directives(file_id,line,col,dir_file,dir_line,dir_col) VALUES(?,?,?,?,?,?)`,
		k.file, k.line, k.col, p.Directive.File, p.Directive.Line, p.Directive.Column); err != nil {
		return err
	}
	w.seen[k] = p.Directive
	return nil
}

// sourcePlace is where code is, as the readers know it: by the path of the file.
type sourcePlace struct {
	path      string
	line, col int
}

type directiveMap map[sourcePlace]ir.DirectivePos

// apply puts on a position read from the file what a directive gives it.
func (m directiveMap) apply(p *ir.Position) {
	p.Directive = m[sourcePlace{p.File, p.Line, p.Column}]
}

// directives reads the table once. The file has one connection: call it before opening the rows that it is applied to.
func (d *DB) directives() (directiveMap, error) {
	if d.given != nil {
		return d.given, nil
	}
	rows, err := d.db.Query(`SELECT f.path, x.line, x.col, x.dir_file, x.dir_line, x.dir_col FROM directives x JOIN files f ON f.id = x.file_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := directiveMap{}
	for rows.Next() {
		var k sourcePlace
		var g ir.DirectivePos
		if err := rows.Scan(&k.path, &k.line, &k.col, &g.File, &g.Line, &g.Column); err != nil {
			return nil, err
		}
		m[k] = g
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	d.given = m
	return m, nil
}

// ResolveDirectiveFile is ResolveFile over the files that //line directives name. Such a name is only text of the source
// that was analysed: it is compared, and the file it names is not read.
func (d *DB) ResolveDirectiveFile(name string) (path string, candidates []string, err error) {
	return d.resolveName(name, `(SELECT DISTINCT dir_file AS path FROM directives)`)
}

// DirectedPlace is a position of the code to which a directive gives a line of the file that was asked about.
type DirectedPlace struct {
	File      string
	Line, Col int
	// DirectiveCol is the column that the directive gives the position, 0 when it gives none.
	DirectiveCol int
}

// DirectedPlaces is the positions of the code that the directives give a line of a file, in the order of the code.
func (d *DB) DirectedPlaces(file string, line int) ([]DirectedPlace, error) {
	rows, err := d.db.Query(`SELECT f.path, x.line, x.col, x.dir_col FROM directives x JOIN files f ON f.id = x.file_id
		WHERE x.dir_file = ? AND x.dir_line = ? ORDER BY f.path, x.line, x.col`, file, line)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DirectedPlace
	for rows.Next() {
		var p DirectedPlace
		if err := rows.Scan(&p.File, &p.Line, &p.Col, &p.DirectiveCol); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
