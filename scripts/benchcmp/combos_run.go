package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
)

// ComboRow is a flow row of a combo (combos/<lang>/truth/<fixture>.flow.jsonl of rivus-bench v0.6.0): a row of the ground truth, classified as the rows
// of truth/<lang> are, with the context it is written in (Ctx: call, closure, iface, field, elem, file, pkg, generic, ref) and its cell (Combo:
// "<lang>-<fixture>@<ctx>").
type ComboRow struct {
	Row
	Ctx, Combo string
	// Dir is the direction of the combo: dirArg, dirRet, dirXmod, dirAsync, dirDyn or dirNest.
	Dir string
}

// ComboCallRow is a calls row of a combo, classified as the calls of truth/<lang> are. An extra edge has no context (Ctx and Combo are empty): it is
// counted for its language only.
type ComboCallRow struct {
	CallRow
	Ctx, Combo string
	Dir        string
}

// comboTag is what a combo row has besides the fields of a row of truth/<lang>.
type comboTag struct {
	Ctx   string `json:"ctx"`
	Combo string `json:"combo"`
	// Dir is "ret" on a row of the return direction (the async combos keep both directions in one truth file).
	Dir string `json:"dir"`
}

// readComboTags reads `ctx` and `combo` of every line of a combo truth file that is not blank, in the order of the lines (the order of ParseTruth and
// ParseCallTruth). A line without them is an error: it is not a row of a combo.
func readComboTags(b []byte) ([]comboTag, error) {
	var out []comboTag
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var t comboTag
		if err := json.Unmarshal([]byte(line), &t); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if t.Ctx == "" || t.Combo == "" {
			return nil, fmt.Errorf("line %d: no ctx or combo: is this a row of combos/ (rivus-bench v0.6.0 or newer)?", n)
		}
		out = append(out, t)
	}
	return out, sc.Err()
}

// comboResult is what the measurement of the combos gives for one language.
type comboResult struct {
	Lang string
	// Dir is dirArg, dirRet, dirXmod, dirAsync, dirDyn, dirNest or dirTry: each direction of a language is a result of its own (Key: "go:ret", "go:xmod", "go:async", "go:dyn", "go:nest", "go:try"), counted and guarded apart from the argument one.
	Dir   string
	Rows  []ComboRow
	Calls []ComboCallRow
	// OutOfScope is the number of the flow rows that were not measured (-default-flags: the rows that are not of type string).
	OutOfScope int
	// NoTruth: the checkout has no combo for the language (comboLang): nothing was measured.
	NoTruth bool
}

// Key names the result in combos.json and baselines/combos: the language, and ":ret" for the return direction and ":xmod" for the other module.
func (r comboResult) Key() string { return dirKey(r.Lang, r.Dir) }

// dirKey is the key of a language in a direction.
func dirKey(lang, dir string) string {
	if slices.Contains(keyedDirs(), dir) {
		return lang + ":" + dir
	}
	return lang
}

// baseLang is the language of a key of dirKey ("go:ret" is Go's).
func baseLang(key string) string {
	l, _, _ := strings.Cut(key, ":")
	return l
}

