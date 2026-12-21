package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// SortCallRows puts the rows in the order of the output: language, fixture, site (file, line, column), callee, class. The same rows give the same bytes.
func SortCallRows(rows []CallRow) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		switch {
		case a.Lang != b.Lang:
			return a.Lang < b.Lang
		case a.Fixture != b.Fixture:
			return a.Fixture < b.Fixture
		case a.Site.File != b.Site.File:
			return a.Site.File < b.Site.File
		case a.Site.Line != b.Site.Line:
			return a.Site.Line < b.Site.Line
		case a.Site.Col != b.Site.Col:
			return a.Site.Col < b.Site.Col
		case a.Callee != b.Callee:
			return a.Callee < b.Callee
		case a.Implicit != b.Implicit:
			return !a.Implicit
		}
		return a.Class < b.Class
	})
}

// WriteCallsTSV prints a line per row, with a header: the line of the ground truth with its class, or the extra edge (class extra, implicit false).
// detail is the kinds of the edges (class edge, implicit_edge, extra) or of the uncertainties at the site (the other classes), separated by commas.
func WriteCallsTSV(w io.Writer, rows []CallRow) error {
	if _, err := fmt.Fprintln(w, "lang\tfixture\tsite\tcallee\timplicit\tclass\tdetail"); err != nil {
		return err
	}
	for _, r := range rows {
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(r.Lang), tsv(r.Fixture), r.Site, tsv(r.Callee), strconv.FormatBool(r.Implicit), r.Class, tsv(strings.Join(r.Detail, ","))); err != nil {
			return err
		}
	}
	return nil
}

// CallCounts is the number of rows of each class of a language. Lines is the number of the lines of the ground truth (the rows that are not extra).
type CallCounts struct {
	Lines             int `json:"lines"`
	Edge              int `json:"edge"`
	Uncertain         int `json:"uncertain"`
	SilentMiss        int `json:"silent_miss"`
	ImplicitEdge      int `json:"implicit_edge"`
	ImplicitNoEdge    int `json:"implicit_no_edge"`
	ImplicitUncertain int `json:"implicit_uncertain"`
	// Extra is every extra edge; ExtraContext is those of it that the flow layer alone gives (CallRow.Context), so Extra - ExtraContext is the extra edges of
	// the structure layer (and of the candidates of the cells).
	Extra         int `json:"extra"`
	ExtraContext  int `json:"extra_context"`
	ExtraUnprobed int `json:"extra_unprobed"`
	// The lines that were read from the source (derived: static), apart from Lines: no run saw them.
	StaticEdge       int `json:"static_edge"`
	StaticUncertain  int `json:"static_uncertain"`
	StaticSilentMiss int `json:"static_silent_miss"`
}

// CountCalls counts the rows per language.
func CountCalls(rows []CallRow) map[string]*CallCounts {
	out := map[string]*CallCounts{}
	for _, r := range rows {
		c := out[r.Lang]
		if c == nil {
			c = &CallCounts{}
			out[r.Lang] = c
		}
		if !r.Class.isExtra() && !r.Class.isStatic() {
			c.Lines++
		}
		switch r.Class {
		case CallEdgeFound:
			c.Edge++
		case CallUncertain:
			c.Uncertain++
		case CallSilentMiss:
			c.SilentMiss++
		case CallImplicitEdge:
			c.ImplicitEdge++
		case CallImplicitNoEdge:
			c.ImplicitNoEdge++
		case CallImplicitUncertain:
			c.ImplicitUncertain++
		case CallExtra:
			c.Extra++
			if r.Context {
				c.ExtraContext++
			}
		case CallStaticEdge:
			c.StaticEdge++
		case CallStaticUncertain:
			c.StaticUncertain++
		case CallStaticSilentMiss:
			c.StaticSilentMiss++
		case CallExtraUnprobed:
			c.ExtraUnprobed++
		}
	}
	return out
}

func sortedLangs(m map[string]*CallCounts) []string {
	var names []string
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// WriteCallsSummary prints the Markdown table of the counts: a row per language. The same input gives the same bytes.
func WriteCallsSummary(w io.Writer, counts map[string]*CallCounts) error {
	if _, err := fmt.Fprint(w, "| language | truth rows | edge | uncertain | silent_miss | extra | of which context | extra_unprobed | implicit: edge | implicit: uncertain | implicit: no edge | static: edge | static: uncertain | static: silent_miss |\n| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n"); err != nil {
		return err
	}
	for _, l := range sortedLangs(counts) {
		c := counts[l]
		if _, err := fmt.Fprintf(w, "| %s | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d |\n", l, c.Lines, c.Edge, c.Uncertain, c.SilentMiss, c.Extra, c.ExtraContext, c.ExtraUnprobed, c.ImplicitEdge, c.ImplicitUncertain, c.ImplicitNoEdge, c.StaticEdge, c.StaticUncertain, c.StaticSilentMiss); err != nil {
			return err
		}
	}
	_, err := fmt.Fprint(w, "\n"+callsLegend)
	return err
}

const callsLegend = `- truth rows = edge + uncertain + silent_miss + the 3 implicit columns (an implicit row has implicit: true and is counted in its own columns, never mixed into silent_miss. implicit: edge; implicit: uncertain = no edge, but an uncertainty at that position; implicit: no edge = neither an edge nor an uncertainty). extra and extra_unprobed are not truth rows.
- edge: rivus has an edge from the call position to the callee. uncertain: no edge, but an uncertainty at that position. silent_miss: neither an edge nor an uncertainty.
- static: the truth rows with "derived": "static" (rivus-bench v0.5.0: calls to a constructor with no body, read from the source instead of seen in a run). They are counted apart from the rows taken from a run and are not mixed into "truth rows" or into edge / uncertain / silent_miss. static: edge is the rows with an edge, static: uncertain the rows with no edge but an uncertainty at that position, static: silent_miss the rows with neither. The rows may include calls in code that a run does not reach (DESIGN.md §3).
- extra: edges that the truth does not have (the range compared is the edges to functions inside the fixture; doc.go). of which context: the part of extra that only an edge of the flow layer says ("context": true in "graph calls": a callee found by the analysis that was solved again with the function the caller passed). Extra minus this is the extra of the structure layer (and the cell's candidates); the two are ratcheted apart.
- extra_unprobed: edges that the truth does not have and cannot have (the callee is a constructor with no probe; rivus-bench puts probes only in functions with a body). Not counted in extra.
`

// WriteCallsJSON prints the counts as JSON, keys sorted (a language, then a count), one object per language.
func WriteCallsJSON(w io.Writer, counts map[string]*CallCounts) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(counts) // a map is written with its keys sorted
}
