package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Finding is what the comparison reads of a finding of rivus. The places are the ones of the ground truth (see Source.normalize).
//
// Kinds are the kinds of the uncertainties of the finding itself (finding.uncertainties, the notes of its path included): a finding that has one is
// uncertain. They are not the uncertainties of the whole result (Result.Uncertainties).
type Finding struct {
	Source, Sink Pos
	Kinds        []string
	// Notes are the same uncertainties as "<kind>@<place>": where rivus could not tell (for a control that is reported, where the values were mixed).
	Notes []string
	// Places are the same uncertainties as "<kind>@<function>@<place>" (the function is empty when unknown); Dispatch are the ones of kind dynamic_dispatch as
	// "<function>@<place>=<candidate>|<candidate>...": what a reader of rows.tsv counts the candidates of a dispatch from.
	Places, Dispatch []string
	// Flat are the causes of the hops of the path that apply a summary that did not keep the shape of what it read (finding.flat_causes of
	// `rivus analyze -pass-stats`; internal/taint/flatcause.go). Empty: none, or the run did not ask.
	Flat []string
}

// Uncertainty is what it reads of an uncertainty: the function it was found in (empty for one that belongs to no function body) and whether it
// has a place in the files of the fixture. Only an uncertainty with a place in the fixture is counted: one that has no place (the whole program, an
// init of a library) or a place in the harness says nothing of the function of the row.
type Uncertainty struct {
	Kind      string
	Pos       Pos    // the place of the uncertainty (the line is what a path row compares: see uncertainForRow)
	Func      string // the name of the function without its package, closures cut: "flow_x" for "pkg/path.flow_x.func1", "T.m" for a method
	InFixture bool
}

// Result is the output of one `rivus analyze` of a fixture.
type Result struct {
	Findings      []Finding
	Uncertainties []Uncertainty
	src           *Source // the source of the fixture; nil when it is not known
	// colOf, when not nil, gives the column where rivus reports a place of the ground truth (Lang.ExpectCol); 0 is a place with no column to compare.
	colOf func(Pos) int
}

type resultJSON struct {
	Findings []struct {
		Source        posJSON  `json:"source"`
		Sink          posJSON  `json:"sink"`
		FlatCauses    []string `json:"flat_causes"`
		Uncertainties []struct {
			Kind       string   `json:"kind"`
			Func       string   `json:"func"`
			Candidates []string `json:"candidates"`
			Position   posPlace `json:"position"`
		} `json:"uncertainties"`
	} `json:"findings"`
	Summary struct {
		Incomplete bool `json:"incomplete"`
		Unread     *struct {
			Packages         int               `json:"packages"`
			Functions        int               `json:"functions"`
			SkippedLanguages []json.RawMessage `json:"skipped_languages"`
		} `json:"unread"`
	} `json:"summary"`
	// The limits of the clock: a result that depends on the load of the machine (see internal/taint/engine_stats.go).
	Stats struct {
		LoadDependent bool `json:"load_dependent"`
		FuncTimeouts  int  `json:"func_timeouts"`
		RunTimeouts   int  `json:"run_timeouts"`
		TimedOut      bool `json:"timed_out"`
	} `json:"stats"`
	Uncertainties []struct {
		Kind       string   `json:"kind"`
		Func       string   `json:"func"`
		Symbol     string   `json:"symbol"`
		Candidates []string `json:"candidates"`
		Position   struct {
			File   string `json:"file"`
			Line   int    `json:"line"`
			Column int    `json:"column"`
		} `json:"position"`
	} `json:"uncertainties"`
}

type posPlace struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

type posJSON struct {
	Position struct {
		File   string `json:"file"`
		Line   int    `json:"line"`
		Column int    `json:"column"`
	} `json:"position"`
}

func (p posJSON) pos() Pos {
	return Pos{File: fileKey(p.Position.File), Line: p.Position.Line, Col: p.Position.Column}
}

