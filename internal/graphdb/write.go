package graphdb

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "modernc.org/sqlite" // the driver: pure Go, no cgo

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// FileRec is a file: the ones the load read have a hash of the content.
type FileRec struct {
	// Path is the name the positions use: relative to the analysed directory
	// when the file is inside it, else absolute.
	Path   string `json:"path"`
	SHA256 string `json:"sha256,omitempty"`
	Size   int64  `json:"size,omitempty"`
	// Kind: source, dep, stdlib, module, lock, tree, ir, rules, position.
	Kind string `json:"kind"`
}

// Layer is a part of the file and its version.
type Layer struct {
	Name      string `json:"name"`
	Version   int    `json:"version"`
	CreatedAt string `json:"created_at"`
}

// Meta is what the file says about how and when it was made.
type Meta struct {
	RivusVersion string
	CreatedAt    time.Time
	SourceHash   string
	// Dir is the analysed directory (absolute).
	Dir       string
	Languages []string
	// Flags are the analysis flags as the command line gave them.
	Flags map[string]string
	// KeyConfig is everything but the files that the source hash is made of.
	KeyConfig map[string]string
	// Manifest is the hash of the list of the files of the tree; Roots are the
	// directories it was listed from.
	Manifest string
	Roots    []string
	Revision string
	// Unread is what was in the run of this build and was not read (nil: not recorded). Not in the key: it is
	// made of what the load said, and the key already holds the sources and the flags.
	Unread *Unread
	// Flow says that the graph is written after the taint analysis, with what it followed at the calls of function values.
	Flow bool
}

// Unread is what the code of the project holds that the structure layer does not: the packages, crates and files
// that the load could not read (a type error, a failed read, a unit the extractor dropped). The build tags, the
// cfg and features, and the tests are not here: they are not in the run that the index stands for (the flags and
// key_config say which configuration it is). A file made before this was recorded has no "unread" in its meta.
type Unread struct {
	FailedPackages int      `json:"failed_packages"`
	FailedExamples []string `json:"failed_examples,omitempty"` // at most 5
	// Counted are the kinds of unread code that the extractors of the languages of this index count ("go:failed_packages").
	// Uncounted are the kinds that an extractor does not report at all ("dart:failed_files", "rust:failed_crates"): a
	// language that does not count a kind has no zero for it, only "not known". An index with an uncounted kind
	// cannot say that nothing was left out.
	Counted   []string `json:"counted,omitempty"`
	Uncounted []string `json:"uncounted,omitempty"`
	// SkippedDirs is the number of directories of the project that an extractor did not read because of where they are
	// (hidden, `build` at the top). A range declaration: it does not make "no path" not exhaustive (path says it in limits).
	SkippedDirs int `json:"skipped_dirs,omitempty"`
	// OutsideBuildFiles is the number of files that the build constraints leave out of the configuration of this index
	// (a range declaration, like SkippedDirs).
	OutsideBuildFiles int `json:"outside_build_files,omitempty"`
	// SkippedLanguages are the languages of the directory that were not read at all, and why ("declined", "no-terminal",
	// "not-installed", "no-sandbox"). Not a failed package: a "no path" in an index with one is not exhaustive.
	SkippedLanguages []SkippedLanguage `json:"skipped_languages,omitempty"`
}

// SkippedLanguage is a language of the project that this index does not hold, and why.
type SkippedLanguage struct {
	Lang string `json:"lang"`
	Why  string `json:"why"`
}

// Input is what Write stores.
type Input struct {
	Graph *sg.Program
	Sites []*sites.Site
	// BodyHash is the hash of the normalized body of a function, by its ID.
	BodyHash map[string]string
	Files    []FileRec
	Meta     Meta
	// Rules are the models of the analysis: the rows of `calls` of a library function say which function it runs
	// (rowCallbacks). nil: none.
	Rules *model.Rules
}

// Counts are the numbers of rows of the tables.
type Counts struct {
	Funcs         int `json:"functions"`
	FuncsWithBody int `json:"functions_with_body"`
	CallSites     int `json:"call_sites"`
	Edges         int `json:"edges"`
	Refs          int `json:"refs"`
	Sites         int `json:"sites"`
	Files         int `json:"files"`
}

