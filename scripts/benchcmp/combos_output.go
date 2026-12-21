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

// comboCtxOrder is the order of the contexts in the tables (rivus-bench v0.6.0, DESIGN.md §5b). A context that is not listed comes after them, by name.
var comboCtxOrder = []string{"call", "closure", "iface", "field", "elem", "file", "pkg", "generic", "ref", "mixin", "bound", "impl-arg", "impl-ret", "bound-dyn", "xmod", "xmod-deep", "xmod-method", "xwork", "await", "await:ret", "then", "then:ret", "listen", "listen:ret", "awaitfor", "awaitfor:ret", "listen-async", "listen-async:ret", "go", "go:ret", "chan", "chan:ret", "wg", "wg:ret", "thread", "thread:ret", "mpsc", "mpsc:ret", "scope", "scope:ret", "reflect-call", "reflect-call:ret", "reflect-method", "reflect-method:ret", "reflect-index", "reflect-index:ret", "dynamic-call", "dynamic-call:ret", "dynamic-fn", "dynamic-fn:ret", "fn-apply", "fn-apply:ret", "any-downcast", "any-downcast:ret", "any-method", "any-method:ret", "try-rethrow", "try-rethrow-q", "try-swallow", "try-return", "try-finally", "call+generic", "call+generic:ret", "call+iface", "call+iface:ret", "call+closure", "call+closure:ret", "generic+call", "generic+call:ret", "generic+iface", "generic+iface:ret", "generic+closure", "generic+closure:ret", "iface+call", "iface+call:ret", "iface+generic", "iface+generic:ret", "iface+closure", "iface+closure:ret", "closure+call", "closure+call:ret", "closure+generic", "closure+generic:ret", "closure+iface", "closure+iface:ret", "field+closure", "field+closure:ret", "closure+field", "closure+field:ret", "field+iface", "field+iface:ret", "iface+field", "iface+field:ret", "ref+closure", "ref+closure:ret", "closure+ref", "closure+ref:ret", "ref+iface", "ref+iface:ret", "iface+ref", "iface+ref:ret", "closure+closure", "closure+closure:ret", "iface+iface", "iface+iface:ret", "generic+generic", "generic+generic:ret"}

// comboClassOrder is the order of the classes in the table of the combos: by the weight of a failure, as on the page (silent_miss first).
var comboClassOrder = []Class{SilentMiss, FalsePositive, UncertainMiss, UncertainFalsePositive, MatchCaveat, Match, ControlOK, ImplicitReported, ImplicitNotReported}

// rowDir is the direction of a row: a row built by hand with none is of the argument direction.
func rowDir(d string) string {
	if d == "" {
		return dirArg
	}
	return d
}

// keyDir is the direction of a key of dirKey.
func keyDir(key string) string {
	if _, d, ok := strings.Cut(key, ":"); ok {
		return d
	}
	return dirArg
}

func sortCtxs(ctxs []string) {
	rank := func(c string) int {
		if i := slices.Index(comboCtxOrder, c); i >= 0 {
			return i
		}
		return len(comboCtxOrder)
	}
	sort.Slice(ctxs, func(i, j int) bool {
		if ri, rj := rank(ctxs[i]), rank(ctxs[j]); ri != rj {
			return ri < rj
		}
		return ctxs[i] < ctxs[j]
	})
}

// comboFlowCounts is the counts of the flow rows of a language: in total, and per context. A class is a key of ClassCounts (every class, 0 when none).
type comboFlowCounts struct {
	Rows     int                    `json:"rows"`
	Total    map[string]int         `json:"total"`
	Contexts map[string]comboCounts `json:"contexts"`
}

type comboCounts struct {
	Rows    int            `json:"rows"`
	Classes map[string]int `json:"classes"`
}

func newClassMap() map[string]int {
	m := map[string]int{}
	for c := Class(0); c < numClasses; c++ {
		m[c.String()] = 0
	}
	return m
}

// comboCallCounts is the counts of the calls rows of a language: in total, and per context. The extra edges have no context: they are in Total only.
type comboCallCounts struct {
	Total    *CallCounts            `json:"total"`
	Contexts map[string]*CallCounts `json:"contexts"`
}

// comboJSON is what -json writes: the counts of the combos per language. The return direction (rivus-bench v0.11.0) of a language is counted apart under
// the key "<lang>:ret" ("<lang>:xmod" for the other module, v0.18.0; Languages, NoTruth, Flow, Calls, OutOfScope), with the contexts of its own; the key of the argument direction is the language. calls is null when the calls were not measured (-calls=false).
type comboJSON struct {
	RivusFlags []string                    `json:"rivus_flags"`
	Languages  []string                    `json:"languages"`
	NoTruth    []string                    `json:"no_truth"`
	Flow       map[string]*comboFlowCounts `json:"flow"`
	Calls      map[string]*comboCallCounts `json:"calls"`
	OutOfScope map[string]int              `json:"out_of_scope"`
}

