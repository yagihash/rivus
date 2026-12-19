package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

// CallEdge is a line of `rivus graph calls` that has a callee declared in a file: a call at Site that may reach the function declared at Callee.
// Symbol is how rivus names it; Kind is static, interface or value. The lines that read none (a builtin, a call with no callee, a call with no place in
// the source, a function without a declaration place) are no edge to a function of the fixture and are not kept. A call that the builder adds (the call
// of a range-over-func loop to its iterator, of the package init to an init function) has no site: it is kept with NoSite, and it stands for an implicit
// line of the ground truth only (see ClassifyCalls).
type CallEdge struct {
	NoSite bool
	// Context is set on an edge of the flow layer that only some callers' arguments give (`rivus graph calls` "context": true): the analysis with the
	// function values of a caller followed the call there. The other edges are those of the call itself (the structure layer, and the candidates of the cells).
	Context          bool
	Site, Callee     Pos
	Caller, CalleeID string // the ids of the two functions, as rivus names them
	Symbol, Kind     string
}

// SiteUncertainty is an uncertainty of `rivus analyze` that has a place in a file, and what kind it is. The place of a call is the one of its
// opening parenthesis, like the sites of the edges.
type SiteUncertainty struct {
	At   Pos
	Kind string
}

// CallResult is what rivus says of the calls of one fixture: its edges and its uncertainties that have a place. src is the source of the fixture
// (nil for Dart: the places are compared by their lines).
type CallResult struct {
	Edges         []CallEdge
	Uncertainties []SiteUncertainty
	src           *Source
	// bodiless says whether the function with the id at the place is a constructor that has no body, in the list of the ground truth (nil: none is).
	bodiless func(callee Pos, id string) bool
}

// unprobed says whether the edge e goes to a function that the ground truth cannot have a line for: a constructor with no body (a default one, or
// "K(this.a);", or an initializer list, ...). rivus-bench puts a probe in a function that has a body, and records only a call to a function with a probe,
// so a call to such a constructor is never recorded, whatever rivus says of it. rivus-bench lists those constructors (truth/dart/_bodiless_ctors.json,
// Lang.Bodiless); an edge to one of them is a fact of rivus, and the ground truth is silent about it: it is neither right nor wrong.
func (r *CallResult) unprobed(e CallEdge) bool {
	return r.bodiless != nil && r.bodiless(e.Callee, e.CalleeID)
}

type callLineJSON struct {
	Schema string `json:"schema"`
	Site   string `json:"site"`
	Kind   string `json:"kind"`
	Caller string `json:"caller"`
	// Unresolved is set on a call that has no function to reach ("no_candidates").
	Unresolved string `json:"unresolved"`
	Context    bool   `json:"context"`
	Callee     *struct {
		ID     string `json:"id"`
		Symbol string `json:"symbol"`
		Decl   string `json:"decl"`
	} `json:"callee"`
}

// callsSchema is the schema of a line of `rivus graph calls`.
const callsSchema = "rivus.calls/1"

// ParseCallEdges reads the output of `rivus graph calls` of a fixture. The places are turned into the ones of the ground truth (Source.normalize); the places of the callees are turned by Lang.Decl (callsOf).
// A line of another schema is an error: the columns of a place are not read the same in another.
func ParseCallEdges(r io.Reader, src *Source) ([]CallEdge, error) {
	var out []CallEdge
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<22)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var l callLineJSON
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if l.Schema != callsSchema {
			return nil, fmt.Errorf("line %d: schema %q, not %q", n, l.Schema, callsSchema)
		}
		if l.Callee == nil || l.Callee.Decl == "" {
			continue
		}
		var site Pos
		if l.Site != "" {
			var err error
			if site, err = parseLoc(l.Site); err != nil {
				return nil, fmt.Errorf("line %d: site: %w", n, err)
			}
		}
		decl, err := parseLoc(l.Callee.Decl)
		if err != nil {
			return nil, fmt.Errorf("line %d: callee: %w", n, err)
		}
		out = append(out, CallEdge{NoSite: l.Site == "", Site: src.normalize(site), Callee: decl, Caller: l.Caller, CalleeID: l.Callee.ID, Symbol: l.Callee.Symbol, Kind: l.Kind, Context: l.Context})
	}
	return out, sc.Err()
}

// ParseCallUncertainties reads the uncertainties of the output of `rivus analyze` that have a place (a line). The ones of a call of the harness of
// rivus-bench (see isHarnessSymbol) are left out, as the table of the flows does: they are about the harness, and say nothing of the call of the fixture
// that stands at the same place. Without the Source of the fixture (Dart) the ones in a file of the harness are left out too, as the table of the flows does (isHarnessFile).
func ParseCallUncertainties(r io.Reader, src *Source) ([]SiteUncertainty, error) {
	var j struct {
		Uncertainties []struct {
			Kind   string `json:"kind"`
			Symbol string `json:"symbol"`
			Pos    struct {
				File   string `json:"file"`
				Line   int    `json:"line"`
				Column int    `json:"column"`
			} `json:"position"`
		} `json:"uncertainties"`
	}
	if err := json.NewDecoder(r).Decode(&j); err != nil {
		return nil, err
	}
	var out []SiteUncertainty
	for _, u := range j.Uncertainties {
		if u.Pos.Line == 0 || u.Pos.File == "" || isHarnessSymbol(u.Symbol) || (src == nil && isHarnessFile(u.Pos.File)) {
			continue
		}
		p := Pos{File: fileKey(u.Pos.File), Line: u.Pos.Line, Col: u.Pos.Column}
		out = append(out, SiteUncertainty{At: src.normalize(p), Kind: "analysis:" + u.Kind})
	}
	return out, nil
}

// uncertaintyKindsAt gives the kinds (sorted, each once) of the uncertainties at the place site.
func (r *CallResult) uncertaintyKindsAt(site Pos) []string {
	seen := map[string]bool{}
	var kinds []string
	for _, u := range r.Uncertainties {
		if u.At.at(site, r.src != nil) && !seen[u.Kind] {
			seen[u.Kind] = true
			kinds = append(kinds, u.Kind)
		}
	}
	sort.Strings(kinds)
	return kinds
}

// ParseCallUnresolved reads the calls of the output of `rivus graph calls` that the call graph itself says it could not resolve (no callee at all:
// "unresolved": "no_candidates"), as uncertainties at the place of the call. The analysis says nothing of a call in a function that no tainted value
// reaches (it follows values, not every call), so the call graph is where the unresolved call is recorded; it is a statement of rivus at the call, not a
// silent loss. The kind is "graph:" and the reason the graph gives (the ones of the analysis start with "analysis:", so that the row says where an uncertainty comes from).
func ParseCallUnresolved(r io.Reader, src *Source) ([]SiteUncertainty, error) {
	var out []SiteUncertainty
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<22)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var l callLineJSON
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if l.Schema != callsSchema {
			return nil, fmt.Errorf("line %d: schema %q, not %q", n, l.Schema, callsSchema)
		}
		if l.Unresolved == "" || l.Site == "" {
			continue
		}
		site, err := parseLoc(l.Site)
		if err != nil {
			return nil, fmt.Errorf("line %d: site: %w", n, err)
		}
		out = append(out, SiteUncertainty{At: src.normalize(site), Kind: "graph:" + l.Unresolved})
	}
	return out, sc.Err()
}