// LangOf tells the language of a function by its ID.
func LangOf(fid string) ir.Lang { return ir.LangOf(ir.FuncID(fid)) }

// Write makes the file at path (a file already there is replaced): the data is
// written to a file beside it, which is moved into place when it is complete,
// so that a reader never sees half of one.
func Write(path string, in *Input) (*Counts, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	removeStaleTemps(path)
	tmpName := fmt.Sprintf("%s.tmp-%d", path, os.Getpid())
	done := false
	defer func() {
		if !done {
			os.Remove(tmpName)
		}
	}()
	c, err := write(tmpName, in)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(tmpName, 0o600); err != nil {
		return nil, err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return nil, err
	}
	done = true
	return c, nil
}

// removeStaleTemps removes what an earlier run that was stopped left beside the file (FILE.tmp-<pid>). The temporary file of a
// process that is still alive is another run writing to the same path: it is left, and so is the file itself (the old data stays
// until a complete one replaces it). Our own pid's is a leftover of this process.
func removeStaleTemps(path string) {
	prefix := path + ".tmp-"
	left, _ := filepath.Glob(globEscape(prefix) + "*")
	for _, f := range left {
		pid, err := strconv.Atoi(strings.TrimPrefix(f, prefix))
		if err == nil && pid != os.Getpid() && pidAlive(pid) && !oldTemp(f) {
			continue
		}
		os.Remove(f)
	}
}

// staleTempAge is how old a temporary file is when it is taken for a leftover whoever the pid is now (a pid is used again).
const staleTempAge = 24 * time.Hour

func oldTemp(f string) bool {
	st, err := os.Stat(f)
	return err == nil && time.Since(st.ModTime()) > staleTempAge
}

// pidAlive tells whether a process of the pid exists (a process of another user does: EPERM).
func pidAlive(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = p.Signal(syscall.Signal(0))
	return err == nil || errors.Is(err, syscall.EPERM)
}

func globEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, "*", `\*`, "?", `\?`, "[", `\[`).Replace(s)
}

// writeStage, when set (tests only), is called between the steps of a write and may fail it, to stop one halfway.
var writeStage func(stage string) error

func stage(name string) error {
	if writeStage == nil {
		return nil
	}
	return writeStage(name)
}

