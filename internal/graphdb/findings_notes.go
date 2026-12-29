package graphdb

import (
	"database/sql"
	"fmt"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/taint"
)

// Where a note is (uncertainties.place).
const (
	placeReport     = "report"
	placeFinding    = "finding"
	placeFindingRef = "finding_reference"
	placeStep       = "step"
	placeStepRef    = "step_reference"
)

// noteAt says which place of the report a note is in.
type noteAt struct {
	place   string
	finding string
	path    int
	seq     int
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (w *findingWriter) notes(us []*taint.Uncertainty, at noteAt) error {
	for _, u := range us {
		if err := w.note(u, at); err != nil {
			return err
		}
	}
	return nil
}

func (w *findingWriter) note(u *taint.Uncertainty, at noteAt) error {
	file, err := w.place(u.Position)
	if err != nil {
		return err
	}
	var recvType, recvClass any
	if u.Recv != nil {
		recvType, recvClass = string(u.Recv.Type), string(u.Recv.Class)
	}
	var sccID, sccPkgs, sccGroup, sccDeps any
	if c := u.CoarsenedSCC; c != nil {
		sccID, sccPkgs, sccGroup, sccDeps = c.ID, c.PackagesCount, c.Functions.Group, c.Functions.Dependencies
	}
	res, err := w.tx.Exec(`INSERT INTO uncertainties(place,finding_id,path,seq,kind,attributable,func,file_id,line,col,offset,callsite_id,descr,symbol,snippet,
		narrowed_from,basis,recv_type,recv_class,scc_id,scc_packages_count,scc_functions_group,scc_functions_dependencies,dependency)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,NULL,?,?,?,?,?,?,?,?,?,?,?,?)`,
		at.place, nullStr(at.finding), at.path, at.seq, u.Kind, u.AttributableTo, nullStr(u.Func), file, u.Position.Line, u.Position.Column, u.Position.Offset,
		u.Detail, u.Symbol, u.Snippet, u.NarrowedFrom, u.Basis, recvType, recvClass, sccID, sccPkgs, sccGroup, sccDeps, u.Dependency)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	for i, c := range u.Candidates {
		if _, err := w.tx.Exec(`INSERT INTO uncertainty_candidates(uncertainty_id,seq,candidate) VALUES(?,?,?)`, id, i, c); err != nil {
			return err
		}
	}
	for i, o := range u.Operands {
		if _, err := w.tx.Exec(`INSERT INTO uncertainty_operands(uncertainty_id,seq,type,class) VALUES(?,?,?,?)`, id, i, string(o.Type), string(o.Class)); err != nil {
			return err
		}
	}
	if u.CoarsenedSCC != nil {
		for i, p := range u.CoarsenedSCC.Packages {
			if _, err := w.tx.Exec(`INSERT INTO uncertainty_scc_packages(uncertainty_id,seq,package) VALUES(?,?,?)`, id, i, p); err != nil {
				return err
			}
		}
	}
	return nil
}

// stepKey names a step of a finding.
type stepKey struct {
	finding   string
	path, seq int
}

// stepNotes are the notes and the model of a step.
type stepNotes struct {
	notes, reference []*taint.Uncertainty
	model            *taint.ModelRef
}

// readNotes puts the notes on their findings, and gives the ones the report listed on its own and the ones of the steps.
func (d *DB) readNotes(byID map[string]*taint.Finding) (own []*taint.Uncertainty, steps map[stepKey]*stepNotes, err error) {
	given, err := d.directives()
	if err != nil {
		return nil, nil, err
	}
	rows, err := d.db.Query(`SELECT u.id, u.place, coalesce(u.finding_id,''), u.path, u.seq, u.kind, u.attributable, coalesce(u.func,''), coalesce(f.path,''),
		u.line, u.col, u.offset, u.descr, u.symbol, u.snippet, u.narrowed_from, u.basis, u.recv_type, u.recv_class, u.scc_id, u.scc_packages_count,
		u.scc_functions_group, u.scc_functions_dependencies, u.dependency
		FROM uncertainties u LEFT JOIN files f ON f.id = u.file_id ORDER BY u.id`)
	if err != nil {
		return nil, nil, err
	}
	type row struct {
		at noteAt
		u  *taint.Uncertainty
	}
	var all []row
	byRow := map[int64]*taint.Uncertainty{}
	for rows.Next() {
		var id int64
		var at noteAt
		u := &taint.Uncertainty{}
		var recvType, recvClass, sccID sql.NullString
		var sccPkgs, sccGroup, sccDeps sql.NullInt64
		p := &u.Position
		if err := rows.Scan(&id, &at.place, &at.finding, &at.path, &at.seq, &u.Kind, &u.AttributableTo, &u.Func, &p.File, &p.Line, &p.Column, &p.Offset,
			&u.Detail, &u.Symbol, &u.Snippet, &u.NarrowedFrom, &u.Basis, &recvType, &recvClass, &sccID, &sccPkgs, &sccGroup, &sccDeps, &u.Dependency); err != nil {
			rows.Close()
			return nil, nil, err
		}
		given.apply(p)
		if recvType.Valid {
			u.Recv = &taint.Operand{Type: ir.TypeID(recvType.String), Class: ir.TypeClass(recvClass.String)}
		}
		if sccID.Valid {
			// Packages stays nil until a row fills it: the engine's is nil too when it lists none, so both give the same JSON.
			u.CoarsenedSCC = &taint.CoarsenedSCC{ID: sccID.String, PackagesCount: int(sccPkgs.Int64),
				Functions: taint.CoarsenedFunctions{Group: int(sccGroup.Int64), Dependencies: int(sccDeps.Int64)}}
		}
		byRow[id] = u
		all = append(all, row{at, u})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if err := d.readNoteLists(byRow); err != nil {
		return nil, nil, err
	}
	steps = map[stepKey]*stepNotes{}
	for _, r := range all {
		k := stepKey{r.at.finding, r.at.path, r.at.seq}
		switch r.at.place {
		case placeReport:
			own = append(own, r.u)
		case placeFinding:
			byID[r.at.finding].Uncertainties = append(byID[r.at.finding].Uncertainties, r.u)
		case placeFindingRef:
			byID[r.at.finding].ReferenceNotes = append(byID[r.at.finding].ReferenceNotes, r.u)
		case placeStep, placeStepRef:
			sn := steps[k]
			if sn == nil {
				sn = &stepNotes{}
				steps[k] = sn
			}
			if r.at.place == placeStep {
				sn.notes = append(sn.notes, r.u)
			} else {
				sn.reference = append(sn.reference, r.u)
			}
		default:
			return nil, nil, fmt.Errorf("%s: a note is at %q, a place that this rivus does not know", d.Path, r.at.place)
		}
	}
	return own, steps, nil
}

// readNoteLists fills the lists of the notes (candidates, operands, the packages of a coarsened group).
func (d *DB) readNoteLists(byRow map[int64]*taint.Uncertainty) error {
	for _, q := range []struct {
		query string
		scan  func(rows *sql.Rows) (id int64, apply func(*taint.Uncertainty), err error)
	}{
		{`SELECT uncertainty_id, candidate FROM uncertainty_candidates ORDER BY uncertainty_id, seq`, func(rows *sql.Rows) (id int64, apply func(*taint.Uncertainty), err error) {
			var c string
			err = rows.Scan(&id, &c)
			return id, func(u *taint.Uncertainty) { u.Candidates = append(u.Candidates, c) }, err
		}},
		{`SELECT uncertainty_id, type, class FROM uncertainty_operands ORDER BY uncertainty_id, seq`, func(rows *sql.Rows) (id int64, apply func(*taint.Uncertainty), err error) {
			var t, c string
			err = rows.Scan(&id, &t, &c)
			return id, func(u *taint.Uncertainty) {
				u.Operands = append(u.Operands, taint.Operand{Type: ir.TypeID(t), Class: ir.TypeClass(c)})
			}, err
		}},
		{sccQuery, func(rows *sql.Rows) (id int64, apply func(*taint.Uncertainty), err error) {
			var p string
			err = rows.Scan(&id, &p)
			return id, func(u *taint.Uncertainty) { u.CoarsenedSCC.Packages = append(u.CoarsenedSCC.Packages, p) }, err
		}},
	} {
		rows, err := d.db.Query(q.query)
		if err != nil {
			return err
		}
		for rows.Next() {
			id, apply, err := q.scan(rows)
			if err != nil {
				rows.Close()
				return err
			}
			u := byRow[id]
			if u == nil || (u.CoarsenedSCC == nil && q.query == sccQuery) {
				rows.Close()
				return fmt.Errorf("%s: a list is kept for the note %d, which the file does not hold", d.Path, id)
			}
			apply(u)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil
}

const sccQuery = `SELECT uncertainty_id, package FROM uncertainty_scc_packages ORDER BY uncertainty_id, seq`