// ParseResult reads the JSON that `rivus analyze` prints. src is the source of the fixture: it turns the places of rivus into the ones of the
// ground truth and tells the files of the fixture from the others; with nil (Dart) only the lines are compared and any file counts.
func ParseResult(r io.Reader, src *Source) (*Result, error) {
	var j resultJSON
	if err := json.NewDecoder(r).Decode(&j); err != nil {
		return nil, err
	}
	if j.Summary.Incomplete {
		return nil, errors.New("rivus: the analysis is incomplete (summary.incomplete): the flows it lost would be counted as misses")
	}
	if u := j.Summary.Unread; u != nil && (u.Packages > 0 || u.Functions > 0 || len(u.SkippedLanguages) > 0) {
		return nil, fmt.Errorf("rivus: %d package(s), %d function(s) were not read, %d language(s) skipped (summary.unread): the flows they hold would be counted as misses", u.Packages, u.Functions, len(u.SkippedLanguages))
	}
	// load_dependent is missing from an older rivus: the counts say the same.
	if st := j.Stats; st.LoadDependent || st.FuncTimeouts > 0 || st.RunTimeouts > 0 || st.TimedOut {
		return nil, fmt.Errorf("rivus: a limit of the clock was reached (stats: load_dependent=%v, func_timeouts=%d, run_timeouts=%d, timed_out=%v): the result depends on the load of the machine, so it is not used", st.LoadDependent, st.FuncTimeouts, st.RunTimeouts, st.TimedOut)
	}
	res := &Result{src: src}
	for _, f := range j.Findings {
		fd := Finding{Source: src.normalize(f.Source.pos()), Sink: src.normalizeSink(f.Sink.pos()), Flat: f.FlatCauses}
		for _, u := range f.Uncertainties {
			// A check before the sink says where to read, not that rivus could not confirm the path: it does not make the row uncertain.
			if u.Kind == "guarded_by_check" {
				continue
			}
			fd.Kinds = append(fd.Kinds, u.Kind)
			if u.Position.Line > 0 {
				at := Pos{File: fileKey(u.Position.File), Line: u.Position.Line, Col: u.Position.Column}.String()
				fd.Notes = append(fd.Notes, u.Kind+"@"+at)
				fd.Places = append(fd.Places, u.Kind+"@"+u.Func+"@"+at)
				if u.Kind == "dynamic_dispatch" {
					fd.Dispatch = append(fd.Dispatch, u.Func+"@"+at+"="+strings.Join(u.Candidates, "|"))
				}
			}
		}
		res.Findings = append(res.Findings, fd)
	}
	for _, u := range j.Uncertainties {
		if isHarnessSymbol(u.Symbol) || (src == nil && isHarnessFile(u.Position.File)) {
			continue
		}
		at := Pos{File: fileKey(u.Position.File), Line: u.Position.Line, Col: u.Position.Column}
		res.Uncertainties = append(res.Uncertainties, Uncertainty{Kind: u.Kind, Pos: at, Func: uncertaintyFunc(u.Kind, u.Func), InFixture: src.inside(u.Position.File)})
		if u.Kind == "numeric_stop" {
			// rivus makes one numeric_stop for each kind of source (Func is the first function, the place) and lists the other
			// functions that stop the data of it in candidates: the note is theirs too
			for _, c := range u.Candidates {
				res.Uncertainties = append(res.Uncertainties, Uncertainty{Kind: u.Kind, Pos: at, Func: uncertaintyFunc(u.Kind, c), InFixture: src.inside(u.Position.File)})
			}
		}
	}
	return res, nil
}

// isHarnessSymbol says whether the callee sym of an uncertainty is a function of the harness of rivus-bench (rt: source, sink, t, d, p, ...). The
// harness is a dependency of the fixture (Dart: a path: dependency; Go: a package of the module), so the call of it stands at a place in the
// fixture, but the uncertainty is about the harness and says nothing of the function of the row: it is not counted.
func isHarnessSymbol(sym string) bool {
	return strings.HasPrefix(sym, "package:rivus_bench_rt/") || strings.HasPrefix(sym, modulePath+"/harness/")
}

// isHarnessFile says whether file, as rivus prints it, is a file of the Dart harness of rivus-bench (harness/rt/dart/lib/rt.dart, an absolute path:
// it is a path: dependency). Without the Source of the fixture (Dart) every file with a name would count as a file of the fixture, so the
// uncertainties in the bodies of rt (p, t, runSeq, ...) would be counted for the function of a row that has the same name. None has today; this keeps it so.
func isHarnessFile(file string) bool {
	return strings.Contains(filepath.ToSlash(file), "/harness/rt/dart/")
}

