package probe

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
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
	// built-in rules only, so that a row under check does not stand for a body in the analysis of another target.
	RuleFiles []string
	// Whole analyses everything that the loaded packages reach as well as the targets. It is there to show that the
	// narrowed analysis gives the same summaries.
	Whole bool
	// Numeric analyses as analyze does with -numeric-taint and compares the numeric_flows of the rows too. The flows that
	// only -numeric-taint makes, in a body or in a row, are marked (Entry.Numeric).
	Numeric bool
}

// Report is what was found.
type Report struct {
	Funcs []FuncReport
	// Missing are the targets that no row names.
	Missing []string
	Stats   Stats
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
	analysis, err := rules(nil)
	if err != nil {
		return nil, err
	}
	rows, err := rules(cfg.RuleFiles)
	if err != nil {
		return nil, err
	}
	patterns := cfg.Load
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

	targets, err := targetsOf(prog, cfg.Packages, cfg.Funcs)
	if err != nil {
		return nil, err
	}
	for _, r := range []*model.Rules{analysis, rows} {
		if err := expand(r, prog); err != nil {
			return nil, err
		}
	}

	opts := goir.Options{All: true, Roots: rootsOf(targets)}
	if cfg.Whole {
		narrow := opts.Roots
		opts.Roots = func(fn *ssa.Function) bool { return prog.Own[fn] || narrow(fn) }
	}
	converted, err := goir.Extract(prog, opts)
	if err != nil {
		return nil, err
	}
	// after the conversion, which names the instances: a row without type arguments is made for each, as analyze does
	for _, r := range []*model.Rules{analysis, rows} {
		r.ExpandInstances(converted.InstancesWithCanonical())
		if err := r.Validate(); err != nil {
			return nil, err
		}
	}
	if len(converted.TypeAliases) > 0 {
		c := converted.CanonType()
		analysis.Canonicalize(c)
		rows.Canonicalize(c)
	}
	texts := goir.NewTexts(prog)
	src := ir.MemSource(converted)
	st := sites.Enumerate(src, texts, analysis)
	graph, err := sg.BuildConsumingContext(ctx, src)
	if err != nil {
		return nil, err
	}
	rep.Stats.Build = time.Since(start)

	start = time.Now()
	analyse := func(numeric bool) *bodies {
		topts := taint.DefaultOptions()
		topts.TrackUnread = true
		// as analyze does for Go: it follows one character without -numeric-taint, which follows every number
		topts.NumericTaint, topts.CharTaint = numeric, !numeric
		eng := taint.New(graph, texts, st, analysis, topts)
		eng.SetLoadErrors(prog.LoadErrors)
		eng.Run()
		return &bodies{eng: eng, graph: graph, sites: st}
	}
	b := analyse(cfg.Numeric)
	// to tell what -numeric-taint adds to a body (body.beyond)
	var plain *bodies
	if cfg.Numeric {
		plain = analyse(false)
	}
	rep.Stats.Analyze = time.Since(start)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rep.Stats.Functions = len(graph.Funcs)
	if err := rep.dump(b.eng); err != nil {
		return nil, err
	}

	for _, t := range targets {
		row := rowOf(rows, t, cfg.Numeric)
		if !row.any {
			rep.Missing = append(rep.Missing, t.symbol)
		}
		of := b.of(t)
		if plain != nil {
			of.numeric = of.beyond(plain.of(t))
		}
		rep.Funcs = append(rep.Funcs, compare(t, row, of))
	}
	return rep, nil
}

func (r *Report) dump(eng *taint.Engine) error {
	var buf bytes.Buffer
	if err := eng.WriteSummaryDump(&buf); err != nil {
		return err
	}
	r.Summaries = map[string]string{}
	for line := range strings.Lines(buf.String()) {
		id, rest, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		if !ok {
			return fmt.Errorf("probe: unreadable summary line %q", line)
		}
		r.Summaries[id] = rest
		elems, _, _ := strings.Cut(strings.TrimPrefix(rest, "elems="), "\t")
		n, err := strconv.Atoi(elems)
		if err != nil {
			return fmt.Errorf("probe: unreadable summary line %q: %w", line, err)
		}
		r.Stats.SummaryElems += n
	}
	return nil
}

// rules are the built-in rules and those of the files.
func rules(files []string) (*model.Rules, error) {
	sets, err := builtin.Load()
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		set, err := readRules(f)
		if err != nil {
			return nil, err
		}
		sets = append(sets, set)
	}
	r := model.Merge(sets...)
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return r, nil
}

// expand makes the rows that stand for implementations, major versions and instances, as analyze does.
func expand(r *model.Rules, prog *gossa.Program) error {
	r.ExpandMajors(prog.PackagePaths())
	r.Expand(prog, model.DefaultMaxImplementations)
	return r.Validate()
}
