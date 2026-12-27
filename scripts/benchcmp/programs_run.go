package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// ProgRow is a flow row of a program (programs/<lang>/truth/<name>.flow.jsonl of rivus-bench v0.14.0), classified as the rows of truth/<lang> are. A program
// has several sources and sinks and several scenarios (an entry function each): a row is one (scenario, source, sink), id "<scenario>--<source id>--<sink id>".
// rivus analyses the whole program, and a finding names a source and a sink by their places, not a scenario, so a row is matched by the places of its source
// and its sink (the same match as every other row: Result.found).
type ProgRow struct {
	Row
	Prog             string // "<lang>-prog-<name>"
	Name             string // the program: reqhandler, cfgreader, eventloop, pipeline
	Scenario         string
	SourceID, SinkID string
	Reason           string // of a row that does not flow (sanitised, overwritten, other-field, wrong-instance, before-write, dead-branch, other-request)
	Hops             int    // the layers of a row that flows
	Cut              string // of a row that flows and was not detected: the first hop whose call edge rivus has not (see cutHop); empty when every hop has its edge
	DataDependent    bool   // a control marked data_dependent by the ground truth: whether the path is taken is decided by data or state at run time (see classControlDataDependent)
	Shared           bool   // a row that does not flow whose source and sink are also those of a row that flows in another scenario (see markShared)
}

// ProgCallRow is a calls row of a program, classified as the calls of truth/<lang> are.
type ProgCallRow struct {
	CallRow
	Name string
}

// progResult is what the measurement of the programs gives for one language.
type progResult struct {
	Lang  string
	Rows  []ProgRow
	Calls []ProgCallRow
	// OutOfScope is the number of the flow rows that were not measured (-default-flags: the rows that are not of type string).
	OutOfScope int
	// NoTruth: the checkout has no programs of the language.
	NoTruth bool
	// Holdout is the programs of the language that rivus-bench holds out (progHoldout).
	Holdout []string
}

// progTag is what a row of a program has besides the fields of a row of truth/<lang>.
type progTag struct {
	Prog     string    `json:"prog"`
	SourceID string    `json:"source_id"`
	SinkID   string    `json:"sink_id"`
	Reason   string    `json:"reason"`
	Hops     []progHop `json:"hops"`
	// DataDependent is omitted by a row with no mark (rivus-bench v0.48.0: only controls of programs have it).
	DataDependent bool `json:"data_dependent"`
}

// progHop is a layer that a flow crosses: the call site and the callee (the form of the ground truth of the calls).
type progHop struct {
	Callee string `json:"callee"`
	Edge   string `json:"edge"`
	Site   string `json:"site"`
}

func readProgTags(b []byte) ([]progTag, error) {
	var out []progTag
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var t progTag
		if err := json.Unmarshal([]byte(line), &t); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if t.Prog == "" || t.SourceID == "" || t.SinkID == "" {
			return nil, fmt.Errorf("line %d: no prog, source_id or sink_id: is this a row of programs/ (rivus-bench v0.14.0 or newer)?", n)
		}
		out = append(out, t)
	}
	return out, sc.Err()
}

// scenarioOf is the scenario of a row id "<scenario>--<source id>--<sink id>".
func scenarioOf(id, sourceID, sinkID string) string {
	return strings.TrimSuffix(strings.TrimSuffix(id, "--"+sinkID), "--"+sourceID)
}

// runPrograms measures the programs of every language of the list: the flow rows and, with calls, the calls rows. Every language is checked first.
func runPrograms(list, rivus, bench string, workers int, calls bool) ([]progResult, error) {
	langs, err := parseLangs(list)
	if err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp("", "benchcmp-programs")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	var out []progResult
	for _, l := range langs {
		pl, ok, err := progLang(l, bench, tmp)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.Name, err)
		}
		if !ok {
			out = append(out, progResult{Lang: l.Name, NoTruth: true})
			continue
		}
		if err := pl.Check(bench); err != nil {
			return nil, err
		}
		names, _ := progNames(bench, l.Name)
		if err := prefetchLang(l, batchPrograms, rivus, bench, tmp, workers, func() {
			for _, n := range names {
				_, _, _, _, _ = progProgram(pl, rivus, bench, n, tmp, calls)
			}
		}); err != nil {
			return nil, fmt.Errorf("%s: programs: %w", l.Name, err)
		}
		r, err := runProgLang(pl, rivus, bench, tmp, workers, calls)
		logUnusedPrefetch(l.Name + " programs")
		if err != nil {
			return nil, fmt.Errorf("%s: programs: %w", l.Name, err)
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Lang < out[j].Lang })
	return out, nil
}

