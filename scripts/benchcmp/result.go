package main

import (
	"encoding/json"
	"io"
	"path"
	"path/filepath"
	"strings"
)

// Finding is what the comparison reads of a finding of rivus. The places are the ones of the ground truth (see Source.normalize).
type Finding struct {
	Source, Sink Pos
}

// Uncertainty is what it reads of an uncertainty: the function it was found in (empty for one that belongs to no function body) and whether it
// has a place in the files of the fixture. Only an uncertainty with a place in the fixture is counted: one that has no place (the whole program, an
// init of a library) or a place in the harness says nothing of the function of the row.
type Uncertainty struct {
	Func      string // the name of the function without its package, closures cut: "flow_x" for "pkg/path.flow_x.func1", "T.m" for a method
	InFixture bool
}

// Result is the output of one `rivus analyze` of a fixture.
type Result struct {
	Findings      []Finding
	Uncertainties []Uncertainty
	src           *Source // the source of the fixture; nil when it is not known
}

type resultJSON struct {
	Findings []struct {
		Source posJSON `json:"source"`
		Sink   posJSON `json:"sink"`
	} `json:"findings"`
	Uncertainties []struct {
		Func     string `json:"func"`
		Position struct {
			File string `json:"file"`
		} `json:"position"`
	} `json:"uncertainties"`
}

type posJSON struct {
	Position struct {
		File   string `json:"file"`
		Line   int    `json:"line"`
		Column int    `json:"column"`
	} `json:"position"`
}

func (p posJSON) pos() Pos {
	return Pos{File: filepath.Base(p.Position.File), Line: p.Position.Line, Col: p.Position.Column}
}

// ParseResult reads the JSON that `rivus analyze` prints. src is the source of the fixture: it turns the places of rivus into the ones of the
// ground truth and tells the files of the fixture from the others; with nil (Dart) only the lines are compared and any file counts.
func ParseResult(r io.Reader, src *Source) (*Result, error) {
	var j resultJSON
	if err := json.NewDecoder(r).Decode(&j); err != nil {
		return nil, err
	}
	res := &Result{src: src}
	for _, f := range j.Findings {
		res.Findings = append(res.Findings, Finding{Source: src.normalize(f.Source.pos()), Sink: src.normalize(f.Sink.pos())})
	}
	for _, u := range j.Uncertainties {
		res.Uncertainties = append(res.Uncertainties, Uncertainty{Func: funcName(u.Func), InFixture: src.inside(u.Position.File)})
	}
	return res, nil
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
	_, rest, ok := strings.Cut(path.Base(sym), ".")
	if !ok {
		return ""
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
func (r *Result) uncertainFor(fn string) bool {
	reach := r.src.Reach(fn)
	for _, u := range r.Uncertainties {
		if u.InFixture && reach[u.Func] {
			return true
		}
	}
	return false
}

// found says whether a finding reports the pair of places of the row.
func (r *Result) found(t Truth) bool {
	for _, f := range r.Findings {
		if f.Source.at(t.Source, r.src != nil) && f.Sink.at(t.Sink, r.src != nil) {
			return true
		}
	}
	return false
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
