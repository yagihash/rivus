package graphdb

import (
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/taint"
)

// KindTaint is the kind of a finding: a flow from a source site to a sink site.
const KindTaint = "taint"

// MetaFindings is the meta key that says the taint layer was written (its value is the number of findings): a reader that finds the
// tables empty and no key does not take that for "the code has no findings".
const MetaFindings = "findings"

// Findings is what WriteFindings stores: the findings and the uncertainties of one report.
type Findings struct {
	Findings []*taint.Finding
	// Uncertainties are the ones the report lists on its own (not the ones on a finding's path, which the findings carry).
	Uncertainties []*taint.Uncertainty
}

// WriteFindings adds the findings, their steps and the uncertainties to the graph file at path, which Write made. It replaces what
// an earlier call put there, in one transaction, so that running it again gives the same rows.
func WriteFindings(path string, f *Findings) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	q := url.Values{}
	for _, p := range []string{"journal_mode(OFF)", "synchronous(OFF)", "locking_mode(EXCLUSIVE)", "temp_store(MEMORY)"} {
		q.Add("_pragma", p)
	}
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	var ver int
	if err := db.QueryRow("PRAGMA user_version").Scan(&ver); err != nil {
		return fmt.Errorf("%s: not a graph file: %w", path, err)
	}
	if ver != SchemaVersion {
		return &ErrSchema{Path: abs, Found: ver, Want: SchemaVersion}
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, t := range []string{"finding_steps", "uncertainties", "findings"} {
		if _, err := tx.Exec("DELETE FROM " + t); err != nil {
			return err
		}
	}
	fw := &findingWriter{tx: tx, files: map[string]int64{}}
	if err := fw.load(); err != nil {
		return err
	}
	for _, fd := range f.Findings {
		if err := fw.finding(fd); err != nil {
			return err
		}
		for _, u := range fd.Uncertainties {
			if err := fw.uncertainty(u, fd.ID); err != nil {
				return err
			}
		}
	}
	for _, u := range f.Uncertainties {
		if err := fw.uncertainty(u, ""); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT OR REPLACE INTO meta(key,value) VALUES(?,?)`, MetaFindings, fmt.Sprint(len(f.Findings))); err != nil {
		return err
	}
	return tx.Commit()
}

type findingWriter struct {
	tx     *sql.Tx
	files  map[string]int64
	nextID int64
}

// load reads the files that are already in the file, so that a position takes the id of its path.
func (w *findingWriter) load() error {
	rows, err := w.tx.Query(`SELECT id, path FROM files`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var p string
		if err := rows.Scan(&id, &p); err != nil {
			return err
		}
		w.files[p] = id
		if id > w.nextID {
			w.nextID = id
		}
	}
	return rows.Err()
}

func (w *findingWriter) file(p string) (any, error) {
	if p == "" {
		return nil, nil
	}
	if id, ok := w.files[p]; ok {
		return id, nil
	}
	w.nextID++
	if _, err := w.tx.Exec(`INSERT INTO files(id,path,sha256,size,kind) VALUES(?,?,NULL,NULL,'position')`, w.nextID, p); err != nil {
		return nil, err
	}
	w.files[p] = w.nextID
	return w.nextID, nil
}

func (w *findingWriter) finding(fd *taint.Finding) error {
	if _, err := w.tx.Exec(`INSERT INTO findings(id,rule,source_site,sink_site,kind,severity) VALUES(?,?,?,?,?,NULL)`,
		fd.ID, fd.Category, fd.Source.ID, fd.Sink.ID, KindTaint); err != nil {
		return err
	}
	for pi := range fd.Paths {
		for seq, s := range fd.Paths[pi].StepList() {
			file, err := w.file(s.Position.File)
			if err != nil {
				return err
			}
			if _, err := w.tx.Exec(`INSERT INTO finding_steps(finding_id,path,seq,kind,func,file_id,line,col,descr,callsite_id,to_func) VALUES(?,?,?,?,?,?,?,?,?,NULL,NULL)`,
				fd.ID, pi, seq, stepKind(s.Desc), s.Func, file, s.Position.Line, s.Position.Column, s.Desc); err != nil {
				return err
			}
		}
	}
	return nil
}

// stepKind is the first word of the description of a step ("call", "assign", "return", ...): the engine writes it so.
func stepKind(desc string) string {
	if i := strings.IndexAny(desc, " :"); i > 0 {
		return desc[:i]
	}
	return desc
}

func (w *findingWriter) uncertainty(u *taint.Uncertainty, finding string) error {
	file, err := w.file(u.Position.File)
	if err != nil {
		return err
	}
	var fn, fd any
	if u.Func != "" {
		fn = u.Func
	}
	if finding != "" {
		fd = finding
	}
	_, err = w.tx.Exec(`INSERT INTO uncertainties(kind,func,file_id,line,col,callsite_id,descr,finding_id) VALUES(?,?,?,?,?,NULL,?,?)`,
		u.Kind, fn, file, u.Position.Line, u.Position.Column, u.Detail, fd)
	return err
}

// FindingRec is a finding as the file holds it.
type FindingRec struct {
	ID, Rule, SourceSite, SinkSite, Kind string
	Severity                             string
	Steps                                []StepRec
}

// StepRec is a step of a finding's path.
type StepRec struct {
	Path, Seq int
	Kind      string
	Func      string
	Pos       ir.Position
	Desc      string
}

// UncertaintyRec is an uncertainty as the file holds it. Finding is empty when the report listed it alone.
type UncertaintyRec struct {
	Kind, Func, Desc, Finding string
	Pos                       ir.Position
}

// HasFindings says that the taint layer was written to the file (a file without it says nothing of whether the code has findings).
func (d *DB) HasFindings() bool {
	_, ok := d.meta[MetaFindings]
	return ok
}

// Findings reads the findings with their steps, ordered by id.
func (d *DB) Findings() ([]FindingRec, error) {
	rows, err := d.db.Query(`SELECT id, rule, source_site, sink_site, kind, coalesce(severity,'') FROM findings ORDER BY id`)
	if err != nil {
		return nil, err
	}
	var out []FindingRec
	for rows.Next() {
		var f FindingRec
		if err := rows.Scan(&f.ID, &f.Rule, &f.SourceSite, &f.SinkSite, &f.Kind, &f.Severity); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, f)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		sr, err := d.db.Query(`SELECT s.path, s.seq, s.kind, s.func, coalesce(f.path,''), s.line, s.col, s.descr
			FROM finding_steps s LEFT JOIN files f ON f.id = s.file_id WHERE s.finding_id = ? ORDER BY s.path, s.seq`, out[i].ID)
		if err != nil {
			return nil, err
		}
		for sr.Next() {
			var s StepRec
			if err := sr.Scan(&s.Path, &s.Seq, &s.Kind, &s.Func, &s.Pos.File, &s.Pos.Line, &s.Pos.Column, &s.Desc); err != nil {
				sr.Close()
				return nil, err
			}
			out[i].Steps = append(out[i].Steps, s)
		}
		sr.Close()
		if err := sr.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Uncertainties reads the uncertainties, in the order they were written.
func (d *DB) Uncertainties() ([]UncertaintyRec, error) {
	rows, err := d.db.Query(`SELECT u.kind, coalesce(u.func,''), coalesce(f.path,''), u.line, u.col, u.descr, coalesce(u.finding_id,'')
		FROM uncertainties u LEFT JOIN files f ON f.id = u.file_id ORDER BY u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UncertaintyRec
	for rows.Next() {
		var u UncertaintyRec
		if err := rows.Scan(&u.Kind, &u.Func, &u.Pos.File, &u.Pos.Line, &u.Pos.Column, &u.Desc, &u.Finding); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
