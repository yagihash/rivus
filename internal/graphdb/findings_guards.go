package graphdb

import (
	"fmt"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/taint"
)

// The checks of a finding (finding_guards): taint.Finding.GuardedBy.

func (w *findingWriter) guards(fd *taint.Finding) error {
	for i, g := range fd.GuardedBy {
		file, err := w.place(g.Position)
		if err != nil {
			return err
		}
		if _, err := w.tx.Exec(`INSERT INTO finding_guards(finding_id,seq,file_id,line,col,offset,snippet,check_name) VALUES(?,?,?,?,?,?,?,?)`,
			fd.ID, i, file, g.Position.Line, g.Position.Column, g.Position.Offset, g.Snippet, g.Check); err != nil {
			return err
		}
	}
	return nil
}

func (d *DB) readGuards(byID map[string]*taint.Finding) error {
	given, err := d.directives()
	if err != nil {
		return err
	}
	rows, err := d.db.Query(`SELECT g.finding_id, coalesce(f.path,''), g.line, g.col, g.offset, g.snippet, g.check_name
		FROM finding_guards g LEFT JOIN files f ON f.id = g.file_id ORDER BY g.finding_id, g.seq`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, snippet, check string
		var pos ir.Position
		if err := rows.Scan(&id, &pos.File, &pos.Line, &pos.Column, &pos.Offset, &snippet, &check); err != nil {
			return err
		}
		given.apply(&pos)
		f := byID[id]
		if f == nil {
			return fmt.Errorf("%s: a check is kept for the finding %s, which the file does not hold", d.Path, id)
		}
		f.GuardedBy = append(f.GuardedBy, taint.SinkCheck{Position: pos, Snippet: snippet, Check: check})
	}
	return rows.Err()
}