func countCombos(results []comboResult, calls bool) comboJSON {
	j := comboJSON{RivusFlags: flowFlags(), Languages: []string{}, NoTruth: []string{}, Flow: map[string]*comboFlowCounts{}, OutOfScope: map[string]int{}}
	if calls {
		j.Calls = map[string]*comboCallCounts{}
	}
	for _, r := range results {
		key := r.Key()
		if r.NoTruth {
			j.NoTruth = append(j.NoTruth, key)
			continue
		}
		j.Languages = append(j.Languages, key)
		j.OutOfScope[key] = r.OutOfScope
		fc := &comboFlowCounts{Total: newClassMap(), Contexts: map[string]comboCounts{}}
		for _, row := range r.Rows {
			c, ok := fc.Contexts[row.Ctx]
			if !ok {
				c = comboCounts{Classes: newClassMap()}
			}
			c.Rows++
			c.Classes[row.Class.String()]++
			fc.Contexts[row.Ctx] = c
			fc.Rows++
			fc.Total[row.Class.String()]++
		}
		j.Flow[key] = fc
		if calls {
			byCtx := map[string][]CallRow{}
			var all []CallRow
			for _, c := range r.Calls {
				all = append(all, c.CallRow)
				if c.Ctx != "" {
					byCtx[c.Ctx] = append(byCtx[c.Ctx], c.CallRow)
				}
			}
			cc := &comboCallCounts{Total: orZero(CountCalls(all)[r.Lang]), Contexts: map[string]*CallCounts{}}
			for ctx, rows := range byCtx {
				cc.Contexts[ctx] = orZero(CountCalls(rows)[r.Lang])
			}
			j.Calls[key] = cc
		}
	}
	return j
}

func orZero(c *CallCounts) *CallCounts {
	if c == nil {
		return &CallCounts{}
	}
	return c
}

// WriteComboTSV prints a line per flow row of the combos, with a header, in the order of language, fixture, id.
func WriteComboTSV(w io.Writer, results []comboResult) error {
	if _, err := fmt.Fprintln(w, "lang\tdir\tcombo\tctx\tfixture\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\tuncertainty_kinds\ttype\tcaveat_places\tdispatch_candidates"); err != nil {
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
			if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(x.Lang), tsv(rowDir(x.Dir)), tsv(x.Combo), tsv(x.Ctx), tsv(x.Fixture), tsv(x.ID), tsv(x.Func),
				x.Source, x.Sink, strconv.FormatBool(x.Flow), strconv.FormatBool(x.Implicit), x.Class, tsv(strings.Join(x.Kinds, ",")), tsv(x.Type), tsv(strings.Join(x.Places, entrySep)), tsv(strings.Join(x.Dispatch, entrySep))); err != nil {
				return err
			}
		}
	}
	return nil
}

// WriteComboCallsTSV prints a line per calls row of the combos (and per extra edge, with an empty combo and ctx), with a header, in the order of SortCallRows.
func WriteComboCallsTSV(w io.Writer, results []comboResult) error {
	if _, err := fmt.Fprintln(w, "lang\tdir\tcombo\tctx\tfixture\tsite\tcallee\timplicit\tclass\tdetail"); err != nil {
		return err
	}
	for _, r := range results {
		rows := slices.Clone(r.Calls)
		sort.SliceStable(rows, func(i, j int) bool { return callRowLess(rows[i].CallRow, rows[j].CallRow) })
		for _, x := range rows {
			if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(x.Lang), tsv(rowDir(x.Dir)), tsv(x.Combo), tsv(x.Ctx), tsv(x.Fixture), x.Site, tsv(x.Callee), strconv.FormatBool(x.Implicit), x.Class, tsv(strings.Join(x.Detail, ","))); err != nil {
				return err
			}
		}
	}
	return nil
}

// callRowLess is the order of SortCallRows: language, fixture, site (file, line, column), callee, implicit, class.
func callRowLess(a, b CallRow) bool {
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
}

// comboClassTitles are the headings of the classes in the table of the combos (the slugs of the TSV, as the operator's tables write them).
var comboClassTitles = [numClasses]string{
	SilentMiss:             "silent_miss",
	FalsePositive:          "false_positive",
	UncertainMiss:          "uncertain_miss",
	UncertainFalsePositive: "uncertain_false_positive",
	MatchCaveat:            "match_caveat",
	Match:                  "match",
	ControlOK:              "control_ok",
	ImplicitReported:       "implicit: reported",
	ImplicitNotReported:    "implicit: not reported",
}