// runCombos measures the combos of every language of the list: the flow rows and, with calls, the calls rows. Every language is checked first, as
// for the rows of truth/<lang>.
func runCombos(list, rivus, bench string, workers int, calls bool, dirs ...string) ([]comboResult, error) {
	if len(dirs) == 0 {
		dirs = comboDirs
	}
	langs, err := parseLangs(list)
	if err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp("", "benchcmp-combos")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	type unit struct {
		l   Lang
		dir string
	}
	var cls []unit
	var out []comboResult
	for _, l := range langs {
		for _, dir := range dirs {
			cl, ok, err := comboLangDir(l, bench, tmp, dir)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", dirKey(l.Name, dir), err)
			}
			if !ok {
				out = append(out, comboResult{Lang: l.Name, Dir: dir, NoTruth: true})
				continue
			}
			if err := cl.Check(bench); err != nil {
				return nil, err
			}
			cls = append(cls, unit{cl, dir})
		}
	}
	// the combos of every direction of a language that can be batched are analysed by batches: the packages of combos/go are loaded once for each batch. Not
	// xmod and xwork (Lang.Xmod): their fixtures are modules of their own, which the load of a batch does not hold, so a batch would load
	// packages for nothing and then load each fixture one after the other; they run alone, each worker taking the next fixture when it is free
	for _, l := range langs {
		var planned []unit
		var holding []string // the load of a batch is of the directions that are measured only
		for _, u := range cls {
			if u.l.Name == l.Name && u.l.Xmod == nil {
				planned = append(planned, u)
				holding = append(holding, comboFixtures(u.l.Name, u.dir))
			}
		}
		if err := prefetchLang(l, batchCombos, rivus, bench, tmp, workers, func() {
			for _, u := range planned {
				planComboLang(u.l, rivus, bench, tmp, calls, u.dir)
			}
		}, holding...); err != nil {
			return nil, fmt.Errorf("%s: combos: %w", l.Name, err)
		}
	}
	for _, u := range cls {
		r, err := runComboLang(u.l, rivus, bench, tmp, workers, calls, u.dir)
		if err != nil {
			logUnusedPrefetch("combos")
			return nil, fmt.Errorf("%s: combos: %w", dirKey(u.l.Name, u.dir), err)
		}
		out = append(out, r)
	}
	logUnusedPrefetch("combos")
	sort.Slice(out, func(i, j int) bool {
		if out[i].Lang != out[j].Lang {
			return out[i].Lang < out[j].Lang
		}
		return out[i].Dir == dirArg && out[j].Dir != dirArg
	})
	return out, nil
}

// planComboLang goes through the fixtures of a direction with the analyses noted (prefetch).
func planComboLang(l Lang, rivus, bench, tmp string, calls bool, dir string) {
	files, _ := filepath.Glob(filepath.Join(comboRoot(bench, l.Name, dir), "truth", "*.flow.jsonl"))
	sort.Strings(files)
	for _, f := range files {
		_, _, _, _, _ = comboFixture(l, rivus, bench, strings.TrimSuffix(filepath.Base(f), ".flow.jsonl"), tmp, calls, dir)
	}
}

// runComboLang runs rivus once on every combo fixture of the language (rivus analyze -db; with calls, rivus graph calls on that graph) and
// classifies its rows. A fixture that has no row to measure (-default-flags, and no calls) is not run.
func runComboLang(l Lang, rivus, bench, tmp string, workers int, calls bool, dir string) (comboResult, error) {
	res := comboResult{Lang: l.Name, Dir: dir}
	files, err := filepath.Glob(filepath.Join(comboRoot(bench, l.Name, dir), "truth", "*.flow.jsonl"))
	if err != nil {
		return res, err
	}
	sort.Strings(files)
	type out struct {
		rows       []ComboRow
		calls      []ComboCallRow
		lines      int
		outOfScope int
		err        error
	}
	outs := make([]out, len(files))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(workers, 1))
	for i, f := range files {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			fixture := strings.TrimSuffix(filepath.Base(f), ".flow.jsonl")
			o := &outs[i]
			o.rows, o.calls, o.lines, o.outOfScope, o.err = comboFixture(l, rivus, bench, fixture, tmp, calls, dir)
			if o.err != nil {
				o.err = fmt.Errorf("%s: %w", fixture, o.err)
			}
		}()
	}
	wg.Wait()
	lines, n := 0, 0
	for _, o := range outs {
		if o.err != nil {
			return res, o.err
		}
		res.Rows = append(res.Rows, o.rows...)
		res.Calls = append(res.Calls, o.calls...)
		res.OutOfScope += o.outOfScope
		lines += o.lines
	}
	for _, c := range res.Calls {
		if !c.Class.isExtra() {
			n++
		}
	}
	if n != lines {
		return res, fmt.Errorf("%d lines of the ground truth of the calls, %d of them classified", lines, n)
	}
	return res, nil
}