// uncertaintyFunc is funcName for the function of an uncertainty. A Rust symbol is a path of "::" ("crate::fixture::flow_a"), which funcName
// gives nothing for (it has no "."), so a note in the function of a row never reached the row: a row whose flow stops at a number
// (numeric_stop) was a silent_miss in Rust, where Go and Dart count it as an uncertain_miss. The last element is the function. It is done for
// numeric_stop only: the other kinds of Rust are still not attributed to a row's function, and giving them a function would move rows of every
// measure that reads Uncertainty.Func (calls, combos, programs) and is a decision of its own.
func uncertaintyFunc(kind, sym string) string {
	if isRustStop(kind, sym) {
		return sym[strings.LastIndex(sym, "::")+2:]
	}
	return funcName(sym)
}

func isRustStop(kind, sym string) bool {
	return kind == "numeric_stop" && strings.Contains(sym, "::") && !strings.ContainsAny(sym, "#(")
}

// funcName turns "github.com/x/y.flow_a.func1" into "flow_a" and "github.com/x/y.(*T).m.func1" into "T.m": the part after the last "/", without
// the package (up to the first "."), and without a closure ("funcN", or what follows "$").
func funcName(sym string) string {
	if sym == "" {
		return ""
	}
	if _, name, ok := strings.Cut(sym, "#"); ok { // Dart: "file:///.../fixture.dart#flow_a", a closure "#flow_a.<closure>"
		if i := strings.IndexAny(name, ".$"); i >= 0 {
			name = name[:i]
		}
		return name
	}
	if strings.HasPrefix(sym, "(") { // SSA form of a method: "(*github.com/x/y.T).m.func1"
		recv, after, ok := strings.Cut(sym, ")")
		if !ok {
			return ""
		}
		recv = strings.TrimLeft(recv, "(*")
		i := strings.LastIndexByte(recv, '.')
		if i < 0 {
			return ""
		}
		if j := strings.IndexByte(after, '$'); j >= 0 {
			after = after[:j]
		}
		sym = "p.(" + recv[i+1:] + ")" + after
	}
	_, rest, ok := strings.Cut(path.Base(sym), ".")
	if !ok {
		return ""
	}
	// only the paths of gopkg.in hold the version after a dot ("gopkg.in/yaml.v3"): it is a part of the package. Anywhere else "v2" after the
	// package is a name ("main.v2.func1" is the function v2, "p.v2.m" the method m of the type v2).
	if strings.HasPrefix(sym, "gopkg.in/") {
		if first, after, ok := strings.Cut(rest, "."); ok && isVersion(first) {
			rest = after
		}
	}
	if i := strings.IndexByte(rest, '$'); i >= 0 {
		rest = rest[:i]
	}
	if strings.HasPrefix(rest, "(") { // (*T).m, (T).m
		recv, after, ok := strings.Cut(rest, ")")
		if !ok {
			return ""
		}
		rest = strings.TrimLeft(recv, "(*") + after
	}
	parts := strings.Split(rest, ".")
	name := parts[0]
	if len(parts) > 1 && !isClosure(parts[1]) { // T.m
		name += "." + parts[1]
	}
	return name
}