// WriteComboSummary prints the Markdown section of the combos: a table of the flow rows per language and context, and (when the calls were measured)
// one of the calls rows. The same input gives the same bytes.
func WriteComboSummary(w io.Writer, j comboJSON) error {
	var b strings.Builder
	b.WriteString("\n## Combos (per context, combos/ of rivus-bench)\n\n")
	b.WriteString("The rows of `combos/<lang>/` of rivus-bench (syntax × context; `combo` = `<lang>-<fixture>@<ctx>`), counted with the same classes as the rows above. They are not added to the table above (the rows of `truth/<lang>/`). The ratchet is `scripts/bench/baselines/combos` (`benchcmp combos-ratchet`; in CI the `bench-combos` job).\n\n")
	fmt.Fprintf(&b, "- flags: `rivus analyze %s`\n", strings.Join(j.RivusFlags, " "))
	for _, l := range j.NoTruth {
		fmt.Fprintf(&b, "- %s(%s): this rivus-bench has no truth for combos (not measured)\n", baseLang(l), keyDir(l))
	}
	for _, l := range j.Languages {
		if n := j.OutOfScope[l]; n > 0 {
			fmt.Fprintf(&b, "- %s(%s): rows not measured with -default-flags (rows whose type is not string): %d\n", baseLang(l), keyDir(l), n)
		}
	}
	b.WriteString("\n### Value flow (per context)\n\nDirection: `arg` = the argument direction (the row writes the syntax and passes the result from the callee's argument to the sink), `ret` = the return direction (rivus-bench v0.11.0: the callee runs the syntax and returns the result, and the caller passes it to the sink; `combo` = `<lang>-<fixture>@<ctx>:ret`), `xmod` = the direction where the callee is in another module with its own manifest (rivus-bench v0.18.0; the contexts are `xmod` and `xwork`, which is joined by Go's `go.work`; `combo` = `<lang>-<fixture>@xmod` or `@xwork`).\n\n| language | direction | context | rows |")
	sep := "| --- | --- | --- | ---: |"
	for _, c := range comboClassOrder {
		b.WriteString(" " + comboClassTitles[c] + " |")
		sep += " ---: |"
	}
	b.WriteString("\n" + sep + "\n")
	for _, l := range j.Languages {
		fc := j.Flow[l]
		ctxs := sortedKeys(fc.Contexts)
		sortCtxs(ctxs)
		line := func(name string, rows int, m map[string]int) {
			fmt.Fprintf(&b, "| %s | %s | %s | %d |", baseLang(l), keyDir(l), name, rows)
			for _, c := range comboClassOrder {
				fmt.Fprintf(&b, " %d |", m[c.String()])
			}
			b.WriteString("\n")
		}
		for _, ctx := range ctxs {
			line(ctx, fc.Contexts[ctx].Rows, fc.Contexts[ctx].Classes)
		}
		line("**total**", fc.Rows, fc.Total)
	}
	if j.Calls != nil {
		b.WriteString("\n### Calls (per context)\n\n")
		b.WriteString("| language | direction | context | truth rows | edge | uncertain | silent_miss | implicit: edge | implicit: uncertain | implicit: no edge | static: edge | static: uncertain | static: silent_miss | extra | extra_unprobed |\n")
		b.WriteString("| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
		for _, l := range j.Languages {
			cc := j.Calls[l]
			ctxs := sortedKeys(cc.Contexts)
			sortCtxs(ctxs)
			line := func(name string, c *CallCounts, extra, unprobed string) {
				fmt.Fprintf(&b, "| %s | %s | %s | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %s | %s |\n", baseLang(l), keyDir(l), name, c.Lines, c.Edge, c.Uncertain, c.SilentMiss,
					c.ImplicitEdge, c.ImplicitUncertain, c.ImplicitNoEdge, c.StaticEdge, c.StaticUncertain, c.StaticSilentMiss, extra, unprobed)
			}
			for _, ctx := range ctxs {
				line(ctx, cc.Contexts[ctx], "-", "-")
			}
			line("**total**", cc.Total, strconv.Itoa(cc.Total.Extra), strconv.Itoa(cc.Total.ExtraUnprobed))
		}
		b.WriteString("\n- The calls columns are the same as `benchcmp calls`. truth rows = edge + uncertain + silent_miss + the 3 implicit columns. extra (edges that the truth does not have) and extra_unprobed (edges whose callee has no probe, so the truth cannot have them) have no context, so they are counted only in the total of the language.\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// WriteComboJSON prints the counts as JSON (keys sorted).
func WriteComboJSON(w io.Writer, j comboJSON) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(j)
}