// comboFixture classifies the rows of one combo fixture. lines is the number of the lines of its calls truth (0 without calls).
func comboFixture(l Lang, rivus, bench, fixture, tmp string, calls bool, dir string) (rows []ComboRow, crows []ComboCallRow, lines, outOfScope int, err error) {
	truthDir := filepath.Join(comboRoot(bench, l.Name, dir), "truth")
	fb, err := os.ReadFile(filepath.Join(truthDir, fixture+".flow.jsonl"))
	if err != nil {
		return nil, nil, 0, 0, err
	}
	truths, err := ParseTruth(bytes.NewReader(fb))
	if err != nil {
		return nil, nil, 0, 0, err
	}
	tags, err := readComboTags(fb)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	var keep []Truth
	var keepTags []comboTag
	for i, t := range truths {
		if t.Fixture != fixture {
			return nil, nil, 0, 0, fmt.Errorf("a flow row of fixture %q", t.Fixture)
		}
		if defaultFlags && t.Type != "string" {
			outOfScope++
			continue
		}
		t.OnPath = true
		keep, keepTags = append(keep, t), append(keepTags, tags[i])
	}
	var ctruths []CallTruth
	var ctags []comboTag
	if calls {
		cb, err := os.ReadFile(filepath.Join(truthDir, fixture+".calls.jsonl"))
		if err != nil {
			return nil, nil, 0, 0, err
		}
		if ctruths, err = ParseCallTruth(bytes.NewReader(cb)); err != nil {
			return nil, nil, 0, 0, fmt.Errorf("calls: %w", err)
		}
		if ctags, err = readComboTags(cb); err != nil {
			return nil, nil, 0, 0, fmt.Errorf("calls: %w", err)
		}
		for _, t := range ctruths {
			if t.Fixture != fixture {
				return nil, nil, 0, 0, fmt.Errorf("a calls row of fixture %q", t.Fixture)
			}
		}
	}
	if len(keep) == 0 && !calls {
		return nil, nil, 0, outOfScope, nil
	}
	if hasPairedDirs(dir) {
		// one analysis per direction: the return fixture is a directory of its own (<fixture>--ret)
		for _, p := range splitPaired(fixture, keep, keepTags, ctruths, ctags) {
			r, c, err := comboAnalyze(l, rivus, bench, p.unit, tmp, p.keep, p.keepTag, p.calls, p.callTag, calls, dir)
			if err != nil {
				return nil, nil, 0, 0, fmt.Errorf("%s: %w", p.unit, err)
			}
			rows, crows, lines = append(rows, r...), append(crows, c...), lines+len(p.calls)
		}
		return rows, crows, lines, outOfScope, nil
	}
	if dir == dirXmod {
		// one analysis per directory (xmodUnits): the xwork fixture is a directory of its own (<fixture>@xwork); the other contexts (xmod, xmod-deep, xmod-method) share the
		// fixture directory and are analysed once. A row is measured in the directory of its context.
		// A row of another context would be skipped by the loop below, and neither measured nor counted: it is an error.
		for _, tag := range append(append([]comboTag(nil), keepTags...), ctags...) {
			if !slices.Contains(xmodCtxs, tag.Ctx) {
				return nil, nil, 0, 0, fmt.Errorf("%s: a row of the context %q (xmod fixtures know %v)", fixture, tag.Ctx, xmodCtxs)
			}
		}
		for _, unit := range xmodUnits(fixture) {
			var k []Truth
			var kt []comboTag
			for i, t := range keep {
				if xmodUnit(fixture, keepTags[i].Ctx) == unit {
					k, kt = append(k, t), append(kt, keepTags[i])
				}
			}
			var ct []CallTruth
			var ctt []comboTag
			for i, t := range ctruths {
				if xmodUnit(fixture, ctags[i].Ctx) == unit {
					ct, ctt = append(ct, t), append(ctt, ctags[i])
				}
			}
			if len(k) == 0 && len(ct) == 0 {
				continue
			}
			r, c, err := comboAnalyze(l, rivus, bench, unit, tmp, k, kt, ct, ctt, calls, dir)
			if err != nil {
				return nil, nil, 0, 0, fmt.Errorf("%s: %w", unit, err)
			}
			rows, crows, lines = append(rows, r...), append(crows, c...), lines+len(ct)
		}
		return rows, crows, lines, outOfScope, nil
	}
	rows, crows, err = comboAnalyze(l, rivus, bench, fixture, tmp, keep, keepTags, ctruths, ctags, calls, dir)
	return rows, crows, len(ctruths), outOfScope, err
}

