package probe

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// Config says what to load, which functions to probe and what to compare them with.
type Config struct {
	// Dir is the directory of the module the packages are loaded in.
	Dir string
	// Load are the patterns to load; "./..." when empty. The packages of the targets have to be among what they reach.
	Load []string
	// Packages are import paths: their exported functions and the exported methods of their exported types are targets.
	Packages []string
	// Funcs are symbols of single functions that are targets too ("(*example.com/p.T).M").
	Funcs []string
	// RuleFiles are rule files whose rows are compared, added to the built-in ones. The bodies are analysed with the
	// built-in rules only, and without those of the probed packages that a body can stand for (dropOwnRows), so that a
	// row under check does not stand for a body in the analysis of another target.
	RuleFiles []string
	// Bundled are shipped model files whose rows are compared: names of files, "std" or "packs" (bundled.go).
	Bundled []string
	// Rows are symbols that rows name, which are targets too. Unlike Funcs, one that has no body is not an error: it is
	// listed (Report.NoBody).
	Rows []string
	// Unrowed, when set, is an import path whose exported functions and methods with no row are listed (Report.Missing),
	// not analysed; it is loaded when Load is empty, as are the packages of the standard library that the functions of Rows
	// call.
	Unrowed string
	// FuncTimeout bounds the analysis of one function; zero is the default of the engine.
	FuncTimeout time.Duration
	// Whole analyses everything that the loaded packages reach as well as the targets. It is there to show that the
	// narrowed analysis gives the same summaries.
	Whole bool
	// Numeric analyses as analyze does with -numeric-taint and compares the NumericFlows of the rows too. The flows that
	// only -numeric-taint makes, in a body or in a row, are marked (Entry.Numeric).
	Numeric bool
	// stopAt is where the analysis stops, which Child sets from the limits of its package.
	stopAt bounds
	// noSummaries leaves Report.Summaries empty: the process of a package does not send them, and their text takes memory
	// that a run stopped at the memory limit does not have.
	noSummaries bool
	// tune, when set, changes the options of the run of one batch: tests stop a run with it, not by the clock or the memory
	// of the machine.
	tune func(*taint.Options, *sg.Program)
	// trustRows compares trusting the rows of the callees (trust.go).
	trustRows bool
	// shipped are rule files that stand for built-in ones in the analysis, for tests.
	shipped []string
}

// Report is what was found.
type Report struct {
	Funcs []FuncReport
	// Missing are the targets that no row names.
	Missing []string
	// NoBody are the symbols of Config.Rows that no function with a body was loaded for, and the functions of the probed
	// packages without a body whose built-in rows therefore stay in the analysis.
	NoBody []string
	Stats  Stats
	// Summaries is one line per analysed function that says what its summary is (taint.Engine.WriteSummaryDump): two
	// runs give the same line for a function when they found the same of it.
	Summaries map[string]string
}

// Stats counts the work.
type Stats struct {
	Functions    int // functions analysed
	SummaryElems int
	Load         time.Duration // packages
	Build        time.Duration // conversion and the graph
	Analyze      time.Duration
}

