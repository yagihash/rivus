package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"
)

// The functions that the graph is asked about: they are in every input of gen-scale (Dart; Rust has rustGraphTargets), so what is asked depends on the input only.
// The callers of the sink are one per unit (N of them); the path goes from the entry of the lane of strings to its sink.
const (
	graphSinkTarget = "package:scalegen/bench.dart#sinkString"
	graphPathFrom   = "package:scalegen/run.dart#run_string"
)

// rustGraphTargets are the same two functions in the input of Rust: the sink and the entry of the lane of strings, in the crate that prepareRust read from the Cargo.toml.
func rustGraphTargets(crate string) (sink, from string) {
	return crate + "::bench::sink_string", crate + "::run::run_string"
}

// graphTimes is the time of `rivus index` and of two queries of `rivus graph` on the input of a shape of Dart or Rust. They are recorded and never gated
// (the order of the work and the state of the machine decide them). A command that fails, or an answer without a caller or a path, is an error: the
// time of a query that found nothing says nothing.
func graphTimes(ctx context.Context, rivus, dir, lang string, r *Run) error {
	graphSinkTarget, graphPathFrom := graphSinkTarget, graphPathFrom
	if lang == "rust" {
		crate, err := rustCrateName(dir)
		if err != nil {
			return err
		}
		graphSinkTarget, graphPathFrom = rustGraphTargets(crate)
	}
	graph := filepath.Join(dir, "scale.graph")
	timed := func(dst **int64, args ...string) ([]byte, error) {
		t0 := time.Now()
		out, err := command(ctx, dir, rivus, args...)
		ms := time.Since(t0).Milliseconds()
		*dst = &ms
		return out, err
	}
	if _, err := timed(&r.IndexMS, "index", "-no-deps", "-lang", lang, "-graph", graph, "-C", dir); err != nil {
		return fmt.Errorf("rivus index: %w", err)
	}
	out, err := timed(&r.CallersMS, "graph", "callers", "-graph", graph, "--limit", "1000000", graphSinkTarget)
	if err != nil {
		return fmt.Errorf("rivus graph callers: %w", err)
	}
	var callers struct {
		Edges []json.RawMessage `json:"edges"`
	}
	if err := json.Unmarshal(out, &callers); err != nil || len(callers.Edges) == 0 {
		return fmt.Errorf("rivus graph callers %s: no caller in the answer (%v)", graphSinkTarget, err)
	}
	out, err = timed(&r.PathMS, "graph", "path", "-graph", graph, "--from", graphPathFrom, "--to", graphSinkTarget)
	if err != nil {
		return fmt.Errorf("rivus graph path: %w", err)
	}
	var path struct {
		Paths []json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(out, &path); err != nil || len(path.Paths) == 0 {
		return fmt.Errorf("rivus graph path %s to %s: no path in the answer (%v)", graphPathFrom, graphSinkTarget, err)
	}
	return nil
}
