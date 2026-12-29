package graphdb

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/taint"
	"github.com/yagihash/rivus/internal/vcs"
)

// KindTaint is the kind of a finding: a flow from a source site to a sink site.
const KindTaint = "taint"

// MetaFindings is the meta key that says the taint layer was written (its value is the number of findings): a reader that finds the
// tables empty and no key does not take that for "the code has no findings".
const MetaFindings = "findings"

// Findings is what WriteFindings stores and ReadFindings gives back: the findings and the uncertainties of one report, and the
// run they come from.
type Findings struct {
	Findings []*taint.Finding
	// Uncertainties are the ones the report lists on its own (not the ones on a finding's path, which the findings carry).
	Uncertainties []*taint.Uncertainty
	Run           Run
	// Flags are the analysis flags that only the findings know (-categories and -skip-categories narrow what is reported, after the
	// graph was written): they are added to meta.flags, so that a reader can tell a narrowed list from the whole one.
	Flags map[string]string
	// Next, when it is not nil, is asked before each finding with how many were added: false ends the findings there.
	// It may then change Run and Uncertainties, which are added after them.
	Next func(written int) bool `json:"-"`
}

// Run is what the report says of the run as a whole.
type Run struct {
	// Incomplete and IncompleteReasons are summary.incomplete and summary.incomplete_reasons.
	Incomplete        bool
	IncompleteReasons []string
	// Target is the revision of the code (nil outside a git working tree).
	Target *vcs.Target
	Stats  taint.Stats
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
	for _, p := range []string{"journal_mode(DELETE)", "synchronous(OFF)", "locking_mode(EXCLUSIVE)", "temp_store(MEMORY)"} {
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
	for _, t := range []string{"uncertainty_candidates", "uncertainty_operands", "uncertainty_scc_packages", "uncertainties", "finding_conditional_unresolved_lists", "finding_conditional_unresolved", "finding_conditional_resolved", "finding_conditional_outcomes", "finding_conditionals", "finding_models", "finding_shared_state", "finding_other_source_vars", "finding_other_sources", "finding_guards", "finding_steps", "finding_paths", "finding_lists", "finding_fingerprints", "findings", "run_incomplete_reasons", "runs"} {
		if _, err := tx.Exec("DELETE FROM " + t); err != nil {
			return err
		}
	}
	fw := &findingWriter{tx: tx, files: map[string]int64{}, directives: newDirectiveRows(tx)}
	if err := fw.load(); err != nil {
		return err
	}
	written := 0
	for i, fd := range f.Findings {
		if f.Next != nil && !f.Next(written) {
			break
		}
		written++
		if err := fw.finding(i, fd); err != nil {
			return err
		}
		if err := fw.notes(fd.Uncertainties, noteAt{place: placeFinding, finding: fd.ID}); err != nil {
			return err
		}
		if err := fw.notes(fd.ReferenceNotes, noteAt{place: placeFindingRef, finding: fd.ID}); err != nil {
			return err
		}
	}
	if err := fw.notes(f.Uncertainties, noteAt{place: placeReport}); err != nil {
		return err
	}
	if err := fw.run(&f.Run); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT OR REPLACE INTO meta(key,value) VALUES(?,?)`, MetaFindings, fmt.Sprint(written)); err != nil {
		return err
	}
	if err := addMetaFlags(tx, f.Flags); err != nil {
		return err
	}
	return tx.Commit()
}

// addMetaFlags puts flags into the flags of meta (a record that is not there yet is made).
func addMetaFlags(tx *sql.Tx, add map[string]string) error {
	if len(add) == 0 {
		return nil
	}
	cur := map[string]string{}
	var s string
	switch err := tx.QueryRow(`SELECT value FROM meta WHERE key = 'flags'`).Scan(&s); {
	case err == sql.ErrNoRows:
	case err != nil:
		return err
	default:
		if err := json.Unmarshal([]byte(s), &cur); err != nil {
			return fmt.Errorf("the flags of the file: %w", err)
		}
		if cur == nil {
			cur = map[string]string{}
		}
	}
	for k, v := range add {
		cur[k] = v
	}
	b, err := json.Marshal(cur)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT OR REPLACE INTO meta(key,value) VALUES('flags',?)`, string(b))
	return err
}

