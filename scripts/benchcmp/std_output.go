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

// stdCounts is the counts of some flow rows of the std functions: every row is in one class (the slug of its class).
type stdCounts struct {
	Rows    int            `json:"rows"`
	Classes map[string]int `json:"classes"`
}

func newStdCounts() *stdCounts { return &stdCounts{Classes: newClassMap()} }

func (c *stdCounts) add(r StdRow) {
	c.Rows++
	c.Classes[r.Class.String()]++
}

// stdKindCounts is the counts of a kind, in total and per carry (whole, part, derived, none). The Total of a language has the carries of all its kinds.
type stdKindCounts struct {
	Total   *stdCounts            `json:"total"`
	Carries map[string]*stdCounts `json:"carries"`
}

func newStdKindCounts() *stdKindCounts {
	return &stdKindCounts{Total: newStdCounts(), Carries: map[string]*stdCounts{}}
}

func (k *stdKindCounts) add(r StdRow) {
	k.Total.add(r)
	key := r.CarryKey()
	if k.Carries[key] == nil {
		k.Carries[key] = newStdCounts()
	}
	k.Carries[key].add(r)
}

// stdLangCounts is the counts of a language: per kind, and in total. Xss is the comparison with rivus's xss judgement (StdXss) per kind, carry neutralised
// (a control: false_positive is a finding of xss where the bench says the value is harmless) and not_neutralised (a flow: silent_miss is no finding where the
// bench does not say harmless); it is never added to Kinds or Total.
type stdLangCounts struct {
	Kinds map[string]*stdKindCounts `json:"kinds"`
	Total *stdKindCounts            `json:"total"`
	Xss   map[string]*stdKindCounts `json:"xss,omitempty"`
}

func (c *stdCounts) addClass(cl Class) {
	c.Rows++
	c.Classes[cl.String()]++
}

// stdJSON is what -json writes.
type stdJSON struct {
	RivusFlags []string                  `json:"rivus_flags"`
	Languages  []string                  `json:"languages"`
	NoTruth    []string                  `json:"no_truth"`
	Flow       map[string]*stdLangCounts `json:"flow"`
}

func countStd(results []stdResult) stdJSON {
	j := stdJSON{RivusFlags: flowFlags(), Languages: []string{}, NoTruth: []string{}, Flow: map[string]*stdLangCounts{}}
	for _, r := range results {
		if r.NoTruth {
			j.NoTruth = append(j.NoTruth, r.Lang)
			continue
		}
		j.Languages = append(j.Languages, r.Lang)
		lc := &stdLangCounts{Kinds: map[string]*stdKindCounts{}, Total: newStdKindCounts()}
		for _, row := range r.Rows {
			if lc.Kinds[row.Kind] == nil {
				lc.Kinds[row.Kind] = newStdKindCounts()
			}
			lc.Kinds[row.Kind].add(row)
			lc.Total.add(row)
			if row.Xss != nil {
				if lc.Xss == nil {
					lc.Xss = map[string]*stdKindCounts{}
				}
				if lc.Xss[row.Kind] == nil {
					lc.Xss[row.Kind] = newStdKindCounts()
				}
				k, key := lc.Xss[row.Kind], row.Xss.CarryKey()
				k.Total.addClass(row.Xss.Class)
				if k.Carries[key] == nil {
					k.Carries[key] = newStdCounts()
				}
				k.Carries[key].addClass(row.Xss.Class)
			}
		}
		j.Flow[r.Lang] = lc
	}
	return j
}

