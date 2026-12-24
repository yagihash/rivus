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

// classControlShared is the class of a row that does not flow and shares its source and sink places with a row that flows (ProgRow.Shared). It is not one of
// the classes of the table of the flows: a finding of the pair of places cannot say which scenario it is of.
const classControlShared = "control_shared"

// progFlowCounts is the counts of the flow rows of one program (or the sum of a language): every row is in one class of Classes (the slug of its class, or
// control_shared), and the rows that do not flow are counted again per reason (Reasons: reason -> class -> rows).
type progFlowCounts struct {
	Rows    int                       `json:"rows"`
	Classes map[string]int            `json:"classes"`
	Reasons map[string]map[string]int `json:"reasons"`
	// Mixed is, for the rows counted as false_positive or uncertain_false_positive, the rows per kind of the places where rivus said it mixed values (mixed_at).
	Mixed map[string]int `json:"mixed_at"`
}

// classControlDataDependent is the class of a control that the ground truth marks data_dependent (ProgRow.DataDependent): the path to the sink is taken or not
// by data or state at run time (a table that may be empty), which a static analysis cannot decide, so reporting it is not an error of rivus. It is counted apart
// like control_shared (and like the value_dependent rows of std), and is none of false_positive, uncertain_false_positive and control_ok. It wins over
// control_shared: the mark is the ground truth's, the sharing is only a matter of places. The ratchet does not judge it.
const classControlDataDependent = "control_data_dependent"

func newProgFlowCounts() *progFlowCounts {
	c := &progFlowCounts{Classes: newClassMap(), Reasons: map[string]map[string]int{}, Mixed: map[string]int{}}
	c.Classes[classControlShared] = 0
	c.Classes[classControlDataDependent] = 0
	return c
}

// reasonHeld stands for every reason of a control of a holdout program: its counts are totals only.
const reasonHeld = "(holdout, total only)"

// add counts a row. held is true for a row of a holdout program: what rivus says of such a program is read as totals only, so that no row of it becomes
// material for a fix. Its control is counted under reasonHeld and not under its own reason, and it adds nothing to Mixed. Because every count comes from
// here, programs.json, the summary and the page cannot break such a program down, and neither can the total of the language less the other programs.
func (c *progFlowCounts) add(r ProgRow, held bool) {
	class := r.Class.String()
	switch {
	case r.DataDependent:
		class = classControlDataDependent
	case r.Shared:
		class = classControlShared
	}
	c.Rows++
	c.Classes[class]++
	if !held && (class == "false_positive" || class == "uncertain_false_positive") {
		kinds := mixedKinds(r.Mixed)
		if len(kinds) == 0 {
			kinds = []string{mixedNone}
		}
		for _, k := range kinds {
			c.Mixed[k]++
		}
	}
	if !r.Flow {
		reason := r.Reason
		if held {
			reason = reasonHeld
		}
		if c.Reasons[reason] == nil {
			c.Reasons[reason] = map[string]int{}
		}
		c.Reasons[reason][class]++
	}
}

// progLangCounts is the counts of a language: per program, and in total.
type progLangCounts struct {
	// Holdout is the programs of the language that rivus-bench holds out (progHoldout), sorted; they are in Programs and in Total like the others.
	Holdout  []string                   `json:"holdout"`
	Programs map[string]*progFlowCounts `json:"programs"`
	Total    *progFlowCounts            `json:"total"`
}

// progCallCounts is the counts of the calls rows of a language: per program, and in total (the extra edges are in the program that they are in).
type progCallCounts struct {
	Programs map[string]*CallCounts `json:"programs"`
	Total    *CallCounts            `json:"total"`
}

// progJSON is what -json writes. calls is null when the calls were not measured (-default-flags).
type progJSON struct {
	RivusFlags []string                   `json:"rivus_flags"`
	Languages  []string                   `json:"languages"`
	NoTruth    []string                   `json:"no_truth"`
	Flow       map[string]*progLangCounts `json:"flow"`
	Calls      map[string]*progCallCounts `json:"calls"`
	OutOfScope map[string]int             `json:"out_of_scope"`
}

