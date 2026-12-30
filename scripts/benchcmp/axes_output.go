package main

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// axisCell is the counts of one fixture of the axes (<axis>--<variant>), of one axis, or of a language: every row is in one class of Classes (the flow
// rows in match, match_caveat, silent_miss or uncertain_miss; the controls in false_positive, uncertain_false_positive or control_ok), and a pair is
// Distinguished when its flow is reported (match or match_caveat) and no control of it is (control_ok): the tool tells them apart, which is what it
// does when it models the axis. A pair with one row wrong (a flow that is lost, or a control that is reported) is not.
type axisCell struct {
	Pairs         int            `json:"pairs"`
	Distinguished int            `json:"distinguished"`
	Classes       map[string]int `json:"classes"`
}

func newAxisCell() *axisCell { return &axisCell{Classes: newClassMap()} }

func (c *axisCell) add(r AxisRow) {
	c.Classes[r.Class.String()]++
}

func (c *axisCell) addPair(ok bool) {
	c.Pairs++
	if ok {
		c.Distinguished++
	}
}

// axesJSON is what -json writes. Flow is the form of the programs (a "program" is a fixture, <axis>--<variant>) that the ratchet reads; Axes and Fixtures are the
// counts per axis and per fixture of a language.
type axesJSON struct {
	RivusFlags []string                        `json:"rivus_flags"`
	Languages  []string                        `json:"languages"`
	NoTruth    []string                        `json:"no_truth"`
	Flow       map[string]*progLangCounts      `json:"flow"`
	Axes       map[string]map[string]*axisCell `json:"axes"`
	Fixtures   map[string]map[string]*axisCell `json:"fixtures"`
}

// pairsOf groups the rows of a language by pair and says, for each, whether it is distinguished: its flow is reported and none of its controls is (a pair has
// one control, or a second one that differs from the first). ctrls names the controls a pair may have: the id of one is the id of the
// flow row of the pair with "flow" replaced by the name ("int--flow" has "int--ctrl"; "int--alpha--flow" of codegen has "int--alpha--ctrl"). A pair that does not have one flow row and a control row, has two rows of one id or a control of another id, is an error of the ground
// truth.
func pairsOf(rows []AxisRow, ctrls ...string) (map[string]bool, error) {
	type pair struct {
		flow  *AxisRow
		ctrls map[string]*AxisRow // by the id of the row
	}
	byPair := map[string]*pair{}
	for i := range rows {
		r := &rows[i]
		p := byPair[r.Pair]
		if p == nil {
			p = &pair{ctrls: map[string]*AxisRow{}}
			byPair[r.Pair] = p
		}
		if r.Flow {
			if p.flow != nil {
				return nil, fmt.Errorf("pair %s has two flow rows", r.Pair)
			}
			p.flow = r
			continue
		}
		if p.ctrls[r.ID] != nil {
			return nil, fmt.Errorf("pair %s has two rows %s", r.Pair, r.ID)
		}
		p.ctrls[r.ID] = r
	}
	out := map[string]bool{}
	for k, p := range byPair {
		if p.flow == nil || len(p.ctrls) == 0 {
			return nil, fmt.Errorf("pair %s has no flow row or no control row", k)
		}
		ok := p.flow.Class == Match || p.flow.Class == MatchCaveat
		prefix, isFlow := strings.CutSuffix(p.flow.ID, "--flow")
		if !isFlow {
			return nil, fmt.Errorf("pair %s: the id of its flow row, %q, does not end in --flow", k, p.flow.ID)
		}
		for id, c := range p.ctrls {
			if !slices.ContainsFunc(ctrls, func(name string) bool { return id == prefix+"--"+name }) {
				return nil, fmt.Errorf("pair %s: %q is not a control of its flow %q (controls %v)", k, id, p.flow.ID, ctrls)
			}
			ok = ok && c.Class == ControlOK
		}
		out[k] = ok
	}
	return out, nil
}

func countAxes(results []axesResult) (axesJSON, error) {
	j := axesJSON{RivusFlags: flowFlags(), Languages: []string{}, NoTruth: []string{}, Flow: map[string]*progLangCounts{},
		Axes: map[string]map[string]*axisCell{}, Fixtures: map[string]map[string]*axisCell{}}
	for _, r := range results {
		if r.NoTruth {
			j.NoTruth = append(j.NoTruth, r.Lang)
			continue
		}
		j.Languages = append(j.Languages, r.Lang)
		pairs, err := pairsOf(r.Rows, "ctrl", "ctrl2")
		if err != nil {
			return j, fmt.Errorf("%s: %w", r.Lang, err)
		}
		fc := &progLangCounts{Programs: map[string]*progFlowCounts{}, Total: newProgFlowCounts()}
		axes, fixtures := map[string]*axisCell{}, map[string]*axisCell{}
		for _, row := range r.Rows {
			fixture := row.Axis + "--" + row.Variant
			if fc.Programs[fixture] == nil {
				fc.Programs[fixture] = newProgFlowCounts()
			}
			for _, c := range []*progFlowCounts{fc.Programs[fixture], fc.Total} {
				c.Rows++
				c.Classes[row.Class.String()]++
			}
			for _, m := range []struct {
				cells map[string]*axisCell
				key   string
			}{{axes, row.Axis}, {fixtures, fixture}} {
				if m.cells[m.key] == nil {
					m.cells[m.key] = newAxisCell()
				}
				m.cells[m.key].add(row)
			}
		}
		// a pair is counted once, in the cells of the axis and the fixture it is of (a pair is "<axis>--<variant>--<type>")
		for p, ok := range pairs {
			fixture := p[:strings.LastIndex(p, "--")]
			axis, _, _ := strings.Cut(fixture, "--")
			for _, c := range []*axisCell{axes[axis], fixtures[fixture]} {
				if c == nil {
					return j, fmt.Errorf("%s: pair %s: no cell", r.Lang, p)
				}
				c.addPair(ok)
			}
		}
		j.Flow[r.Lang], j.Axes[r.Lang], j.Fixtures[r.Lang] = fc, axes, fixtures
	}
	return j, nil
}