// Run probes the targets.
func Run(ctx context.Context, cfg Config) (*Report, error) {
	shipped, err := userSets(cfg.shipped)
	if err != nil {
		return nil, err
	}
	// full has every built-in row; analysis loses those of the probed packages once their bodies are known
	full, err := rules(nil, shipped...)
	if err != nil {
		return nil, err
	}
	analysis, err := rules(nil, shipped...)
	if err != nil {
		return nil, err
	}
	bundled, err := bundledSets(cfg.Bundled)
	if err != nil {
		return nil, err
	}
	rows, err := rules(cfg.RuleFiles, bundled...)
	if err != nil {
		return nil, err
	}
	patterns := cfg.Load
	if len(patterns) == 0 && cfg.Unrowed != "" {
		callees, err := stdCallees(cfg.Dir, cfg.Unrowed, cfg.Rows)
		if err != nil {
			return nil, err
		}
		patterns = append([]string{cfg.Unrowed}, callees...)
	}
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	rep := &Report{}
	start := time.Now()
	prog, err := goir.Load(cfg.Dir, patterns, gossa.Options{Deps: true, Context: ctx})
	if err != nil {
		return nil, err
	}
	rep.Stats.Load = time.Since(start)
	start = time.Now()

	funcs := cfg.Funcs
	if len(cfg.Rows) > 0 {
		var found []string
		found, rep.NoBody = withBody(prog, cfg.Rows)
		funcs = slices.Concat(funcs, found)
	}
	var targets []target
	if len(cfg.Packages)+len(funcs) > 0 {
		if targets, err = targetsOf(prog, cfg.Packages, funcs); err != nil {
			return nil, err
		}
		if len(targets) == 0 {
			return nil, errors.New("probe: no function to probe")
		}
	}
	opts := goir.Options{All: true, Roots: rootsOf(targets)}
	if cfg.Whole {
		narrow := opts.Roots
		opts.Roots = func(fn *ssa.Function) bool { return prog.Own[fn] || narrow(fn) }
	}
	vars := packageVars(prog)
	// before the conversion, which lets go of the bodies of go/ssa
	bodied, bodiless := declared(prog, targets)
	converted, err := goir.Extract(prog, opts)
	if err != nil {
		return nil, err
	}
	// after the conversion, which names the instances and the aliases
	for _, r := range []*model.Rules{full, analysis, rows} {
		if _, err := r.Fit(converted, goir.Converted{Program: prog, Code: ir.MemSource(converted)}, model.DefaultMaxImplementations); err != nil {
			return nil, err
		}
	}
	texts := goir.NewTexts(prog)
	src := ir.MemSource(converted)
	dropped, kept := dropOwnRows(analysis, bodied, bodiless)
	if len(kept) > 0 {
		rep.NoBody = slices.Compact(slices.Sorted(slices.Values(slices.Concat(rep.NoBody, kept))))
	}
	var stripped map[ir.FuncID]string
	if cfg.trustRows {
		stripped = stripRowed(converted, analysis, targets)
	}
	st := sites.Enumerate(src, texts, analysis)
	graph, err := sg.BuildConsumingContext(ctx, src)
	if err != nil {
		return nil, err
	}
	rep.Stats.Build = time.Since(start)

	start = time.Now()
	stop := newMemoryStop(cfg.stopAt.memory)
	// analyse is one run on the part of the graph of a batch; cut is the limit that stopped it, "" when none did.
	analyse := func(rules *model.Rules, part *sg.Program, numeric bool) (b *bodies, cut Outcome) {
		topts := taint.DefaultOptions()
		topts.TrackUnread = true
		topts.FuncTimeout = cfg.FuncTimeout
		if !cfg.stopAt.deadline.IsZero() {
			// zero is no limit, and what is over is a limit that has passed
			topts.Timeout = max(time.Until(cfg.stopAt.deadline), time.Nanosecond)
		}
		topts.MemoryStop = &stop.flag
		// as analyze does for Go: it follows one character without -numeric-taint, which follows every number
		topts.NumericTaint, topts.CharTaint = numeric, !numeric
		end := stop.watch()
		defer end()
		if cfg.tune != nil {
			cfg.tune(&topts, part)
		}
		eng := taint.New(part, texts, st, rules, topts)
		eng.SetLoadErrors(prog.LoadErrors)
		res := eng.Run()
		switch {
		case res.Stats.MemoryStopped:
			cut = OutOfMemory
		case res.Stats.TimedOut || res.Stats.RunTimeouts > 0:
			cut = OutOfTime
		}
		unfinished := map[string]bool{}
		for _, f := range res.Unfinished {
			unfinished[f.Func] = true
		}
		return &bodies{eng: eng, graph: part, sites: st, vars: vars, unfinished: unfinished}, cut
	}
	reports := map[string]FuncReport{}
	rep.Summaries = map[string]string{}
	elems := map[string]int{} // the elements of the summary of each function
	// the batches with a flow that a row says and the bodies alone do not show
	type again struct {
		part    *sg.Program
		targets []target
	}
	var recheck []again
	for _, one := range batchesOf(graph, targets, cfg.Whole) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		part := graph.Subset(one.reach)
		b, cut := analyse(analysis, part, cfg.Numeric)
		count(b, elems, cut != "")
		if !cfg.noSummaries {
			if err := rep.dump(b.eng, cut != ""); err != nil {
				return nil, err
			}
		}
		// to tell what -numeric-taint adds to a body (body.beyond)
		var plain *bodies
		if cfg.Numeric {
			var plainCut Outcome
			plain, plainCut = analyse(analysis, part, false)
			cut = cmp.Or(cut, plainCut)
		}
		for _, t := range one.targets {
			of := b.of(t)
			if plain != nil {
				before := plain.of(t)
				of.numeric = of.beyond(before)
				// what the run without the flag did not reach is not a flow that only the flag makes
				if before.cut && !of.cut {
					of.why, of.cut = before.why, true
				}
			}
			f := compare(t, rowOf(rows, t, cfg.Numeric), of)
			if f.Cut {
				f.CutBy = cut
			} else if cfg.trustRows {
				f.Trusted = &Trust{}
				if fn := graph.ByID[t.symbol]; fn != nil {
					f.Trusted.Rows = trustedBy(graph, fn, stripped)
				}
			}
			reports[t.symbol] = f
		}
		if dropped && slices.ContainsFunc(one.targets, func(t target) bool {
			return slices.ContainsFunc(reports[t.symbol].Entries, func(e Entry) bool { return e.Verdict == NotInBody })
		}) {
			recheck = append(recheck, again{part, one.targets})
		}
	}
	// after every batch, so that the time these runs take is not taken from the comparison itself
	for _, one := range recheck {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		b, _ := analyse(full, one.part, cfg.Numeric)
		for _, t := range one.targets {
			f := reports[t.symbol]
			checkWithOwnRows(&f, b.of(t))
			reports[t.symbol] = f
		}
	}
	rep.Stats.Analyze = time.Since(start)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rep.Stats.Functions = len(graph.Funcs)
	for _, n := range elems {
		rep.Stats.SummaryElems += n
	}

	if cfg.Unrowed != "" {
		exported, err := targetsOf(prog, []string{cfg.Unrowed}, nil)
		if err != nil {
			return nil, err
		}
		for _, t := range exported {
			if !rowOf(rows, t, true).any {
				rep.Missing = append(rep.Missing, t.symbol)
			}
		}
	}
	for _, t := range targets {
		if !rowOf(rows, t, cfg.Numeric).any {
			rep.Missing = append(rep.Missing, t.symbol)
		}
		rep.Funcs = append(rep.Funcs, reports[t.symbol])
	}
	return rep, nil
}

