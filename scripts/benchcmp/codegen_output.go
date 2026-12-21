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

// codegenJSON is what -json writes: Flow and Calls have the form of the programs' (a "program" is a fixture, <shape>--<mechanism>) that the ratchet reads;
// Shapes and Fixtures are the counts per shape and per fixture of a language, as the axes have them (a pair is Distinguished when its flow is reported and its
// control is not).
type codegenJSON struct {
	RivusFlags []string                        `json:"rivus_flags"`
	Languages  []string                        `json:"languages"`
	NoTruth    []string                        `json:"no_truth"`
	Flow       map[string]*progLangCounts      `json:"flow"`
	Calls      map[string]*progCallCounts      `json:"calls"`
	Shapes     map[string]map[string]*axisCell `json:"shapes"`
	Fixtures   map[string]map[string]*axisCell `json:"fixtures"`
}

func countCodegen(results []codegenResult) (codegenJSON, error) {
	j := codegenJSON{RivusFlags: flowFlags(), Languages: []string{}, NoTruth: []string{}, Flow: map[string]*progLangCounts{}, Calls: map[string]*progCallCounts{},
		Shapes: map[string]map[string]*axisCell{}, Fixtures: map[string]map[string]*axisCell{}}
	for _, r := range results {
		if r.NoTruth {
			j.NoTruth = append(j.NoTruth, r.Lang)
			continue
		}
		j.Languages = append(j.Languages, r.Lang)
		var axisRows []AxisRow
		fc := &progLangCounts{Programs: map[string]*progFlowCounts{}, Total: newProgFlowCounts()}
		shapes, fixtures := map[string]*axisCell{}, map[string]*axisCell{}
		for _, row := range r.Rows {
			axisRows = append(axisRows, AxisRow{Row: row.Row, Axis: row.Shape, Variant: row.Mechanism, Pair: row.Pair})
			if fc.Programs[row.Fixture] == nil {
				fc.Programs[row.Fixture] = newProgFlowCounts()
			}
			pr := ProgRow{Row: row.Row, Name: row.Fixture, Reason: row.Shape}
			fc.Programs[row.Fixture].add(pr)
			fc.Total.add(pr)
			for _, m := range []struct {
				cells map[string]*axisCell
				key   string
			}{{shapes, row.Shape}, {fixtures, row.Fixture}} {
				if m.cells[m.key] == nil {
					m.cells[m.key] = newAxisCell()
				}
				m.cells[m.key].Classes[row.Class.String()]++
			}
		}
		pairs, err := pairsOf(axisRows)
		if err != nil {
			return j, fmt.Errorf("%s: %w", r.Lang, err)
		}
		fixtureOf := map[string]string{}
		for _, row := range r.Rows {
			fixtureOf[row.Pair] = row.Fixture
		}
		for p, ok := range pairs {
			fixture := fixtureOf[p]
			shape, _, _ := strings.Cut(fixture, "--")
			for _, c := range []*axisCell{shapes[shape], fixtures[fixture]} {
				c.addPair(ok)
			}
		}
		byName := map[string][]CallRow{}
		var all []CallRow
		for _, c := range r.Calls {
			all = append(all, c.CallRow)
			byName[c.Fixture] = append(byName[c.Fixture], c.CallRow)
		}
		cc := &progCallCounts{Total: orZero(CountCalls(all)[r.Lang]), Programs: map[string]*CallCounts{}}
		for n, rows := range byName {
			cc.Programs[n] = orZero(CountCalls(rows)[r.Lang])
		}
		j.Flow[r.Lang], j.Calls[r.Lang], j.Shapes[r.Lang], j.Fixtures[r.Lang] = fc, cc, shapes, fixtures
	}
	return j, nil
}