func runProgLang(l Lang, rivus, bench, tmp string, workers int, calls bool) (progResult, error) {
	res := progResult{Lang: l.Name}
	names, err := progNames(bench, l.Name)
	if err != nil {
		return res, err
	}
	if res.Holdout, err = progHoldout(bench, l.Name); err != nil {
		return res, err
	}
	type out struct {
		rows       []ProgRow
		calls      []ProgCallRow
		lines      int
		outOfScope int
		err        error
	}
	outs := make([]out, len(names))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(workers, 1))
	for i, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			o := &outs[i]
			o.rows, o.calls, o.lines, o.outOfScope, o.err = progProgram(l, rivus, bench, n, tmp, calls)
			if o.err != nil {
				o.err = fmt.Errorf("%s: %w", n, o.err)
			}
		}()
	}
	wg.Wait()
	for _, o := range outs {
		if o.err != nil {
			return res, o.err
		}
		res.Rows = append(res.Rows, o.rows...)
		res.Calls = append(res.Calls, o.calls...)
		res.OutOfScope += o.outOfScope
	}
	return res, nil
}

// progProgram classifies the rows of one program. lines is the number of the distinct calls of its calls truth (0 without calls).
func progProgram(l Lang, rivus, bench, name, tmp string, calls bool) (rows []ProgRow, crows []ProgCallRow, lines, outOfScope int, err error) {
	truthDir := filepath.Join(progRoot(bench, l.Name), "truth")
	fb, err := os.ReadFile(filepath.Join(truthDir, name+".flow.jsonl"))
	if err != nil {
		return nil, nil, 0, 0, err
	}
	truths, err := ParseTruth(bytes.NewReader(fb))
	if err != nil {
		return nil, nil, 0, 0, err
	}
	tags, err := readProgTags(fb)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	var keep []Truth
	var keepTags []progTag
	for i, t := range truths {
		if t.Fixture != name {
			return nil, nil, 0, 0, fmt.Errorf("a flow row of program %q", t.Fixture)
		}
		if defaultFlags && t.Type != "string" {
			outOfScope++
			continue
		}
		t.OnPath = true
		keep, keepTags = append(keep, t), append(keepTags, tags[i])
	}
	var ctruths []CallTruth
	if calls {
		cb, err := os.ReadFile(filepath.Join(truthDir, name+".calls.jsonl"))
		if err != nil {
			return nil, nil, 0, 0, err
		}
		all, err := ParseCallTruth(bytes.NewReader(cb))
		if err != nil {
			return nil, nil, 0, 0, fmt.Errorf("calls: %w", err)
		}
		ctruths = distinctCalls(all, name)
		if len(ctruths) == 0 {
			return nil, nil, 0, 0, fmt.Errorf("no calls row")
		}
	}
	if len(keep) == 0 && !calls {
		return nil, nil, 0, outOfScope, nil
	}
	var src *Source
	if l.Source != nil {
		if src, err = l.Source(bench, name); err != nil {
			return nil, nil, 0, 0, err
		}
	}
	rules, err := l.Rules(bench, name)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	rulesFile := filepath.Join(tmp, l.Name+"-prog-"+name+".rules.yaml")
	ruleFlags, err := writeRules(l, rulesFile, rules)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	// -pass-stats: a finding says which of its hops lost the shape of a record (flat_causes); the findings are the same
	args := append(append([]string{}, flowFlags()...), "-pass-stats", "-detail", "summary")
	args = append(args, ruleFlags...)
	graph := filepath.Join(tmp, l.Name+"-prog-"+name+".graph.db")
	if calls {
		args = append(args, "-db", graph)
	}
	analysis, err := analyzeUnit(rivus, append(args, l.Args(bench, name)...))
	if errors.Is(err, errPlanned) {
		return nil, nil, 0, 0, nil
	}
	if err != nil {
		return nil, nil, 0, 0, fmt.Errorf("rivus analyze: %w", err)
	}
	res, err := ParseResult(bytes.NewReader(analysis), src)
	if err != nil {
		return nil, nil, 0, 0, fmt.Errorf("%w%s", err, summaryOf(analysis))
	}
	if l.ExpectCol != nil {
		if res.colOf, err = l.ExpectCol(bench, name); err != nil {
			return nil, nil, 0, 0, err
		}
	}
	for i, r := range ClassifyAll(l.Name, keep, res) {
		t := keepTags[i]
		rows = append(rows, ProgRow{Row: r, Prog: t.Prog, Name: name, Scenario: scenarioOf(r.ID, t.SourceID, t.SinkID), SourceID: t.SourceID, SinkID: t.SinkID, Reason: t.Reason, Hops: len(t.Hops), DataDependent: t.DataDependent && !r.Flow})
	}
	markShared(rows)
	if calls {
		edges, err := runRivus(rivus, "graph", "calls", "-db", graph)
		if err != nil {
			return nil, nil, 0, 0, fmt.Errorf("rivus graph calls: %w", err)
		}
		cres, err := callResult(l, bench, name, analysis, edges, src)
		if err != nil {
			return nil, nil, 0, 0, err
		}
		byEdge := map[[2]string]CallClass{}
		for _, r := range ClassifyCalls(l.Name, name, ctruths, cres) {
			crows = append(crows, ProgCallRow{CallRow: r, Name: name})
			if !r.Class.isExtra() {
				byEdge[[2]string{r.Site.String(), r.Callee}] = r.Class
			}
		}
		for i := range rows {
			if rows[i].Flow && (rows[i].Class == SilentMiss || rows[i].Class == UncertainMiss) {
				rows[i].Cut = cutHop(keepTags[i].Hops, byEdge)
			}
		}
	}
	_ = os.Remove(graph)
	return rows, crows, len(ctruths), outOfScope, nil
}

