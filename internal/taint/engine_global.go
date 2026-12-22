package taint

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// writersOf lists the functions that directly store to the package variable.
func (e *Engine) writersOf(g *sg.Value) []string {
	if e.writers == nil {
		e.writers = map[*sg.Value][]string{}
		seen := map[*sg.Value]map[string]bool{}
		for _, fn := range e.prog.Funcs {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					var gl *sg.Value
					switch in.Op {
					case ir.OpGlobalStore:
						gl = e.prog.Global(in.IR.Global)
					case ir.OpStore, ir.OpFieldStore, ir.OpIndexStore:
						gl = globalRoot(in.Args[0])
					default:
						continue
					}
					if gl == nil {
						continue
					}
					id := e.funcID(fn)
					if seen[gl] == nil {
						seen[gl] = map[string]bool{}
					}
					if !seen[gl][id] {
						seen[gl][id] = true
						e.writers[gl] = append(e.writers[gl], id)
					}
				}
			}
		}
		for _, l := range e.writers {
			sort.Strings(l)
		}
	}
	return e.writers[g]
}

// globalRoot follows field and element addresses back to a package variable.
func globalRoot(v *sg.Value) *sg.Value {
	for v != nil {
		if v.Kind == sg.KGlobal {
			return v
		}
		if v.Instr != nil && v.Instr.Op == ir.OpAddrOf && len(v.Instr.Args) >= 1 {
			v = v.Instr.Args[0]
			continue
		}
		return nil
	}
	return nil
}

// globalWrite and globalReader wait for the end of the level (see mu).
type globalWrite struct {
	g    *sg.Value
	path string
	e    Elem
	// steps are the steps the writer took to put e there (nil when the store has it)
	steps *rope
	// fn is the function that wrote it (its ID): the order of the writes of a level
	// is made from it, not from the order the goroutines finished in.
	fn string
}

type globalReader struct {
	g  *sg.Value
	fn *sg.Func
}

// commitGlobals merges what the functions of the level wrote to the global
// state, and marks the functions that read a global that grew.
func (e *Engine) commitGlobals() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, r := range e.pendingReaders {
		e.globals.noteReader(r.g, r.fn)
	}
	// The components of a level are analysed at the same time and commit in the
	// order they finish: the writes are put in a fixed order (cell, path, element,
	// writer), so that the writer a path starts at (noteWriter: the first) is the
	// same on every run. Which writer it is has no meaning.
	sort.SliceStable(e.pendingGlobals, func(i, j int) bool { return lessGlobalWrite(e.pendingGlobals[i], e.pendingGlobals[j]) })
	// The readers of a variable are marked at its first new element: the list does not
	// change while the writes are merged, and one variable can get as many new elements
	// as it has readers.
	grown := map[*sg.Value]bool{}
	for _, w := range e.pendingGlobals {
		e.globals.noteWriterFn(w.g, w.path, w.e, w.fn)
		if e.globals.merge(w.g, w.path, w.e) {
			e.globals.noteWriter(w.g, w.path, w.e, w.steps)
			e.traceGlobal(w.g, w.path, w.e)
			if !grown[w.g] {
				grown[w.g] = true
				for _, other := range e.globals.readers(w.g) {
					e.dirty[other] = true
				}
			}
		}
	}
	e.pendingGlobals, e.pendingReaders = e.pendingGlobals[:0], e.pendingReaders[:0]
}

// lessGlobalWrite orders the writes to the global state: by cell (the name; the cells
// of one name are the same global), path, element, and the ID of the writing function.
func lessGlobalWrite(a, b globalWrite) bool {
	if a.g != b.g && a.g.Name != b.g.Name {
		return a.g.Name < b.g.Name
	}
	if a.path != b.path {
		return a.path < b.path
	}
	if a.e != b.e {
		if lessElem(a.e, b.e) {
			return true
		}
		if lessElem(b.e, a.e) {
			return false
		}
	}
	return a.fn < b.fn
}

type globalStore struct {
	cells map[*sg.Value]map[string]Set
	// idx are the variables that have a cell of a constant element ("[k]", elemidx.go)
	idx map[*sg.Value]bool
	// writers holds, for each element of a cell, the steps of the function that
	// wrote it first (CORE-B): a reader's path starts there, not at its load.
	writers  map[*sg.Value]map[string]map[Elem]*rope
	readers_ map[*sg.Value]map[*sg.Func]bool
	// writerFns holds, for each element of a cell, the functions that wrote it (all of them,
	// not only the first: the evidence of a finding, Finding.SharedState).
	writerFns map[*sg.Value]map[string]map[Elem][]string
}

// noteWriterFn records that the function wrote the element to the cell.
func (g *globalStore) noteWriterFn(v *sg.Value, path string, e Elem, fn string) {
	if g.writerFns == nil {
		g.writerFns = map[*sg.Value]map[string]map[Elem][]string{}
	}
	pm := g.writerFns[v]
	if pm == nil {
		pm = map[string]map[Elem][]string{}
		g.writerFns[v] = pm
	}
	em := pm[path]
	if em == nil {
		em = map[Elem][]string{}
		pm[path] = em
	}
	for _, f := range em[e] {
		if f == fn {
			return
		}
	}
	em[e] = append(em[e], fn)
}

func newGlobalStore() *globalStore {
	return &globalStore{cells: map[*sg.Value]map[string]Set{}, readers_: map[*sg.Value]map[*sg.Func]bool{}}
}

func (g *globalStore) noteWriter(v *sg.Value, path string, e Elem, steps *rope) {
	if steps == nil {
		return
	}
	if g.writers == nil {
		g.writers = map[*sg.Value]map[string]map[Elem]*rope{}
	}
	pm := g.writers[v]
	if pm == nil {
		pm = map[string]map[Elem]*rope{}
		g.writers[v] = pm
	}
	em := pm[path]
	if em == nil {
		em = map[Elem]*rope{}
		pm[path] = em
	}
	em[e] = steps
}

// writerSteps returns the steps of the function that first wrote the element to the cell.
func (g *globalStore) writerSteps(v *sg.Value, path string, e Elem) *rope {
	return g.writers[v][path][e]
}

func (g *globalStore) cellsOf(v *sg.Value) map[string]Set { return g.cells[v] }

// has reports whether the element is in the cell already.
func (g *globalStore) has(v *sg.Value, path string, e Elem) bool {
	_, ok := g.cells[v][path][e]
	return ok
}

func (g *globalStore) merge(v *sg.Value, path string, e Elem) bool {
	cm := g.cells[v]
	if cm == nil {
		cm = map[string]Set{}
		g.cells[v] = cm
	}
	set := cm[path]
	if set == nil {
		set = Set{}
		cm[path] = set
		if hasIdxSeg(path) {
			if g.idx == nil {
				g.idx = map[*sg.Value]bool{}
			}
			g.idx[v] = true
		}
	}
	if _, ok := set[e]; ok {
		return false
	}
	set[e] = nil
	return true
}

func (g *globalStore) noteReader(v *sg.Value, fn *sg.Func) {
	m := g.readers_[v]
	if m == nil {
		m = map[*sg.Func]bool{}
		g.readers_[v] = m
	}
	m[fn] = true
}

func (g *globalStore) readers(v *sg.Value) []*sg.Func {
	var out []*sg.Func
	for fn := range g.readers_[v] {
		out = append(out, fn)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// --- results ---