type findingWriter struct {
	tx     *sql.Tx
	files  map[string]int64
	nextID int64

	directives directiveRows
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
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	return w.directives.load()
}

// place is the value of the file_id column of a position, and keeps what a //line directive gives the position.
func (w *findingWriter) place(p ir.Position) (any, error) {
	id, err := w.file(p.File)
	if err != nil || id == 0 {
		return nil, err
	}
	return id, w.directives.add(id, p)
}

func (w *findingWriter) file(p string) (int64, error) {
	if p == "" {
		return 0, nil
	}
	if id, ok := w.files[p]; ok {
		return id, nil
	}
	w.nextID++
	if _, err := w.tx.Exec(`INSERT INTO files(id,path,sha256,size,kind) VALUES(?,?,NULL,NULL,'position')`, w.nextID, p); err != nil {
		return 0, err
	}
	w.files[p] = w.nextID
	return w.nextID, nil
}

func (w *findingWriter) finding(seq int, fd *taint.Finding) error {
	if _, err := w.tx.Exec(`INSERT INTO findings(id,seq,rule,source_site,sink_site,kind,severity,confidence,path_steps,reachability,reachability_note,
		dispatch_widened,dispatch_candidates,other_sources_count) VALUES(?,?,?,?,?,?,NULL,?,?,?,?,?,?,?)`,
		fd.ID, seq, fd.Category, fd.Source.ID, fd.Sink.ID, KindTaint, fd.Confidence, fd.PathSteps, fd.Reachability, fd.ReachabilityNote,
		fd.DispatchWidened, fd.DispatchCandidates, fd.OtherSourcesCount); err != nil {
		return err
	}
	for list, vs := range map[string][]string{listLabels: fd.Labels, listCategories: fd.Categories, listFlatCauses: fd.FlatCauses, listThroughSCC: fd.ThroughCoarsenedSCC} {
		for i, v := range vs {
			if _, err := w.tx.Exec(`INSERT INTO finding_lists(finding_id,list,seq,value) VALUES(?,?,?,?)`, fd.ID, list, i, v); err != nil {
				return err
			}
		}
	}
	for name, hash := range fd.Fingerprint {
		if _, err := w.tx.Exec(`INSERT INTO finding_fingerprints(finding_id,name,hash) VALUES(?,?,?)`, fd.ID, name, hash); err != nil {
			return err
		}
	}
	if err := w.models(fd); err != nil {
		return err
	}
	if err := w.conditionals(fd); err != nil {
		return err
	}
	if err := w.guards(fd); err != nil {
		return err
	}
	for i, o := range fd.OtherSources {
		if _, err := w.tx.Exec(`INSERT INTO finding_other_sources(finding_id,seq,site_id,path_steps,uncertainties,dispatch_widened,dispatch_candidates,reachability) VALUES(?,?,?,?,?,?,?,?)`,
			fd.ID, i, o.ID, o.PathSteps, o.Uncertainties, o.DispatchWidened, o.DispatchCandidates, o.Reachability); err != nil {
			return err
		}
		for n, v := range o.ViaSharedState {
			if _, err := w.tx.Exec(`INSERT INTO finding_other_source_vars(finding_id,seq,n,name) VALUES(?,?,?,?)`, fd.ID, i, n, v); err != nil {
				return err
			}
		}
	}
	for pi := range fd.Paths {
		if _, err := w.tx.Exec(`INSERT INTO finding_paths(finding_id,path,omitted_steps) VALUES(?,?,?)`, fd.ID, pi, fd.Paths[pi].OmittedSteps); err != nil {
			return err
		}
		for seq, s := range fd.Paths[pi].StepList() {
			file, err := w.place(s.Position)
			if err != nil {
				return err
			}
			if _, err := w.tx.Exec(`INSERT INTO finding_steps(finding_id,path,seq,kind,func,file_id,line,col,descr,callsite_id,to_func,offset,snippet,flat) VALUES(?,?,?,?,?,?,?,?,?,NULL,NULL,?,?,?)`,
				fd.ID, pi, seq, stepKind(s.Desc), s.Func, file, s.Position.Line, s.Position.Column, s.Desc, s.Position.Offset, s.Snippet, s.Flat); err != nil {
				return err
			}
			if s.Model != nil {
				if err := w.model(s.Model, fd.ID, scopeStep, pi, seq); err != nil {
					return err
				}
			}
			if err := w.notes(s.Notes, noteAt{place: placeStep, finding: fd.ID, path: pi, seq: seq}); err != nil {
				return err
			}
			if err := w.notes(s.ReferenceNotes, noteAt{place: placeStepRef, finding: fd.ID, path: pi, seq: seq}); err != nil {
				return err
			}
		}
	}
	return nil
}