// WriteStdTSV prints a line per flow row, with a header, in the order of language, kind, id. A new column goes last.
func WriteStdTSV(w io.Writer, results []stdResult) error {
	if _, err := fmt.Fprintln(w, "lang\tkind\tcarry\tid\tstd_pkg\tstd_func\tfunc\tsource\tsink\tflow\tclass\tuncertainty_kinds\ttype\tvalue_dependent"); err != nil {
		return err
	}
	for _, r := range results {
		rows := slices.Clone(r.Rows)
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Kind != rows[j].Kind {
				return rows[i].Kind < rows[j].Kind
			}
			return rows[i].ID < rows[j].ID
		})
		for _, x := range rows {
			xss, xssClass := "", ""
			if x.Xss != nil {
				xss, xssClass = x.Xss.CarryKey(), x.Xss.Class.String()
			}
			if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(x.Lang), tsv(x.Kind), tsv(x.Carry), tsv(x.ID), tsv(x.StdPkg), tsv(x.StdFunc),
				tsv(x.Func), x.Source, x.Sink, strconv.FormatBool(x.Flow), x.Class, tsv(strings.Join(x.Kinds, ",")), tsv(x.Type), strconv.FormatBool(x.ValueDependent), xss, xssClass); err != nil {
				return err
			}
		}
	}
	return nil
}

// WriteStdJSON prints the counts as JSON (map keys are sorted by encoding/json).
func WriteStdJSON(w io.Writer, j stdJSON) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(j)
}

// stdCarries is the order of the carries in the summary; one that is not here comes after, sorted.
var stdCarries = []string{"whole", "part", "derived", "none", stdCarryValueDependent}

func sortedCarries(m map[string]*stdCounts) []string {
	var out, rest []string
	for _, c := range stdCarries {
		if _, ok := m[c]; ok {
			out = append(out, c)
		}
	}
	for c := range m {
		if !slices.Contains(stdCarries, c) {
			rest = append(rest, c)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// WriteStdSummary prints the Markdown section: per language, kind and carry, the rows that flow by class and the controls (carry none).
func WriteStdSummary(w io.Writer, j stdJSON) error {
	p := func(f string, a ...any) { fmt.Fprintf(w, f, a...) }
	p("## std (value flow of the standard library)\n\n- flags: `rivus analyze %s`\n", strings.Join(j.RivusFlags, " "))
	if len(j.NoTruth) > 0 {
		p("- no truth: %s\n", strings.Join(j.NoTruth, " "))
	}
	for _, l := range j.Languages {
		lc := j.Flow[l]
		p("\n### %s\n\n| kind | carry | rows | match | match_caveat | silent_miss | uncertain_miss | false_positive | uncertain_false_positive | control_ok |\n| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n", l)
		line := func(kind, carry string, c *stdCounts) {
			p("| %s | %s | %d | %d | %d | %d | %d | %d | %d | %d |\n", kind, carry, c.Rows, c.Classes["match"], c.Classes["match_caveat"], c.Classes["silent_miss"],
				c.Classes["uncertain_miss"], c.Classes["false_positive"], c.Classes["uncertain_false_positive"], c.Classes["control_ok"])
		}
		for _, k := range sortedKeys(lc.Kinds) {
			for _, c := range sortedCarries(lc.Kinds[k].Carries) {
				line(k, c, lc.Kinds[k].Carries[c])
			}
		}
		for _, c := range sortedCarries(lc.Total.Carries) {
			line("total", c, lc.Total.Carries[c])
		}
		if len(lc.Xss) > 0 {
			p("\n#### %s: xss (compared with the xss judgement of rivus)\n\nA second analysis with the sinks put in category xss. neutralised is a row that the bench confirmed harmless for xss (a finding is a false_positive); not_neutralised is a flow row (no finding is a silent_miss).\n\n| kind | row type | rows | match | match_caveat | silent_miss | uncertain_miss | false_positive | uncertain_false_positive | control_ok |\n| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n", l)
			for _, k := range sortedKeys(lc.Xss) {
				for _, c := range sortedKeys(lc.Xss[k].Carries) {
					cc := lc.Xss[k].Carries[c]
					p("| %s | %s | %d | %d | %d | %d | %d | %d | %d | %d |\n", k, c, cc.Rows, cc.Classes["match"], cc.Classes["match_caveat"], cc.Classes["silent_miss"],
						cc.Classes["uncertain_miss"], cc.Classes["false_positive"], cc.Classes["uncertain_false_positive"], cc.Classes["control_ok"])
				}
			}
		}
	}
	return nil
}