// dump adds the summaries of a run to the report.
func (r *Report) dump(eng *taint.Engine, stopped bool) error {
	var buf bytes.Buffer
	if err := eng.WriteSummaryDump(&buf); err != nil {
		return err
	}
	return r.merge(buf.String(), stopped)
}

// merge adds the lines of the summary dump of a run. A function that more than one batch reaches is analysed in each.
func (r *Report) merge(dump string, stopped bool) error {
	for line := range strings.Lines(dump) {
		id, rest, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		if !ok {
			return fmt.Errorf("probe: unreadable summary line %q", line)
		}
		keep(r.Summaries, id, rest, stopped)
	}
	return nil
}

// count puts the elements of the summaries of a run into elems, each function once.
func count(b *bodies, elems map[string]int, stopped bool) {
	for _, fn := range b.graph.Funcs {
		sum := b.eng.SummaryOf(fn)
		if sum == nil {
			continue
		}
		n := 0
		for _, o := range sum.Outputs {
			n += len(o.Elems)
		}
		keep(elems, fn.ID, n, stopped)
	}
}

// keep puts v of the function id into m, but what a run that was stopped says only where there is nothing yet: it may
// have left the function, or what it calls, short.
func keep[V any](m map[string]V, id string, v V, stopped bool) {
	if _, ok := m[id]; !ok || !stopped {
		m[id] = v
	}
}

// userSets are the rule sets of the model and rule files, layered on the built-in ones.
func userSets(paths []string) ([]*model.RuleSet, error) {
	y, err := layer(paths)
	if err != nil {
		return nil, err
	}
	return layeredUser(y, paths)
}

func layeredUser(y builtin.Layering, paths []string) ([]*model.RuleSet, error) {
	var out []*model.RuleSet
	for _, p := range paths {
		set, err := y.UserRuleSet(p)
		if err != nil {
			return nil, err
		}
		out = append(out, set)
	}
	return out, nil
}

func layer(paths []string) (builtin.Layering, error) {
	var files []modelfile.File
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return builtin.Layering{}, fmt.Errorf("probe: %w", err)
		}
		files = append(files, modelfile.File{Name: p, Data: data})
	}
	y, err := builtin.Layer(files, modelfile.Options{})
	if err != nil {
		return builtin.Layering{}, fmt.Errorf("probe: %w", err)
	}
	return y, nil
}

// rules are the built-in rules and those of the model and rule files, layered as the CLI layers them.
func rules(paths []string, more ...*model.RuleSet) (*model.Rules, error) {
	y, err := layer(paths)
	if err != nil {
		return nil, err
	}
	sets, err := y.Load()
	if err != nil {
		return nil, err
	}
	user, err := layeredUser(y, paths)
	if err != nil {
		return nil, err
	}
	// the shipped sets that Load has are not given twice
	for _, m := range more {
		if !slices.ContainsFunc(sets, func(s *model.RuleSet) bool { return s.Name == m.Name }) {
			sets = append(sets, m)
		}
	}
	r := model.Merge(append(sets, user...)...)
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return r, nil
}