// run writes the one row of the run, and the reasons it did not finish.
func (w *findingWriter) run(r *Run) error {
	stats, err := json.Marshal(r.Stats)
	if err != nil {
		return err
	}
	var rev any
	if r.Target != nil {
		rev = r.Target.Revision
	}
	if _, err := w.tx.Exec(`INSERT INTO runs(id,incomplete,target_revision,stats) VALUES(1,?,?,?)`, r.Incomplete, rev, string(stats)); err != nil {
		return err
	}
	for i, reason := range r.IncompleteReasons {
		if _, err := w.tx.Exec(`INSERT INTO run_incomplete_reasons(seq,reason) VALUES(?,?)`, i, reason); err != nil {
			return err
		}
	}
	return nil
}

// The names of the lists of a finding (finding_lists.list).
const (
	listLabels     = "labels"
	listCategories = "categories"
	listFlatCauses = "flat_causes"
	listThroughSCC = "through_coarsened_scc"
)

// stepKind is the first word of the description of a step ("call", "assign", "return", ...): the engine writes it so.
func stepKind(desc string) string {
	if i := strings.IndexAny(desc, " :"); i > 0 {
		return desc[:i]
	}
	return desc
}

// HasFindings says that the taint layer was written to the file (a file without it says nothing of whether the code has findings).
func (d *DB) HasFindings() bool {
	_, ok := d.meta[MetaFindings]
	return ok
}

