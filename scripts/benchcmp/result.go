package main

import (
	"encoding/json"
	"io"
	"path"
	"path/filepath"
	"strings"
)

// noUncertainty is the confidence of a finding with nothing unconfirmed on its path; any other confidence is a finding that carries an uncertainty.
const noUncertainty = "no_uncertainty_on_path"

// Finding is what the comparison reads of a finding of rivus.
type Finding struct {
	Source, Sink Pos
	Confidence   string
}

// Uncertain says whether rivus itself marked the finding as not confirmed.
func (f Finding) Uncertain() bool { return f.Confidence != noUncertainty }

// Uncertainty is what it reads of an uncertainty: the function it was found in (empty for one that belongs to no function body).
type Uncertainty struct {
	Func string // the name of the function without its package, closures cut: "flow_x" for "pkg/path.flow_x.func1"
}

// Result is the output of one `rivus analyze` of a fixture.
type Result struct {
	Findings      []Finding
	Uncertainties []Uncertainty
}

type resultJSON struct {
	Findings []struct {
		Source     posJSON `json:"source"`
		Sink       posJSON `json:"sink"`
		Confidence string  `json:"confidence"`
	} `json:"findings"`
	Uncertainties []struct {
		Func string `json:"func"`
	} `json:"uncertainties"`
}

type posJSON struct {
	Position struct {
		File string `json:"file"`
		Line int    `json:"line"`
	} `json:"position"`
}

func (p posJSON) pos() Pos {
	return Pos{File: filepath.Base(p.Position.File), Line: p.Position.Line}
}

// ParseResult reads the JSON that `rivus analyze` prints.
func ParseResult(r io.Reader) (*Result, error) {
	var j resultJSON
	if err := json.NewDecoder(r).Decode(&j); err != nil {
		return nil, err
	}
	res := &Result{}
	for _, f := range j.Findings {
		res.Findings = append(res.Findings, Finding{Source: f.Source.pos(), Sink: f.Sink.pos(), Confidence: f.Confidence})
	}
	for _, u := range j.Uncertainties {
		res.Uncertainties = append(res.Uncertainties, Uncertainty{Func: funcName(u.Func)})
	}
	return res, nil
}

// funcName turns "github.com/x/y.flow_a.func1" into "flow_a": the part after the last "/", without the package (up to the first "."), and
// without what follows the next "." or "$" (a closure).
//
// A Dart symbol is "file:///.../fixture.dart#flow_a" (a closure: "#flow_a.<closure>" or the like): the name after the "#", cut the same way.
func funcName(sym string) string {
	if sym == "" {
		return ""
	}
	if _, name, ok := strings.Cut(sym, "#"); ok {
		if i := strings.IndexAny(name, ".$"); i >= 0 {
			name = name[:i]
		}
		return name
	}
	s := path.Base(sym)
	_, rest, ok := strings.Cut(s, ".")
	if !ok {
		return ""
	}
	if i := strings.IndexAny(rest, ".$"); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

// uncertainIn says whether rivus left something unconfirmed in the function.
func (r *Result) uncertainIn(fn string) bool {
	for _, u := range r.Uncertainties {
		if u.Func == fn {
			return true
		}
	}
	return false
}

// found returns the findings that report the pair, and whether one of them has no uncertainty.
func (r *Result) found(t Truth) (reported, certain bool) {
	for _, f := range r.Findings {
		if f.Source == t.Source && f.Sink == t.Sink {
			reported = true
			if !f.Uncertain() {
				certain = true
			}
		}
	}
	return reported, certain
}