// WriteCodegenTSV prints a line per flow row, with a header, in the order of language, fixture, id. gen is the place of the generated code that the ground truth names.
func WriteCodegenTSV(w io.Writer, results []codegenResult) error {
	if _, err := fmt.Fprintln(w, "lang\tfixture\tshape\tmechanism\tpair\tkey\tid\tfunc\ttype\tflow\timplicit\tsource\tsink\tgen\tclass\tuncertainty_kinds"); err != nil {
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
			if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(x.Lang), tsv(x.Fixture), tsv(x.Shape), tsv(x.Mechanism), tsv(x.Pair), tsv(x.Key),
				tsv(x.ID), tsv(x.Func), tsv(x.Type), strconv.FormatBool(x.Flow), strconv.FormatBool(x.Implicit), x.Source, x.Sink, tsv(x.Gen), x.Class, tsv(strings.Join(x.Kinds, ","))); err != nil {
				return err
			}
		}
	}
	return nil
}

// WriteCodegenCallsTSV prints a line per calls row (and per extra edge), with a header, in the order of callRowLess.
func WriteCodegenCallsTSV(w io.Writer, results []codegenResult) error {
	if _, err := fmt.Fprintln(w, "lang\tfixture\tsite\tcallee\timplicit\tclass\tdetail"); err != nil {
		return err
	}
	for _, r := range results {
		rows := slices.Clone(r.Calls)
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Fixture != rows[j].Fixture {
				return rows[i].Fixture < rows[j].Fixture
			}
			return callRowLess(rows[i].CallRow, rows[j].CallRow)
		})
		for _, x := range rows {
			if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(x.Lang), tsv(x.Fixture), x.Site, tsv(x.Callee), strconv.FormatBool(x.Implicit), x.Class, tsv(strings.Join(x.Detail, ","))); err != nil {
				return err
			}
		}
	}
	return nil
}

// WriteCodegenSummary prints the Markdown section: per language, the flow rows of each shape by class (the heavier failure first) and the pairs that were told
// apart, the same for each fixture, and the calls per fixture.
func WriteCodegenSummary(w io.Writer, j codegenJSON) error {
	p := func(f string, a ...any) { fmt.Fprintf(w, f, a...) }
	p("## codegen (code generation and macros)\n\n- flags: `rivus analyze %s`\n", strings.Join(j.RivusFlags, " "))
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
		p("\n### %s\n\nA pair is a flow row (`<type>--flow`) and its control (`<type>--ctrl`), which differ in one place only. A pair counts as \"distinguished\" only when the flow is reported (match, match_caveat) and the control is not (control_ok). The columns are ordered by how bad the failure is.\n", l)
		shapes := j.Shapes[l]
		total := newAxisCell()
		for _, a := range shapes {
			total.Pairs += a.Pairs
			total.Distinguished += a.Distinguished
			for k, v := range a.Classes {
				total.Classes[k] += v
			}
		}
		cells := map[string]*axisCell{"total": total}
		for s, c := range shapes {
			cells[s] = c
		}
		table(cells, append(sortedKeys(shapes), "total"), "shape")
		p("\n#### Per mechanism\n")
		table(j.Fixtures[l], sortedKeys(j.Fixtures[l]), "shape--mechanism")
	}
	p("\n### calls\n\n| language | fixture | calls | edge | uncertain | silent_miss | implicit: no edge | extra |\n| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, l := range j.Languages {
		cc := j.Calls[l]
		for _, n := range append(sortedKeys(cc.Programs), "total") {
			c := cc.Total
			if n != "total" {
				c = cc.Programs[n]
			}
			p("| %s | %s | %d | %d | %d | %d | %d | %d |\n", l, n, c.Lines, c.Edge, c.Uncertain, c.SilentMiss, c.ImplicitNoEdge, c.Extra)
		}
	}
	return nil
}

// WriteCodegenJSON prints the counts as JSON (map keys are sorted by encoding/json, so the same rows give the same bytes).
func WriteCodegenJSON(w io.Writer, j codegenJSON) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(j)
}