// ReadFindings makes the findings, the uncertainties and the run back from the rows, in the order of the report.
func (d *DB) ReadFindings() (*Findings, error) {
	out := &Findings{Findings: []*taint.Finding{}}
	byID := map[string]*taint.Finding{}
	rows, err := d.db.Query(`SELECT id, rule, confidence, path_steps, reachability, reachability_note, dispatch_widened, dispatch_candidates,
		other_sources_count, source_site, sink_site FROM findings ORDER BY seq`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		f := &taint.Finding{}
		if err := rows.Scan(&f.ID, &f.Category, &f.Confidence, &f.PathSteps, &f.Reachability, &f.ReachabilityNote, &f.DispatchWidened,
			&f.DispatchCandidates, &f.OtherSourcesCount, &f.Source.ID, &f.Sink.ID); err != nil {
			rows.Close()
			return nil, err
		}
		f.Labels = []string{}
		f.Fingerprint = map[string]string{}
		out.Findings = append(out.Findings, f)
		byID[f.ID] = f
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := d.readSites(out.Findings); err != nil {
		return nil, err
	}
	if err := d.readLists(byID); err != nil {
		return nil, err
	}
	own, stepNotes, err := d.readNotes(byID)
	if err != nil {
		return nil, err
	}
	out.Uncertainties = own
	if err := d.readModels(byID, stepNotes); err != nil {
		return nil, err
	}
	if err := d.readConditionals(byID); err != nil {
		return nil, err
	}
	if err := d.readGuards(byID); err != nil {
		return nil, err
	}
	if err := d.readPaths(byID, stepNotes); err != nil {
		return nil, err
	}
	if out.Run, err = d.readRun(); err != nil {
		return nil, err
	}
	return out, nil
}

func (d *DB) readLists(byID map[string]*taint.Finding) error {
	rows, err := d.db.Query(`SELECT finding_id, list, value FROM finding_lists ORDER BY finding_id, list, seq`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, list, v string
		if err := rows.Scan(&id, &list, &v); err != nil {
			return err
		}
		f := byID[id]
		if f == nil {
			return fmt.Errorf("%s: a list %q is kept for the finding %s, which the file does not hold", d.Path, list, id)
		}
		switch list {
		case listLabels:
			f.Labels = append(f.Labels, v)
		case listCategories:
			f.Categories = append(f.Categories, v)
		case listFlatCauses:
			f.FlatCauses = append(f.FlatCauses, v)
		case listThroughSCC:
			f.ThroughCoarsenedSCC = append(f.ThroughCoarsenedSCC, v)
		default:
			return fmt.Errorf("%s: the finding %s has a list %q that this rivus does not know", d.Path, id, list)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	fp, err := d.db.Query(`SELECT finding_id, name, hash FROM finding_fingerprints`)
	if err != nil {
		return err
	}
	defer fp.Close()
	for fp.Next() {
		var id, name, hash string
		if err := fp.Scan(&id, &name, &hash); err != nil {
			return err
		}
		f := byID[id]
		if f == nil {
			return fmt.Errorf("%s: a fingerprint is kept for the finding %s, which the file does not hold", d.Path, id)
		}
		f.Fingerprint[name] = hash
	}
	return fp.Err()
}

func (d *DB) readPaths(byID map[string]*taint.Finding, notes map[stepKey]*stepNotes) error {
	given, err := d.directives()
	if err != nil {
		return err
	}
	rows, err := d.db.Query(`SELECT p.finding_id, p.path, p.omitted_steps, s.seq, s.func, coalesce(f.path,''), s.line, s.col, s.descr, s.offset, s.snippet, s.flat
		FROM finding_paths p
		LEFT JOIN finding_steps s ON s.finding_id = p.finding_id AND s.path = p.path
		LEFT JOIN files f ON f.id = s.file_id ORDER BY p.finding_id, p.path, s.seq`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type pathKey struct {
		id   string
		path int
	}
	steps := map[pathKey][]taint.Step{}
	omitted := map[pathKey]int{}
	var order []pathKey
	for rows.Next() {
		var k pathKey
		var om int
		var seq sql.NullInt64
		var fn, file sql.NullString
		var line, col sql.NullInt64
		var desc, snippet, flat sql.NullString
		var offset sql.NullInt64
		if err := rows.Scan(&k.id, &k.path, &om, &seq, &fn, &file, &line, &col, &desc, &offset, &snippet, &flat); err != nil {
			return err
		}
		if _, ok := omitted[k]; !ok {
			omitted[k] = om
			order = append(order, k)
		}
		if seq.Valid {
			st := taint.Step{Func: fn.String, Desc: desc.String, Snippet: snippet.String, Flat: flat.String,
				Position: ir.Position{File: file.String, Line: int(line.Int64), Column: int(col.Int64), Offset: int(offset.Int64)}}
			given.apply(&st.Position)
			if n := notes[stepKey{k.id, k.path, int(seq.Int64)}]; n != nil {
				st.Notes, st.ReferenceNotes, st.Model = n.notes, n.reference, n.model
			}
			steps[k] = append(steps[k], st)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, k := range order {
		f := byID[k.id]
		if f == nil {
			return fmt.Errorf("%s: a path is kept for the finding %s, which the file does not hold", d.Path, k.id)
		}
		f.Paths = append(f.Paths, taint.NewPath(steps[k], omitted[k]))
	}
	return nil
}

func (d *DB) readRun() (Run, error) {
	var r Run
	var rev sql.NullString
	var stats string
	if err := d.db.QueryRow(`SELECT incomplete, target_revision, stats FROM runs WHERE id = 1`).Scan(&r.Incomplete, &rev, &stats); err != nil {
		return r, fmt.Errorf("%s: the run of the taint layer: %w", d.Path, err)
	}
	if rev.Valid {
		r.Target = &vcs.Target{Revision: rev.String}
	}
	if err := json.Unmarshal([]byte(stats), &r.Stats); err != nil {
		return r, fmt.Errorf("%s: the stats of the run: %w", d.Path, err)
	}
	r.IncompleteReasons = []string{}
	rows, err := d.db.Query(`SELECT reason FROM run_incomplete_reasons ORDER BY seq`)
	if err != nil {
		return r, err
	}
	defer rows.Close()
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return r, err
		}
		r.IncompleteReasons = append(r.IncompleteReasons, s)
	}
	return r, rows.Err()
}

// RoleRef is a site as a finding names it, with its role (source or sink).
type RoleRef struct {
	Role string
	taint.SiteRef
}

// SiteRefs lists the sites in the order of their IDs, each as a finding names it.
func (d *DB) SiteRefs() ([]RoleRef, error) {
	given, err := d.directives()
	if err != nil {
		return nil, err
	}
	rows, err := d.db.Query(`SELECT s.id, s.role, s.symbol, s.func_name, coalesce(f.path,''), s.line, s.col, s.offset, s.snippet
		FROM sites s LEFT JOIN files f ON f.id = s.file_id ORDER BY s.id`)
	if err != nil {
		return nil, err
	}
	var out []RoleRef
	idx := map[string]int{}
	for rows.Next() {
		var r RoleRef
		p := &r.Position
		if err := rows.Scan(&r.ID, &r.Role, &r.Symbol, &r.Func, &p.File, &p.Line, &p.Column, &p.Offset, &r.Snippet); err != nil {
			rows.Close()
			return nil, err
		}
		given.apply(p)
		idx[r.ID] = len(out)
		out = append(out, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	fp, err := d.db.Query(`SELECT site_id, name, hash FROM site_fingerprints`)
	if err != nil {
		return nil, err
	}
	defer fp.Close()
	for fp.Next() {
		var id, name, hash string
		if err := fp.Scan(&id, &name, &hash); err != nil {
			return nil, err
		}
		i, ok := idx[id]
		if !ok {
			return nil, fmt.Errorf("%s: a fingerprint names the site %s, which the file does not hold", d.Path, id)
		}
		r := &out[i]
		if r.Fingerprint == nil {
			r.Fingerprint = map[string]string{}
		}
		r.Fingerprint[name] = hash
	}
	return out, fp.Err()
}

// readSites fills the source, the sink and the other sources of the findings from the sites they name.
func (d *DB) readSites(fs []*taint.Finding) error {
	all, err := d.SiteRefs()
	if err != nil {
		return err
	}
	byID := make(map[string]taint.SiteRef, len(all))
	for _, r := range all {
		byID[r.ID] = r.SiteRef
	}
	site := func(finding, id string) (taint.SiteRef, error) {
		r, ok := byID[id]
		if !ok {
			return r, fmt.Errorf("%s: the finding %s names the site %s, which the file does not hold", d.Path, finding, id)
		}
		return r, nil
	}
	for _, f := range fs {
		if f.Source, err = site(f.ID, f.Source.ID); err != nil {
			return err
		}
		if f.Sink, err = site(f.ID, f.Sink.ID); err != nil {
			return err
		}
		f.Flow = taint.FlowID(f.Source, f.Sink) // made of the two places, so it is not stored
	}
	rows, err := d.db.Query(`SELECT finding_id, seq, site_id, path_steps, uncertainties, dispatch_widened, dispatch_candidates, reachability
		FROM finding_other_sources ORDER BY finding_id, seq`)
	if err != nil {
		return err
	}
	type key struct {
		id  string
		seq int
	}
	byFinding := map[string]*taint.Finding{}
	for _, f := range fs {
		byFinding[f.ID] = f
	}
	for rows.Next() {
		var k key
		var o taint.OtherSource
		if err := rows.Scan(&k.id, &k.seq, &o.ID, &o.PathSteps, &o.Uncertainties, &o.DispatchWidened, &o.DispatchCandidates, &o.Reachability); err != nil {
			rows.Close()
			return err
		}
		if o.SiteRef, err = site(k.id, o.ID); err != nil {
			rows.Close()
			return err
		}
		o.Snippet = ""
		f := byFinding[k.id]
		if f == nil {
			rows.Close()
			return fmt.Errorf("%s: another source is listed for the finding %s, which the file does not hold", d.Path, k.id)
		}
		f.OtherSources = append(f.OtherSources, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	vars, err := d.db.Query(`SELECT finding_id, seq, name FROM finding_other_source_vars ORDER BY finding_id, seq, n`)
	if err != nil {
		return err
	}
	defer vars.Close()
	for vars.Next() {
		var k key
		var name string
		if err := vars.Scan(&k.id, &k.seq, &name); err != nil {
			return err
		}
		f := byFinding[k.id]
		if f == nil || k.seq < 0 || k.seq >= len(f.OtherSources) {
			vars.Close()
			return fmt.Errorf("%s: a variable is listed for the other source %d of the finding %s, which the file does not hold", d.Path, k.seq, k.id)
		}
		f.OtherSources[k.seq].ViaSharedState = append(f.OtherSources[k.seq].ViaSharedState, name)
	}
	return vars.Err()
}