// comboAnalyze runs rivus once on the fixture directory unit and classifies the given rows with the result. unit is the name of the fixture, or for the other
// module the name of the directory of one context (xmodUnit).
func comboAnalyze(l Lang, rivus, bench, unit, tmp string, keep []Truth, keepTags []comboTag, ctruths []CallTruth, ctags []comboTag, calls bool, dir string) (rows []ComboRow, crows []ComboCallRow, err error) {
	fixture := unit
	var src *Source
	if l.Source != nil {
		if src, err = l.Source(bench, fixture); err != nil {
			return nil, nil, err
		}
	}
	rules, err := l.Rules(bench, fixture)
	if err != nil {
		return nil, nil, err
	}
	rulesFile := filepath.Join(tmp, l.Name+"-"+dir+"-"+fixture+".rules.yaml")
	ruleFlags, err := writeRules(l, rulesFile, rules)
	if err != nil {
		return nil, nil, err
	}
	graph := filepath.Join(tmp, l.Name+"-"+dir+"-"+fixture+".graph.db")
	args := append(append([]string{}, flowFlags()...), "-detail", "summary", "-db", graph)
	args = append(args, ruleFlags...)
	analysis, err := analyzeUnit(rivus, append(args, l.Args(bench, fixture)...))
	if errors.Is(err, errPlanned) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("rivus analyze: %w", err)
	}
	if analysis, err = l.Xmod.normalizeJSON(bench, fixture, analysis); err != nil {
		return nil, nil, err
	}
	res, err := ParseResult(bytes.NewReader(analysis), src)
	if err != nil {
		return nil, nil, err
	}
	for i, r := range ClassifyAll(l.Name, keep, res) {
		rows = append(rows, ComboRow{Row: r, Ctx: keepTags[i].Ctx, Combo: keepTags[i].Combo, Dir: dir})
	}
	if calls {
		edges, err := runRivus(rivus, "graph", "calls", "-db", graph)
		if err != nil {
			return nil, nil, fmt.Errorf("rivus graph calls: %w", err)
		}
		if edges, err = l.Xmod.normalizeEdges(bench, fixture, edges); err != nil {
			return nil, nil, err
		}
		cres, err := callResult(l, bench, fixture, analysis, edges, src)
		if err != nil {
			return nil, nil, err
		}
		// ClassifyCalls gives a row per line of the ground truth, in the order of the lines, and then the extra edges
		for i, r := range ClassifyCalls(l.Name, truthFixture(unit, dir), ctruths, cres) {
			c := ComboCallRow{CallRow: r, Dir: dir}
			if i < len(ctags) {
				c.Ctx, c.Combo = ctags[i].Ctx, ctags[i].Combo
			}
			crows = append(crows, c)
		}
	}
	_ = os.Remove(graph)
	return rows, crows, nil
}

// truthFixture is the fixture that the rows of a unit name: the unit without the suffix of the directory of its direction or context.
func truthFixture(unit, dir string) string {
	if hasPairedDirs(dir) {
		return strings.TrimSuffix(unit, pairedRetSuffix)
	}
	return strings.TrimSuffix(unit, xmodWorkSuffix)
}
