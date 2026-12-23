package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

func main() { os.Exit(run()) }

func run() int {
	rivus := flag.String("rivus", "", "the rivus binary (required)")
	config := flag.String("config", "scripts/scalecmp/shapes.json", "the file of the shapes (several: comma separated; a shape name is in one file only)")
	jsonOut := flag.String("json", "", "write the JSON of the measurement to this file")
	only := flag.String("only", "", "measure only these shapes (comma separated)")
	repo := flag.String("repo", ".", "the checkout of rivus (goscalegen is built from it)")
	bench := flag.String("bench", "", "the checkout of rivus-bench for the shapes of gen \"rivus-bench\" (default: scripts/bench/fetch.sh)")
	steps := flag.Int("steps", 0, "measure this many sizes of each shape (N, 2N, ...), 2 to 6, in place of the steps of the config")
	jobs := flag.Int("jobs", 1, "with -baseline: how many runs at a time, 1 to 4 (the counts do not depend on it; the times then are of a loaded machine)")
	baseline := flag.String("baseline", "", "compare the counts of work of every size with this file, and fail when one is above it")
	update := flag.Bool("write-baseline", false, "write the file of -baseline from this run in place of comparing with it")
	flag.Parse()
	if *rivus == "" {
		fmt.Fprintln(os.Stderr, "scalecmp: -rivus is required")
		return 2
	}
	if *steps != 0 && (*steps < 2 || *steps > 6) {
		fmt.Fprintln(os.Stderr, "scalecmp: -steps must be 2 to 6")
		return 2
	}
	if *update && *baseline == "" {
		fmt.Fprintln(os.Stderr, "scalecmp: -write-baseline needs -baseline")
		return 2
	}
	if *jobs < 1 || *jobs > 4 || (*jobs > 1 && *baseline == "") {
		fmt.Fprintln(os.Stderr, "scalecmp: -jobs must be 1 to 4, and more than 1 needs -baseline")
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *ladderFlags.sizes != "" {
		code, err := runLadder(ctx, *repo, *rivus, *config, *only, *bench, *ladderFlags.sizes, *ladderFlags.timeout, *ladderFlags.stopMemory, *jsonOut, *ladderFlags.md, os.Stdout)
		if err != nil {
			fmt.Fprintln(os.Stderr, "scalecmp:", err)
		}
		return code
	}
	// the file is read before anything is measured: a broken one is known at once
	var base *Baseline
	if *baseline != "" && !*update {
		b, err := loadBaseline(*baseline)
		if err != nil {
			fmt.Fprintln(os.Stderr, "scalecmp:", err)
			return 2
		}
		base = b
	}
	rep, err := measureAll(ctx, *repo, *rivus, *config, *only, *bench, watchOptions{steps: *steps, baseline: *baseline != "", jobs: *jobs})
	if err != nil {
		fmt.Fprintln(os.Stderr, "scalecmp:", err)
		return 2
	}
	switch {
	case base != nil:
		notes := base.compare(rep, *only == "")
		writeBaselineMarkdown(os.Stdout, rep, notes)
		if len(rep.Failures)+len(notes) > 0 {
			writeRewriteHint(os.Stdout, *config, *baseline)
		}
	case *update:
		if err := writeBaseline(*baseline, rep, *only == ""); err != nil {
			fmt.Fprintln(os.Stderr, "scalecmp:", err)
			return 2
		}
		writeBaselineMarkdown(os.Stdout, rep, nil)
	default:
		writeMarkdown(os.Stdout, rep)
	}
	if *jsonOut != "" {
		b, _ := json.MarshalIndent(rep, "", "  ")
		if err := os.WriteFile(*jsonOut, append(b, '\n'), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "scalecmp:", err)
			return 2
		}
	}
	if !rep.OK {
		return 1
	}
	return 0
}

// watchOptions is how a watch differs from the plain one of the configuration.
type watchOptions struct {
	steps    int  // sizes of each shape; 0: the steps of the config
	baseline bool // the counts of baselineCounts are collected too, and rivus index and rivus graph are not timed
	jobs     int  // runs at a time; 0 is 1
}

func measureAll(ctx context.Context, repo, rivus, config, only, bench string, opt watchOptions) (*Report, error) {
	all, err := loadShapes(config)
	if err != nil {
		return nil, err
	}
	shapes, err := selectShapes(all, only, config)
	if err != nil {
		return nil, err
	}
	if len(shapes) == 0 {
		return nil, fmt.Errorf("no shape to measure")
	}
	rivusAbs, err := filepath.Abs(rivus)
	if err != nil {
		return nil, err
	}
	work, err := os.MkdirTemp("", "scalecmp-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	tl, err := buildTools(ctx, repo, work, bench, shapes)
	if err != nil {
		return nil, err
	}
	for i := range shapes {
		s := &shapes[i]
		if opt.steps != 0 {
			s.Steps = opt.steps
		}
		if opt.baseline {
			s.Record = append(slices.Clone(s.Record), baselineCounts...)
			s.noGraph = true
		}
	}
	runs, err := runShapes(ctx, shapes, opt.jobs, func(ctx context.Context, s *Shape, n int) (Run, error) {
		fmt.Fprintf(os.Stderr, "scalecmp: %s %s=%d\n", s.Name, s.Param, n)
		return measure(ctx, tl, rivusAbs, work, s, n)
	})
	if err != nil {
		return nil, err
	}
	rep := &Report{Schema: 1, Time: time.Now().UTC().Format(time.RFC3339), GoVersion: runtime.Version(), Workers: 1, OK: true, Failures: []string{}}
	for i := range shapes {
		s := &shapes[i]
		res := ShapeResult{Name: s.Name, Param: s.Param, Gate: s.Gate, Limit: s.MaxRatio, Runs: runs[i]}
		if s.Lang != "go" {
			res.Lang = s.Lang
		}
		res.Ratios = ratios(s, res.Runs)
		if f := failures(s.Name, res.Ratios); len(f) > 0 {
			rep.OK = false
			rep.Failures = append(rep.Failures, f...)
		}
		rep.Shapes = append(rep.Shapes, res)
	}
	return rep, nil
}

// loadShapes reads the files of the config (comma separated) and gives their shapes in the order of the files. A name twice is an error.
func loadShapes(config string) ([]Shape, error) {
	var all []Shape
	seen := map[string]string{}
	for _, f := range strings.Split(config, ",") {
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		cfg, err := loadConfig(f)
		if err != nil {
			return nil, err
		}
		for _, sh := range cfg.Shapes {
			if prev, ok := seen[sh.Name]; ok {
				return nil, fmt.Errorf("shape %s is in %s and in %s", sh.Name, prev, f)
			}
			seen[sh.Name] = f
		}
		all = append(all, cfg.Shapes...)
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("no shape in %q", config)
	}
	return all, nil
}

// selectShapes keeps the shapes named in only (comma separated; an empty element, as in "scc,", is skipped); an empty only keeps all.
func selectShapes(all []Shape, only, config string) ([]Shape, error) {
	if only == "" {
		return all, nil
	}
	want := map[string]bool{}
	for _, n := range strings.Split(only, ",") {
		if n = strings.TrimSpace(n); n != "" {
			want[n] = true
		}
	}
	var shapes []Shape
	for _, s := range all {
		if want[s.Name] {
			shapes = append(shapes, s)
			delete(want, s.Name)
		}
	}
	for n := range want {
		return nil, fmt.Errorf("-only: no shape %q in %s", n, config)
	}
	return shapes, nil
}