func countPrograms(results []progResult, calls bool) progJSON {
	j := progJSON{RivusFlags: flowFlags(), Languages: []string{}, NoTruth: []string{}, Flow: map[string]*progLangCounts{}, OutOfScope: map[string]int{}}
	if calls {
		j.Calls = map[string]*progCallCounts{}
	}
	for _, r := range results {
		if r.NoTruth {
			j.NoTruth = append(j.NoTruth, r.Lang)
			continue
		}
		j.Languages = append(j.Languages, r.Lang)
		j.OutOfScope[r.Lang] = r.OutOfScope
		fc := &progLangCounts{Holdout: r.Holdout, Programs: map[string]*progFlowCounts{}, Total: newProgFlowCounts()}
		for _, row := range r.Rows {
			if fc.Programs[row.Name] == nil {
				fc.Programs[row.Name] = newProgFlowCounts()
			}
			held := slices.Contains(r.Holdout, row.Name)
			fc.Programs[row.Name].add(row, held)
			fc.Total.add(row, held)
		}
		j.Flow[r.Lang] = fc
		if calls {
			byName := map[string][]CallRow{}
			var all []CallRow
			for _, c := range r.Calls {
				all = append(all, c.CallRow)
				byName[c.Name] = append(byName[c.Name], c.CallRow)
			}
			cc := &progCallCounts{Total: orZero(CountCalls(all)[r.Lang]), Programs: map[string]*CallCounts{}}
			for n, rows := range byName {
				cc.Programs[n] = orZero(CountCalls(rows)[r.Lang])
			}
			j.Calls[r.Lang] = cc
		}
	}
	return j
}

// WriteProgTSV prints a line per flow row of the programs, with a header, in the order of language, program, id. shared is true for a row that does not
// flow and whose places are those of a row that flows; cut is the first hop without an edge of a row that flows and was not detected. The rows of a holdout
// program are not printed (the CI log lists rows from this file, and an artifact keeps it): only its counts are read.
func WriteProgTSV(w io.Writer, results []progResult) error {
	if _, err := fmt.Fprintln(w, "lang\tprog\tname\tid\tscenario\tsource_id\tsink_id\tfunc\tsource\tsink\tflow\timplicit\tclass\treason\tshared\thops\tcut\tuncertainty_kinds\ttype\taxis\talso_axes\tmixed_at\tcaveat_places\tdispatch_candidates\tdata_dependent\tflat_causes"); err != nil {
		return err
	}
	for _, r := range results {
		rows := slices.DeleteFunc(slices.Clone(r.Rows), func(x ProgRow) bool { return slices.Contains(r.Holdout, x.Name) })
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Name != rows[j].Name {
				return rows[i].Name < rows[j].Name
			}
			return rows[i].ID < rows[j].ID
		})
		for _, x := range rows {
			if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(x.Lang), tsv(x.Prog), tsv(x.Name), tsv(x.ID), tsv(x.Scenario),
				tsv(x.SourceID), tsv(x.SinkID), tsv(x.Func), x.Source, x.Sink, strconv.FormatBool(x.Flow), strconv.FormatBool(x.Implicit), x.Class, tsv(x.Reason),
				strconv.FormatBool(x.Shared), x.Hops, tsv(x.Cut), tsv(strings.Join(x.Kinds, ",")), tsv(x.Type), tsv(x.Axis), tsv(strings.Join(x.AlsoAxes, ",")), tsv(strings.Join(x.Mixed, ",")), tsv(strings.Join(x.Places, entrySep)), tsv(strings.Join(x.Dispatch, entrySep)), strconv.FormatBool(x.DataDependent), tsv(strings.Join(x.Flat, ","))); err != nil {
				return err
			}
		}
	}
	return nil
}

// WriteProgCallsTSV prints a line per calls row of the programs (and per extra edge), with a header, in the order of SortCallRows. The rows of a holdout
// program are not printed, as in WriteProgTSV.
func WriteProgCallsTSV(w io.Writer, results []progResult) error {
	if _, err := fmt.Fprintln(w, "lang\tname\tsite\tcallee\timplicit\tclass\tdetail"); err != nil {
		return err
	}
	for _, r := range results {
		rows := slices.DeleteFunc(slices.Clone(r.Calls), func(x ProgCallRow) bool { return slices.Contains(r.Holdout, x.Name) })
		sort.SliceStable(rows, func(i, j int) bool { return callRowLess(rows[i].CallRow, rows[j].CallRow) })
		for _, x := range rows {
			if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(x.Lang), tsv(x.Name), x.Site, tsv(x.Callee), strconv.FormatBool(x.Implicit), x.Class, tsv(strings.Join(x.Detail, ","))); err != nil {
				return err
			}
		}
	}
	return nil
}

