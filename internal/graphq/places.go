package graphq

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/graphdb"
)

// Place is one line of the input of "graph places": file:line or file:line:col.
type Place struct {
	// InputLine is the line of the input that named the place (from 1).
	InputLine int
	Spec      string
	File      string
	Line      int
	Col       int // 0: not given
}

// ParsePlace reads a specification as a position, in the form Resolve takes a position in. Lines and columns count from 1.
func ParsePlace(spec string) (Place, error) {
	m := posRe.FindStringSubmatch(spec)
	if m == nil || strings.HasSuffix(m[1], ":") {
		return Place{}, fmt.Errorf("%q is not file:line or file:line:col", spec)
	}
	p := Place{Spec: spec, File: m[1]}
	var err error
	if p.Line, err = strconv.Atoi(m[2]); err != nil || p.Line < 1 {
		return Place{}, fmt.Errorf("%q: the line must be a number from 1", spec)
	}
	if m[3] != "" {
		if p.Col, err = strconv.Atoi(m[3]); err != nil || p.Col < 1 {
			return Place{}, fmt.Errorf("%q: the column must be a number from 1", spec)
		}
	}
	return p, nil
}

// PlacesResult is the answer of "graph places": every place of the input is in one of Bundles (one or more) or in NotFound.
type PlacesResult struct {
	Schema   string          `json:"schema"`
	Relation string          `json:"relation"`
	Flows    string          `json:"flows"`
	Snapshot any             `json:"snapshot"`
	Query    PlacesQuery     `json:"query"`
	Bundles  []Bundle        `json:"bundles"`
	NotFound []PlaceNotFound `json:"not_found"`
	Warnings []string        `json:"warnings,omitempty"`
}

// PlacesQuery is the question of "graph places".
type PlacesQuery struct {
	Op string `json:"op"`
}

// Bundle is one function and the places that are in it.
type Bundle struct {
	N        int         `json:"n"`
	Function PlaceFunc   `json:"function"`
	Places   []PlaceLine `json:"places"`
	// Code is the source of the function; CodeOmitted says why there is none. The caller of Places fills them.
	Code        *Code  `json:"code,omitempty"`
	CodeOmitted string `json:"code_omitted,omitempty"`

	// where the function is in its file, as the graph has it (EndLine 0: not known)
	File          string `json:"-"`
	Line, EndLine int    `json:"-"`
	col, endCol   int
}

// Code is lines of a file, from StartLine.
type Code struct {
	StartLine int    `json:"start_line"`
	Text      string `json:"text"`
}

// PlaceFunc names the function of a bundle.
type PlaceFunc struct {
	ID     string `json:"id"`
	Symbol string `json:"symbol,omitempty"`
	// Also are the other functions of the graph that are the very same source (instances of a generic one).
	Also []string `json:"also,omitempty"`
	At   string   `json:"at,omitempty"`
}

// PlaceLine is a place of the input, with the calls of the bundle's function on its line.
type PlaceLine struct {
	InputLine int         `json:"input_line"`
	Place     string      `json:"place"`
	Calls     []PlaceCall `json:"calls"`
}

// PlaceCall is a call on the line of a place.
type PlaceCall struct {
	At         string `json:"at"`
	Kind       string `json:"kind"`
	Callee     string `json:"callee,omitempty"`
	Candidates int    `json:"candidates,omitempty"`
}

// PlaceNotFound is a place that is in no function of the graph.
type PlaceNotFound struct {
	InputLine int    `json:"input_line"`
	Place     string `json:"place"`
	Reason    string `json:"reason"`
	// File is the name of the file in the graph, when it is one.
	File string `json:"-"`
}