// distinctCalls keeps one row per call (site, callee, implicit, stmt): the same call is in the ground truth once for each scenario that makes it, and the
// calls of a program are counted once. The order of the first rows is kept.
func distinctCalls(rows []CallTruth, fixture string) []CallTruth {
	type key struct {
		site, callee, stmt  Pos
		name, kind, derived string
		implicit            bool
	}
	seen := map[key]bool{}
	var out []CallTruth
	for _, t := range rows {
		k := key{t.Site, t.Callee, t.Stmt, t.Name, t.Kind, t.Derived, t.Implicit}
		if !seen[k] {
			seen[k] = true
			t.Fixture = fixture
			out = append(out, t)
		}
	}
	return out
}

// markShared marks the rows that do not flow whose source and sink places are also those of a row that flows in another scenario of the program (a
// value of one request that another does not read, ...). rivus gives one finding for the pair of places whatever the scenario, so what such a row
// says is already said by the row that flows: it is counted apart (control_shared) and is neither a false positive nor a control_ok.
func markShared(rows []ProgRow) {
	flows := map[[2]Pos]bool{}
	for _, r := range rows {
		if r.Flow {
			flows[[2]Pos{r.Source, r.Sink}] = true
		}
	}
	for i, r := range rows {
		if !r.Flow && flows[[2]Pos{r.Source, r.Sink}] {
			rows[i].Shared = true
		}
	}
}

// cutHop says where the layers of a flow that was not detected break: the first hop (in the order of the flow) whose call has no edge in rivus
// (the class of the call row is not edge), as "<n>/<hops> <edge> <callee>". Empty when every hop has its edge (the flow was lost inside a layer, not between
// two).
func cutHop(hops []progHop, byEdge map[[2]string]CallClass) string {
	for k, h := range hops {
		c, ok := byEdge[[2]string{h.Site, h.Callee}]
		if !ok || c == CallEdgeFound || c == CallImplicitEdge || c == CallStaticEdge {
			continue
		}
		return fmt.Sprintf("%d/%d %s %s", k+1, len(hops), h.Edge, h.Callee)
	}
	return ""
}

// summaryOf is the `summary` of the output of rivus analyze (cut to 4000 bytes), for the message of an analysis that was refused: the count alone does not
// say which package was not read.
func summaryOf(analysis []byte) string {
	var j struct {
		Summary json.RawMessage `json:"summary"`
	}
	if json.Unmarshal(analysis, &j) != nil || len(j.Summary) == 0 {
		return ""
	}
	b := j.Summary
	if len(b) > 4000 {
		b = append(b[:4000:4000], "..."...)
	}
	return "\nsummary: " + string(b)
}