// isVersion says whether s is a major version element of a package path: v2, v3, ... (and gopkg.in's v1).
func isVersion(s string) bool {
	n, ok := strings.CutPrefix(s, "v")
	if !ok || n == "" {
		return false
	}
	for _, c := range n {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// isClosure says whether s is the name that rivus gives to a closure: func1, func2, ...
func isClosure(s string) bool {
	n, ok := strings.CutPrefix(s, "func")
	if !ok || n == "" {
		return false
	}
	for _, c := range n {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// uncertainFor says whether the row of the function fn has an uncertainty: rivus left something unconfirmed, at a place in the files of the
// fixture, in fn or in a function of the fixture that fn calls (Source.Reach).
func (r *Result) uncertainFor(fn string) bool { return r.uncertainIn(r.src.Reach(fn)) }

// approxFor says whether the uncertainty of the row of fn is there only because of the guess of Source.Reach (`x.m` is every method m of the
// fixture): it has one, and it has none when the methods that are only named by `x.m` are left out. It is "may be": the guess also holds the
// methods that x really calls. It does not change the class of the row. Without a Source (Dart) it is false: nothing is guessed.
func (r *Result) approxFor(fn string) bool {
	return r.src != nil && r.uncertainFor(fn) && !r.uncertainIn(r.src.ReachExact(fn))
}

func (r *Result) uncertainIn(reach map[string]bool) bool {
	for _, u := range r.Uncertainties {
		if u.InFixture && reach[u.Func] {
			return true
		}
	}
	return false
}

// found says whether a finding reports the pair of places of the row.
func (r *Result) found(t Truth) bool {
	reported, _ := r.foundKinds(t)
	return reported
}

// foundKinds says whether a finding reports the pair of places of the row, and the kinds of the uncertainties of the findings that do (sorted, each once;
// none: every finding that reports it has no uncertainty). A reported row is uncertain when this is not empty; the uncertainties of the whole result
// are not read for it.
func (r *Result) foundKinds(t Truth) (reported bool, kinds []string) {
	seen := map[string]bool{}
	for _, f := range r.Findings {
		if r.same(f.Source, t.Source) && r.same(f.Sink, t.Sink) {
			reported = true
			for _, k := range f.Kinds {
				if !seen[k] {
					seen[k] = true
					kinds = append(kinds, k)
				}
			}
		}
	}
	sort.Strings(kinds)
	return reported, kinds
}

// same says whether the place p that rivus reported is the place t of the ground truth. With the Source of the fixture p is already turned into the
// place of the truth, and the columns are compared (when the truth has one). Without it (Dart, Rust) the column of rivus is not the one of the truth, so the
// expected column (colOf) is compared when the place has one, and the line alone when it has not: a row with two sources on a line is not mixed up
// with the finding of the other, and a row that has no column to go by is compared as before.
func (r *Result) same(p, t Pos) bool {
	if r.src == nil && r.colOf != nil {
		if c := r.colOf(t); c > 0 {
			return p.File == t.File && p.Line == t.Line && p.Col == c
		}
	}
	return p.at(t, r.src != nil)
}

// foundNotes gives the uncertainties, as "<kind>@<place>" (sorted, each once), of the findings that report the pair of places of the row.
func (r *Result) foundNotes(t Truth) []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range r.Findings {
		if r.same(f.Source, t.Source) && r.same(f.Sink, t.Sink) {
			for _, n := range f.Notes {
				if !seen[n] {
					seen[n] = true
					out = append(out, n)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

// foundFlat gives the flat causes (Finding.Flat, sorted, each once) of the findings that report the pair of places of the row.
func (r *Result) foundFlat(t Truth) []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range r.Findings {
		if r.same(f.Source, t.Source) && r.same(f.Sink, t.Sink) {
			for _, n := range f.Flat {
				if !seen[n] {
					seen[n] = true
					out = append(out, n)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

// foundOnLines is found without the columns: a row that is found on its lines and not at its columns is a place that the two sides read differently.
func (r *Result) foundOnLines(t Truth) bool {
	for _, f := range r.Findings {
		if f.Source.File == t.Source.File && f.Source.Line == t.Source.Line && f.Sink.File == t.Sink.File && f.Sink.Line == t.Sink.Line {
			return true
		}
	}
	return false
}

// foundPlaces gives the places of the uncertainties of the findings that report the pair of places of the row (Finding.Places) and the candidates of its
// dynamic dispatches (Finding.Dispatch), each sorted and once.
func (r *Result) foundPlaces(t Truth) (places, dispatch []string) {
	p, d := map[string]bool{}, map[string]bool{}
	for _, f := range r.Findings {
		if r.same(f.Source, t.Source) && r.same(f.Sink, t.Sink) {
			for _, n := range f.Places {
				p[n] = true
			}
			for _, n := range f.Dispatch {
				d[n] = true
			}
		}
	}
	for n := range p {
		places = append(places, n)
	}
	for n := range d {
		dispatch = append(dispatch, n)
	}
	sort.Strings(places)
	sort.Strings(dispatch)
	return places, dispatch
}