// Places finds the functions that hold each place. The column only narrows: when a call of the line begins at it, the
// functions of those calls are the answer; else every function on the line is, whatever the column.
func (e *Engine) Places(places []Place) (*PlacesResult, error) {
	res := &PlacesResult{Schema: Schema, Relation: "calls", Flows: "not_checked", Query: PlacesQuery{Op: "places"}, Bundles: []Bundle{}, NotFound: []PlaceNotFound{}}
	type key struct {
		file                       string
		line, col, endLine, endCol int
		id                         int64 // only for a function whose end is not known
	}
	index := map[key]int{}
	for _, p := range places {
		lost := func(file, reason string) {
			res.NotFound = append(res.NotFound, PlaceNotFound{InputLine: p.InputLine, Place: p.Spec, Reason: reason, File: file})
		}
		noFile := func(near []string) {
			reason := fmt.Sprintf("no file %q in the graph (or several files end so)", p.File)
			if len(near) > 0 {
				reason += "; near it: " + strings.Join(near, ", ")
			}
			lost("", reason)
		}
		code, err := e.db.ResolveFile(p.File)
		if err != nil {
			return nil, err
		}
		if len(code.Several) > 0 {
			noFile(code.Several)
			continue
		}
		file := code.Path
		var at lineCalls
		var funcs []*graphdb.Func
		if file != "" {
			if at, err = e.codeLine(file, p.Line); err != nil {
				return nil, err
			}
			if funcs, err = e.funcsAt(at, p.Col); err != nil {
				return nil, err
			}
		}
		if len(funcs) == 0 {
			directed, err := e.db.ResolveDirectiveFile(p.File)
			if err != nil {
				return nil, err
			}
			if directed.Path != "" {
				if at, err = e.directedLine(directed.Path, p.Line); err != nil {
					return nil, err
				}
				if funcs, err = e.funcsAt(at, p.Col); err != nil {
					return nil, err
				}
			}
			if len(funcs) == 0 {
				switch {
				case file != "":
					lost(file, "the line is in no function of the graph")
				case directed.Path != "":
					lost("", "the graph has no code that a //line directive gives the line")
				default:
					noFile(slices.Concat(code.Near, directed.Several, directed.Near))
				}
				continue
			}
		}
		seen := map[int]bool{} // the bundles that have this place
		for _, f := range funcs {
			k := key{file: f.File, line: f.Line, col: f.Col, endLine: f.EndLine, endCol: f.EndCol}
			if f.EndLine == 0 {
				k.id = f.ID
			}
			i, ok := index[k]
			if !ok {
				i = len(res.Bundles)
				index[k] = i
				b := Bundle{N: i + 1, Function: PlaceFunc{ID: f.FID}, Places: []PlaceLine{}, File: f.File, Line: f.Line, col: f.Col, EndLine: f.EndLine, endCol: f.EndCol}
				if f.Symbol != f.FID {
					b.Function.Symbol = f.Symbol
				}
				b.Function.At = pos(f.File, f.Line, f.Col)
				res.Bundles = append(res.Bundles, b)
			}
			b := &res.Bundles[i]
			if f.FID != b.Function.ID && !slices.Contains(b.Function.Also, f.FID) {
				b.Function.Also = append(b.Function.Also, f.FID)
			}
			if !seen[i] {
				seen[i] = true
				b.Places = append(b.Places, PlaceLine{InputLine: p.InputLine, Place: p.Spec, Calls: []PlaceCall{}})
			}
			pl := &b.Places[len(b.Places)-1]
			for _, c := range at.calls {
				if c.Func != f.ID {
					continue
				}
				pc := PlaceCall{At: pos(c.File, c.Line, c.Col), Kind: c.Kind, Callee: c.Callee, Candidates: c.NCand}
				if c.Kind == graphdb.KindStatic || c.Kind == graphdb.KindBuiltin {
					pc.Candidates = 0
				}
				if pc.Callee == "" && c.Kind == graphdb.KindStatic {
					if pc.Callee, err = e.staticCallee(c.ID); err != nil {
						return nil, err
					}
				}
				if !slices.Contains(pl.Calls, pc) {
					pl.Calls = append(pl.Calls, pc)
				}
			}
		}
	}
	return res, nil
}

// staticCallee is the function that a static call names, "" when the graph has no edge for it. The other edges of the call
// site are not its callee: an implicit one is what a function without a body calls in its own code (the String of what
// fmt.Println is given).
func (e *Engine) staticCallee(callsite int64) (string, error) {
	edges, err := e.db.EdgesOfCallSite(callsite)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(edges, func(ed graphdb.Edge) bool { return ed.Static() })
	if i < 0 {
		return "", nil
	}
	f, err := e.fn(edges[i].To)
	if err != nil {
		return "", err
	}
	return f.FID, nil
}

// funcsAt is the functions of a place: those of the calls at its column; else those on the line and those of its calls.
func (e *Engine) funcsAt(at lineCalls, col int) ([]*graphdb.Func, error) {
	var out []*graphdb.Func
	add := func(id int64) error {
		if slices.ContainsFunc(out, func(f *graphdb.Func) bool { return f.ID == id }) {
			return nil
		}
		f, err := e.fn(id)
		if err == nil {
			out = append(out, f)
		}
		return err
	}
	for _, c := range at.calls {
		if col > 0 && c.column == col {
			if err := add(c.Func); err != nil {
				return nil, err
			}
		}
	}
	if len(out) > 0 {
		return out, nil
	}
	for _, l := range at.lines {
		on, err := e.db.FuncsOnLine(l.file, l.line)
		if err != nil {
			return nil, err
		}
		// a function that is not known to have code on the line is a guess when the line has calls: their functions say it
		for _, f := range on {
			if len(at.calls) == 0 || f.EndLine > 0 {
				if err := add(f.ID); err != nil {
					return nil, err
				}
			}
		}
	}
	for _, c := range at.calls {
		if err := add(c.Func); err != nil {
			return nil, err
		}
	}
	slices.SortStableFunc(out, func(a, b *graphdb.Func) int {
		return cmp.Or(strings.Compare(a.File, b.File), a.Line-b.Line, a.Col-b.Col)
	})
	return out, nil
}