// WriteAxesTSV prints a line per flow row of the axes, with a header, in the order of language, fixture, id.
func WriteAxesTSV(w io.Writer, results []axesResult) error {
	if _, err := fmt.Fprintln(w, "lang\tfixture\taxis\tvariant\tpair\tid\tfunc\ttype\tflow\tsource\tsink\tclass\tuncertainty_kinds\tcaveat_places\tdispatch_candidates"); err != nil {
		return err
	}
	for _, r := range results {
		rows := slices.Clone(r.Rows)
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Fixture != rows[j].Fixture {
				return rows[i].Fixture < rows[j].Fixture
			}
			return rows[i].ID < rows[j].ID
		})
		for _, x := range rows {
			if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(x.Lang), tsv(x.Fixture), tsv(x.Axis), tsv(x.Variant), tsv(x.Pair),
				tsv(x.ID), tsv(x.Func), tsv(x.Type), strconv.FormatBool(x.Flow), x.Source, x.Sink, x.Class, tsv(strings.Join(x.Kinds, ",")), tsv(strings.Join(x.Places, entrySep)), tsv(strings.Join(x.Dispatch, entrySep))); err != nil {
				return err
			}
		}
	}
	return nil
}

// WriteAxesJSON prints the counts as JSON (map keys are sorted by encoding/json, so the same rows give the same bytes).
func WriteAxesJSON(w io.Writer, j axesJSON) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(j)
}

// axisOrder is the order of the axes of rivus-bench (axes/<lang>/_meta.json) in the summary; one that is not here comes after, sorted.
var axisOrder = []string{"ctx", "field", "index", "recv", "alloc", "overwrite", "branch", "closure"}

func sortedAxes(m map[string]*axisCell) []string {
	var out, rest []string
	for _, a := range axisOrder {
		if _, ok := m[a]; ok {
			out = append(out, a)
		}
	}
	for a := range m {
		if !slices.Contains(axisOrder, a) {
			rest = append(rest, a)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// failureOrder is the order of the classes in a table: the heavier the failure, the earlier (the silent misses first).
var failureOrder = []string{"silent_miss", "false_positive", "uncertain_miss", "uncertain_false_positive", "match_caveat", "match", "control_ok"}

// WriteAxesSummary prints the Markdown section: per language, the rows of each axis by class (the heavier failure first) and the pairs that were told apart,
// then the same for each fixture.
func WriteAxesSummary(w io.Writer, j axesJSON) error {
	p := func(f string, a ...any) { fmt.Fprintf(w, f, a...) }
	p("## axes (axes of precision)\n\n- flags: `rivus analyze %s`\n", strings.Join(j.RivusFlags, " "))
	if len(j.NoTruth) > 0 {
		p("- no truth: %s\n", strings.Join(j.NoTruth, ", "))
	}
	table := func(cells map[string]*axisCell, keys []string, head string) {
		p("\n| %s | pairs | distinguished | %s |\n| --- | ---: | ---: |%s\n", head, strings.Join(failureOrder, " | "), strings.Repeat(" ---: |", len(failureOrder)))
		for _, k := range keys {
			c := cells[k]
			p("| %s | %d | %d |", k, c.Pairs, c.Distinguished)
			for _, cl := range failureOrder {
				p(" %d |", c.Classes[cl])
			}
			p("\n")
		}
	}
	for _, l := range j.Languages {
		p("\n### %s\n\nA pair is a flow row (`<type>--flow`) and its control (`<type>--ctrl`; some variants have a second one, `<type>--ctrl2`), each of which differs from the flow in one place only. A pair counts as \"distinguished\" only when the flow is reported (match, match_caveat) and no control of it is (control_ok). The columns are ordered by how bad the failure is.\n", l)
		axes := j.Axes[l]
		total := newAxisCell()
		for _, a := range sortedAxes(axes) {
			total.Pairs += axes[a].Pairs
			total.Distinguished += axes[a].Distinguished
			for k, v := range axes[a].Classes {
				total.Classes[k] += v
			}
		}
		cells := map[string]*axisCell{"total": total}
		for a, c := range axes {
			cells[a] = c
		}
		table(cells, append(sortedAxes(axes), "total"), "axis")
		p("\n#### Per variant\n")
		table(j.Fixtures[l], sortedFixtures(j.Fixtures[l]), "axis--variant")
	}
	return nil
}

// sortedFixtures orders the fixtures by the order of the axes, then by name.
func sortedFixtures(m map[string]*axisCell) []string {
	keys := sortedKeys(m)
	rank := func(f string) int {
		a, _, _ := strings.Cut(f, "--")
		if i := slices.Index(axisOrder, a); i >= 0 {
			return i
		}
		return len(axisOrder)
	}
	sort.SliceStable(keys, func(i, j int) bool { return rank(keys[i]) < rank(keys[j]) })
	return keys
}
