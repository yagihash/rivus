// Command scalecmp runs rivus on the inputs of goscalegen or of rivus-bench (gen-scale) at sizes N, 2N, (4N), collects the counts of
// work that depend on the input only, and gates the ratio of a doubling: a shape that was linear and
// is not any more fails. The time and the memory are written down and never gated.
//
//	go run ./scripts/scalecmp -rivus ./rivus [-config scripts/scalecmp/shapes.json] [-json out.json] [-only scc,dyn] [-bench <rivus-bench>]
//
// The Markdown goes to stdout, the JSON (one measurement: one line of a history) to -json. Exit 0: every
// gate passed; 1: a gate failed; 2: it could not measure (no shape, rivus failed, a count is missing).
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
	"strings"
	"time"
)

func main() { os.Exit(run()) }

func run() int {
	rivus := flag.String("rivus", "", "the rivus binary (required)")
	config := flag.String("config", "scripts/scalecmp/shapes.json", "the file of the shapes")
	jsonOut := flag.String("json", "", "write the JSON of the measurement to this file")
	only := flag.String("only", "", "measure only these shapes (comma separated)")
	repo := flag.String("repo", ".", "the checkout of rivus (goscalegen is built from it)")
	bench := flag.String("bench", "", "the checkout of rivus-bench for the shapes of gen \"rivus-bench\" (default: scripts/bench/fetch.sh)")
	flag.Parse()
	if *rivus == "" {
		fmt.Fprintln(os.Stderr, "scalecmp: -rivus is required")
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	rep, err := measureAll(ctx, *repo, *rivus, *config, *only, *bench)
	if err != nil {
		fmt.Fprintln(os.Stderr, "scalecmp:", err)
		return 2
	}
	writeMarkdown(os.Stdout, rep)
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

func measureAll(ctx context.Context, repo, rivus, config, only, bench string) (*Report, error) {
	cfg, err := loadConfig(config)
	if err != nil {
		return nil, err
	}
	shapes, err := selectShapes(cfg.Shapes, only, config)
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
	rep := &Report{Schema: 1, Time: time.Now().UTC().Format(time.RFC3339), GoVersion: runtime.Version(), Workers: 1, OK: true, Failures: []string{}}
	for i := range shapes {
		s := &shapes[i]
		res := ShapeResult{Name: s.Name, Param: s.Param, Gate: s.Gate, Limit: s.MaxRatio}
		for _, n := range s.sizes() {
			fmt.Fprintf(os.Stderr, "scalecmp: %s %s=%d\n", s.Name, s.Param, n)
			r, err := measure(ctx, tl, rivusAbs, work, s, n)
			if err != nil {
				return nil, fmt.Errorf("%s N=%d: %w", s.Name, n, err)
			}
			res.Runs = append(res.Runs, r)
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