// ordered returns the input in the order the rows are written: by the ID (path for files), so that the same input gives the same
// file whatever order the extractors and the maps gave it.
func ordered(in *Input) (files []FileRec, funcs []*sg.Func, st []*sites.Site) {
	files = append(files, in.Files...)
	sort.SliceStable(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	funcs = append(funcs, in.Graph.Funcs...)
	sort.SliceStable(funcs, func(i, j int) bool { return funcs[i].ID < funcs[j].ID })
	st = append(st, in.Sites...)
	sort.SliceStable(st, func(i, j int) bool { return st[i].ID < st[j].ID })
	return
}

type writer struct {
	tx      *sql.Tx
	fileIDs map[string]int64
	funcIDs map[string]int64
	nFiles  int64
	nFuncs  int64
	// syncStar moves the edges of the calls of Dart sync* functions to the loops that run their bodies (syncstar.go).
	syncStar *syncStar
	rules    *model.Rules
	// flow is whether the graph is written after the taint analysis (LayerFlow).
	flow bool
	// closureRefs are the rows of refs of the kind RefClosure, by where the closure is made: edge_contexts names them.
	closureRefs map[closureKey]int64

	insFile, insFunc, insCall, insEdge, insSite, insRef *sql.Stmt
}

func write(path string, in *Input) (*Counts, error) {
	// the path goes into a URI (as Open does): a # ? or % in a directory name would cut it or be read as an escape, and the data would
	// go to another file while the empty one that is here is moved into place
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	q := url.Values{}
	for _, p := range []string{"journal_mode(OFF)", "synchronous(OFF)", "locking_mode(EXCLUSIVE)", "temp_store(MEMORY)"} {
		q.Add("_pragma", p)
	}
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(fmt.Sprintf("PRAGMA user_version = %d", SchemaVersion)); err != nil {
		return nil, err
	}
	if _, err := db.Exec(createTables); err != nil {
		return nil, err
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	w := &writer{tx: tx, fileIDs: map[string]int64{}, funcIDs: map[string]int64{}, closureRefs: map[closureKey]int64{}, syncStar: newSyncStar(in.Graph), rules: in.Rules, flow: in.Meta.Flow}
	for _, p := range []struct {
		dst **sql.Stmt
		q   string
	}{
		{&w.insFile, `INSERT INTO files(id,path,sha256,size,kind) VALUES(?,?,?,?,?)`},
		{&w.insFunc, `INSERT INTO funcs(id,fid,symbol,file_id,line,col,offset,entry,init,dep,exported,has_body,lang,body_hash) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`},
		{&w.insCall, `INSERT INTO callsites(func_id,file_id,line,col,offset,kind,callee,ncand,is_go,implicit_unknown) VALUES(?,?,?,?,?,?,?,?,?,?)`},
		{&w.insEdge, `INSERT INTO edges(callsite_id,from_func,to_func,kind,ncand,layer,basis,basis_ref) VALUES(?,?,?,?,?,?,?,?)`},
		{&w.insRef, `INSERT INTO refs(owner_func,file_id,line,col,offset,target_func,via_callee,kind) VALUES(?,?,?,?,?,?,?,?)`},
		{&w.insSite, `INSERT INTO sites(id,role,kind,func_id,symbol,category,labels,file_id,line,col,offset,callsite_id,callee,func_name,snippet) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`},
	} {
		if *p.dst, err = tx.Prepare(p.q); err != nil {
			return nil, err
		}
	}

	files, funcs, siteList := ordered(in)
	for _, f := range files {
		if _, err := w.file(f.Path, f.SHA256, f.Size, f.Kind); err != nil {
			return nil, err
		}
	}
	// the functions that have a body, in a fixed order
	for _, fn := range funcs {
		if _, err := w.funcRow(fn.ID, fn.Symbol, fn.Pos, true, fn, in.BodyHash[fn.ID]); err != nil {
			return nil, err
		}
	}
	// the call sites, and the edges
	callAt := map[callKey]int64{}
	var assumed []assumedClosure
	var counts Counts
	if err := stage("funcs"); err != nil {
		return nil, err
	}
	for _, fn := range funcs {
		fid := w.funcIDs[fn.ID]
		n, err := w.refs(fn, fid)
		if err != nil {
			return nil, err
		}
		counts.Refs += n
		for _, b := range fn.Blocks {
			for _, ins := range b.Instrs {
				if ins.Op == ir.OpMakeClosure && ins.AssumedCallee != "" {
					// the make site is not a call: the closure is the ref of the kind RefClosure that refs wrote, and the calls of
					// the structure layer that reach it get their context after all of them are written
					pos := ins.Pos
					if pos.File == "" {
						pos.File = fn.Pos.File
					}
					assumed = append(assumed, assumedClosure{key: closureKey{fid: string(fn.ID), target: string(ins.AssumedCallee), file: pos.File, offset: pos.Offset}, target: string(ins.AssumedCallee)})
					continue
				}
				if ins.Op != ir.OpCall || ins.Callee == nil || w.syncStar.deferred(ins) {
					continue
				}
				id, ne, err := w.callSite(fn, fid, ins)
				if err != nil {
					return nil, err
				}
				counts.CallSites++
				counts.Edges += ne
				pos := ins.Pos
				if pos.File == "" {
					pos.File = fn.Pos.File
				}
				callAt[callKey{fn.ID, pos.File, pos.Offset}] = id
			}
		}
	}
	if err := w.edgeContexts(assumed); err != nil {
		return nil, err
	}
	for _, s := range siteList {
		if err := w.site(s, callAt); err != nil {
			return nil, err
		}
	}
	counts.Sites = len(in.Sites)

	if err := writeMeta(tx, in, &counts, w); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if _, err := db.Exec(createIndexes); err != nil {
		return nil, err
	}
	if _, err := db.Exec("PRAGMA optimize"); err != nil {
		return nil, err
	}
	counts.Funcs = int(w.nFuncs)
	counts.Files = int(w.nFiles)
	counts.FuncsWithBody = len(in.Graph.Funcs)
	return &counts, nil
}

// refs adds the references of a function: where it names a function as a value.
// It is what sg.Program.Reachable follows (an argument of an instruction that is
// a function), and a closure made with captured values, which Reachable does not
// follow (a closure that is not called there is not reached by it). The position
// is that of the instruction that holds the reference (the call, for an argument).
func (w *writer) refs(fn *sg.Func, owner int64) (int, error) {
	type ref struct {
		target ir.FuncID
		symbol string
		pos    ir.Pos
		via    string
		kind   string
	}
	var rows []ref
	closure := map[*sg.Instr]int{}
	seen := map[ref]bool{}
	add := func(r ref) int {
		if r.pos.File == "" {
			r.pos.File = fn.Pos.File
		}
		if seen[r] {
			return -1
		}
		seen[r] = true
		rows = append(rows, r)
		return len(rows) - 1
	}
	for _, b := range fn.Blocks {
		for _, ins := range b.Instrs {
			if ins.Op == ir.OpMakeClosure && ins.IR != nil && len(ins.Args) > 0 && ins.IR.Func != "" {
				if i := add(ref{target: ins.IR.Func, pos: ins.Pos, kind: RefClosure}); i >= 0 {
					closure[ins] = i
				}
			}
			// a closure of Rust that captured values: the alloc of its environment (Reachable follows it)
			if f := fn.Prog.EnvClosures[ins]; f != nil {
				if i := add(ref{target: ir.FuncID(f.ID), symbol: f.Symbol, pos: ins.Pos, kind: RefClosure}); i >= 0 {
					closure[ins] = i
				}
			}
		}
	}
	for _, b := range fn.Blocks {
		for _, ins := range b.Instrs {
			via := ""
			call := ins.Op == ir.OpCall && ins.Callee != nil
			if call {
				via = ins.Callee.Symbol
				if via == "" {
					via = string(ins.StaticID)
				}
			}
			for _, a := range ins.Args {
				if a == nil {
					continue
				}
				k := a.FuncRef() // a function item made a function pointer (Rust convert) too
				switch {
				case k != nil && k.FuncID != "":
					sym := ""
					if k.Fn != nil {
						sym = k.Fn.Symbol
					}
					r := ref{target: k.FuncID, symbol: sym, pos: ins.Pos, kind: RefOther}
					if call {
						r.via, r.kind = via, RefArg
					}
					add(r)
				case call && a.Kind == sg.KResult && a.Instr != nil:
					if i, ok := closure[a.Instr]; ok && rows[i].via == "" {
						rows[i].via = via
					}
				}
			}
		}
	}
	// a reference that has no place in the source (the conversion that the builder makes of a function to a named function type)
	// is the same reference as the one with a place, of the same function, how and through the same call: it is listed once
	placed := map[ref]bool{}
	for _, r := range rows {
		if r.pos.Line != 0 {
			placed[ref{target: r.target, via: r.via, kind: r.kind}] = true
		}
	}
	kept := rows[:0]
	for _, r := range rows {
		if r.pos.Line == 0 && placed[ref{target: r.target, via: r.via, kind: r.kind}] {
			continue
		}
		kept = append(kept, r)
	}
	rows = kept
	for _, r := range rows {
		file, err := w.file(r.pos.File, "", 0, "position")
		if err != nil {
			return 0, err
		}
		sym := r.symbol
		if sym == "" {
			sym = string(r.target)
		}
		to, err := w.funcRow(string(r.target), sym, ir.Pos{}, false, nil, "")
		if err != nil {
			return 0, err
		}
		var via any
		if r.via != "" {
			via = r.via
		}
		res, err := w.insRef.Exec(owner, nullInt(file), r.pos.Line, r.pos.Col, r.pos.Offset, to, via, r.kind)
		if err != nil {
			return 0, err
		}
		if r.kind == RefClosure {
			if id, err := res.LastInsertId(); err == nil {
				w.closureRefs[closureKey{fid: string(fn.ID), target: string(r.target), file: r.pos.File, offset: r.pos.Offset}] = id
			}
		}
	}
	return len(rows), nil
}

type callKey struct {
	fid, file string
	offset    int
}

// edge adds an edge with its layer and basis. lang is the language of the caller (it tells the basis of a call of a function value).
func (w *writer) edge(cs, from, to int64, kind string, ncand int, lang ir.Lang) error {
	layer, basis := edgeLayerBasis(kind, string(lang))
	_, err := w.insEdge.Exec(cs, from, to, kind, ncand, layer, basis, nil)
	return err
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (w *writer) file(path, sum string, size int64, kind string) (int64, error) {
	if path == "" {
		return 0, nil
	}
	if id, ok := w.fileIDs[path]; ok {
		return id, nil
	}
	w.nFiles++
	id := w.nFiles
	var s, z any
	if sum != "" {
		s, z = sum, size
	}
	if _, err := w.insFile.Exec(id, path, s, z, kind); err != nil {
		return 0, err
	}
	w.fileIDs[path] = id
	return id, nil
}

func nullInt(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// funcRow adds a function. A callee without a body is added the first time an
// edge needs it, with what the call says of it.
func (w *writer) funcRow(fid, symbol string, pos ir.Pos, body bool, fn *sg.Func, bodyHash string) (int64, error) {
	if id, ok := w.funcIDs[fid]; ok {
		return id, nil
	}
	file, err := w.file(pos.File, "", 0, "position")
	if err != nil {
		return 0, err
	}
	w.nFuncs++
	id := w.nFuncs
	var entry, init, dep, exported bool
	if fn != nil {
		entry, init, dep, exported = fn.Entry, fn.Init, fn.Dep, fn.Exported
	}
	var bh any
	if bodyHash != "" {
		bh = bodyHash
	}
	if _, err := w.insFunc.Exec(id, fid, symbol, nullInt(file), pos.Line, pos.Col, pos.Offset,
		b2i(entry), b2i(init), b2i(dep), b2i(exported), b2i(body), LangOf(fid), bh); err != nil {
		return 0, err
	}
	w.funcIDs[fid] = id
	return id, nil
}

// assumedClosure is a make_closure that the analysis applied where it is made (assumed_call).
type assumedClosure struct {
	key    closureKey
	target string
}

// closureKey is where a closure is made: the function, the closure and the position of the make.
type closureKey struct {
	fid, target, file string
	offset            int
}

// edgeContexts says, for each closure that the analysis applied where it is made, which calls of the structure layer were followed
// when it was passed: the calls of a function value that reach the closure (valuecalls resolved them from the real callers). The
// make site is not a call, so no call or edge is made for it; the row only joins an edge that is already there to the place that
// made the closure. It cannot tell which caller passed it (a closure that several callers reach has all of their calls).
func (w *writer) edgeContexts(list []assumedClosure) error {
	for _, a := range list {
		ref, ok := w.closureRefs[a.key]
		to, has := w.funcIDs[a.target]
		if !ok || !has {
			continue
		}
		if _, err := w.tx.Exec(`INSERT OR IGNORE INTO edge_contexts(edge_id, ref_id) SELECT rowid, ? FROM edges WHERE to_func = ? AND layer = ? AND kind = ?`,
			ref, to, LayerStructure, KindValue); err != nil {
			return err
		}
	}
	return nil
}

// callSite adds a call and the edges from it, and returns its row and the number of edges.
func (w *writer) callSite(fn *sg.Func, from int64, in *sg.Instr) (int64, int, error) {
	pos := in.Pos
	if pos.File == "" {
		pos.File = fn.Pos.File
	}
	file, err := w.file(pos.File, "", 0, "position")
	if err != nil {
		return 0, 0, err
	}
	kind := KindStatic
	switch in.Callee.Kind {
	case ir.CalleeDynamic:
		kind = KindInterface
	case ir.CalleeValue:
		kind = KindValue
		if calledClosure(in) {
			kind = KindStatic
		}
	case ir.CalleeStatic:
		// The Dart extractor writes a call of an instance member whose class has one candidate as a static call
		// (Callee.ClosedWorld). The kind is how the call is written, as for Go: a call through a receiver is "interface"
		// whatever the number of candidates, and the one function is the callee.
		if in.Callee.ClosedWorld {
			kind = KindInterface
		}
	}
	type target struct{ id, symbol string }
	var targets []target
	seen := map[string]bool{}
	add := func(id ir.FuncID, symbol string) {
		if id == "" || seen[string(id)] {
			return
		}
		seen[string(id)] = true
		targets = append(targets, target{string(id), symbol})
	}
	switch in.Callee.Kind {
	case ir.CalleeStatic:
		if in.StaticID == "" {
			kind = KindBuiltin
		}
		add(in.StaticID, in.Callee.Symbol)
	default:
		add(in.StaticID, "")
		syms := map[ir.FuncID]string{}
		for _, c := range in.Callee.ValueCands {
			syms[c.ID] = c.Symbol
		}
		for _, id := range in.Candidates {
			add(id, syms[id])
		}
	}
	// the name of the method or function the call names, when no function says it
	var callee any
	if (kind != KindStatic || len(targets) == 0) && in.Callee.Symbol != "" {
		callee = in.Callee.Symbol
	}
	implicit, unknown := implicitOf(in)
	// Dart has its own (dartImplicit, from the same rows, with the sync controllers moving the edge to the add)
	if rows, all := rowCallbacks(w.rules, in); len(rows) > 0 && LangOf(string(fn.ID)) != ir.LangDart {
		implicit = append(append([]ir.FuncID(nil), implicit...), rows...)
		// the call that the extractor could not tell the callees of is unknown, unless the rows say every function
		// that is given
		if all && !in.Callee.ImplicitUnknown && len(in.ListenerIDs) == 0 {
			unknown = false
		}
	}
	if len(implicit) == 0 && !unknown {
		implicit, unknown = w.syncStar.iterated(in)
	}
	if in.ListenerUnordered {
		// the listen is in another method: that it came before the add is not known, so the add may call more
		unknown = true
	}
	if !w.flow && isStreamControllerAdd(in) {
		// the listeners of a sync controller are called by its add, and which controller a receiver is, is only known by following
		// the values: a graph without the flow layer did not follow them, which is not "add calls nothing"
		unknown = true
	}
	if len(targets) == 0 && len(implicit) == 0 && !unknown && kind == KindValue {
		// no function is known for the value that is called: rivus did not follow it, which is not "there is none"
		unknown = true
	}
	res, err := w.insCall.Exec(from, nullInt(file), pos.Line, pos.Col, pos.Offset, kind, callee, len(targets), b2i(in.IR != nil && in.IR.Go), b2i(unknown))
	if err != nil {
		return 0, 0, err
	}
	cs, err := res.LastInsertId()
	if err != nil {
		return 0, 0, err
	}
	for _, t := range targets {
		sym := t.symbol
		if sym == "" {
			sym = t.id
		}
		to, err := w.funcRow(t.id, sym, ir.Pos{}, false, nil, "")
		if err != nil {
			return 0, 0, err
		}
		if err := w.edge(cs, from, to, kind, len(targets), LangOf(string(fn.ID))); err != nil {
			return 0, 0, err
		}
	}
	// what the function without a body calls in its own code: an edge of its own kind, that names how many there are
	n := len(targets)
	for _, id := range implicit {
		if seen[string(id)] {
			continue
		}
		seen[string(id)] = true
		to, err := w.funcRow(string(id), string(id), ir.Pos{}, false, nil, "")
		if err != nil {
			return 0, 0, err
		}
		if err := w.edge(cs, from, to, KindImplicit, len(implicit), ""); err != nil {
			return 0, 0, err
		}
		n++
	}
	// the listeners that a sync controller calls at its add (the taint analysis: SyncListenEdges): the listen has no call edge (it
	// registers the callback: a ref edge), and the add has the call, as an edge of the flow layer. After them, what the analysis
	// followed the call to in the context of a caller that passed a function: an edge of its own kind, that says so
	var ctx []ir.FuncID
	for _, id := range in.ListenerIDs {
		if !seen[string(id)] {
			seen[string(id)] = true
			ctx = append(ctx, id)
		}
	}
	if unknown {
		for _, id := range in.FoundCallees {
			if !seen[string(id)] {
				seen[string(id)] = true
				ctx = append(ctx, id)
			}
		}
	}
	for _, id := range ctx {
		to, err := w.funcRow(string(id), string(id), ir.Pos{}, false, nil, "")
		if err != nil {
			return 0, 0, err
		}
		if err := w.edge(cs, from, to, KindContext, len(ctx), ""); err != nil {
			return 0, 0, err
		}
		n++
	}
	return cs, n, nil
}

func (w *writer) site(s *sites.Site, callAt map[callKey]int64) error {
	file, err := w.file(s.Position.File, "", 0, "position")
	if err != nil {
		return err
	}
	fid := w.funcIDs[s.Func]
	var cs any
	if id, ok := callAt[callKey{s.Func, s.Position.File, s.Position.Offset}]; ok {
		cs = id
	}
	var labels any
	if len(s.Labels) > 0 {
		labels = strings.Join(s.Labels, ",")
	}
	var callee any
	if s.Callee != "" {
		callee = s.Callee
	}
	var cat any
	if s.Category != "" {
		cat = s.Category
	}
	if _, err = w.insSite.Exec(s.ID, s.Role, s.Kind, nullInt(fid), s.Symbol, cat, labels, nullInt(file), s.Position.Line, s.Position.Column, s.Position.Offset, cs, callee, s.Func, s.Snippet); err != nil {
		return err
	}
	for name, hash := range s.Fingerprint {
		if _, err := w.tx.Exec(`INSERT INTO site_fingerprints(site_id,name,hash) VALUES(?,?,?)`, s.ID, name, hash); err != nil {
			return err
		}
	}
	return nil
}

func writeMeta(tx *sql.Tx, in *Input, c *Counts, w *writer) error {
	m := in.Meta
	created := m.CreatedAt.UTC().Format(time.RFC3339)
	layers := []Layer{{Name: LayerStructure, Version: LayerVersions[LayerStructure], CreatedAt: created}}
	if m.Flow {
		layers = append(layers, Layer{Name: LayerFlow, Version: LayerVersions[LayerFlow], CreatedAt: created})
	}
	js := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	rows := [][2]string{
		{"schema_version", fmt.Sprint(SchemaVersion)},
		{"rivus_version", m.RivusVersion},
		{"created_at", created},
		{"input_hash", m.SourceHash},
		{"ir_version", ir.SchemaVersion},
		{"rules_hash", RulesHash(m.KeyConfig)},
		{"dir", m.Dir},
		{"languages", js(m.Languages)},
		{"flags", js(m.Flags)},
		{"key_config", js(m.KeyConfig)},
		{"manifest", m.Manifest},
		{"roots", js(m.Roots)},
		{"revision", m.Revision},
		{"layers", js(layers)},
	}
	if m.Unread != nil {
		rows = append(rows, [2]string{"unread", js(m.Unread)})
	}
	for _, r := range rows {
		if _, err := tx.Exec(`INSERT INTO meta(key,value) VALUES(?,?)`, r[0], r[1]); err != nil {
			return err
		}
	}
	return nil
}

// calledClosure is a call of a closure that the call itself makes (`go func() {...}()`, `defer func() {...}()`, `(() {...})()`): the
// one function it calls is told by the code, so the call is as certain as a call by name.
func calledClosure(in *sg.Instr) bool {
	if in.Callee == nil || in.Callee.Kind != ir.CalleeValue || len(in.Args) == 0 {
		return false
	}
	v := in.Args[0]
	return v != nil && v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpMakeClosure && v.Instr.IR != nil && v.Instr.IR.Func != "" &&
		len(in.Candidates) == 1 && in.Candidates[0] == v.Instr.IR.Func
}

// isStreamControllerAdd says that the call is the add of a StreamController of dart:async.
func isStreamControllerAdd(in *sg.Instr) bool {
	return in.Callee != nil && in.Callee.Symbol == "dart:async#StreamController.add"
}