// WriteProgJSON prints the counts as JSON (map keys are sorted by encoding/json, so the same rows give the same bytes).
func WriteProgJSON(w io.Writer, j progJSON) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(j)
}

// progReasons is the order of the reasons of the rows that do not flow (rivus-bench harness/programs Reasons) in the summary; one that is not here comes after, sorted.
var progReasons = []string{"sanitised", "overwritten", "other-field", "wrong-instance", "before-write", "dead-branch", "other-request"}

func sortedReasons(m map[string]map[string]int) []string {
	var out []string
	for _, r := range progReasons {
		if _, ok := m[r]; ok {
			out = append(out, r)
		}
	}
	var rest []string
	for r := range m {
		if !slices.Contains(progReasons, r) {
			rest = append(rest, r)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// WriteProgSummary prints the Markdown section: per language and program, the rows that flow by class and the controls by reason, and the calls.
func WriteProgSummary(w io.Writer, j progJSON) error {
	p := func(f string, a ...any) { fmt.Fprintf(w, f, a...) }
	p("## programs (programs with layers stacked)\n\n- flags: `rivus analyze %s`\n", strings.Join(j.RivusFlags, " "))
	if len(j.NoTruth) > 0 {
		p("- no truth: %s\n", strings.Join(j.NoTruth, ", "))
	}
	writeProgMetrics(w, j)
	for _, l := range j.Languages {
		fc := j.Flow[l]
		p("\n### %s\n\nReachable pairs (flow: true).\n\n| program | rows | match | match_caveat | silent_miss | uncertain_miss | implicit: reported | implicit: not reported |\n| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n", l)
		for _, row := range rowsWithTotal(fc.Programs, fc.Total) {
			n, c := row.Name, row.Counts
			reached := 0
			for _, k := range []string{"match", "match_caveat", "silent_miss", "uncertain_miss", "implicit_reported", "implicit_not_reported"} {
				reached += c.Classes[k]
			}
			p("| %s | %d | %d | %d | %d | %d | %d | %d |\n", n, reached, c.Classes["match"], c.Classes["match_caveat"], c.Classes["silent_miss"], c.Classes["uncertain_miss"], c.Classes["implicit_reported"], c.Classes["implicit_not_reported"])
		}
		p("\nControls (flow: false) per program and reason. control_shared is a control whose source and sink positions are the same as those of a reachable pair (reachable in another scenario); positions cannot tell them apart, so it is counted apart. control_data_dependent is a control that the truth marks data_dependent (whether it passes is decided by data or state at run time and cannot be decided statically); it goes into neither false_positive nor control_ok.\n\n| program | reason | false_positive | uncertain_false_positive | control_ok | control_shared | control_data_dependent |\n| --- | --- | ---: | ---: | ---: | ---: | ---: |\n")
		for _, row := range rowsWithTotal(fc.Programs, fc.Total) {
			n, c := row.Name, row.Counts
			for _, r := range sortedReasons(c.Reasons) {
				rc := c.Reasons[r]
				p("| %s | %s | %d | %d | %d | %d | %d |\n", n, r, rc["false_positive"], rc["uncertain_false_positive"], rc["control_ok"], rc[classControlShared], rc[classControlDataDependent])
			}
		}
	}
	if j.Calls != nil {
		p("\n### calls\n\n| language | program | calls | edge | uncertain | silent_miss | implicit: no edge | extra | of which context |\n| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
		for _, l := range j.Languages {
			cc := j.Calls[l]
			for _, row := range rowsWithTotal(cc.Programs, cc.Total) {
				n, c := row.Name, row.Counts
				p("| %s | %s | %d | %d | %d | %d | %d | %d | %d |\n", l, n, c.Lines, c.Edge, c.Uncertain, c.SilentMiss, c.ImplicitNoEdge, c.Extra, c.ExtraContext)
			}
		}
	}
	return nil
}
