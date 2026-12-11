package main

import (
	"fmt"
	"io"
	"strings"
)

// ShapeResult is a shape with its runs and ratios.
type ShapeResult struct {
	Name   string   `json:"name"`
	Param  string   `json:"param"`
	Lang   string   `json:"lang,omitempty"` // not for Go
	Gate   []string `json:"gate"`
	Limit  float64  `json:"max_ratio"`
	Runs   []Run    `json:"runs"`
	Ratios []Ratio  `json:"ratios"`
}

// Report is one measurement: one line of the history.
type Report struct {
	Schema    int           `json:"schema"`
	Time      string        `json:"time"`
	GoVersion string        `json:"go_version"`
	Workers   int           `json:"workers"`
	OK        bool          `json:"ok"`
	Failures  []string      `json:"failures"`
	Shapes    []ShapeResult `json:"shapes"`
}

func ratioText(r Ratio) string {
	switch {
	case r.Infinite:
		return "∞"
	case r.Value == nil:
		return "-"
	}
	t := fmt.Sprintf("%.2f", *r.Value)
	if r.Gated && !r.OK {
		t = "**" + t + " ✗**"
	}
	return t
}

// writeMarkdown writes the tables for a person: the ratios (the gate), then the counts and the clocks.
func writeMarkdown(w io.Writer, rep *Report) {
	status := "ok"
	if !rep.OK {
		status = "FAILED"
	}
	fmt.Fprintf(w, "## scale: %s\n\n", status)
	if len(rep.Failures) > 0 {
		for _, f := range rep.Failures {
			fmt.Fprintf(w, "- %s\n", f)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "### Ratio of a doubling (gated counts are marked; the limit is per shape)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| shape | count | step | from | to | ratio | limit |")
	fmt.Fprintln(w, "|---|---|---|--:|--:|--:|--:|")
	for _, s := range rep.Shapes {
		for _, r := range s.Ratios {
			lim, name := "", r.Metric
			if r.Gated {
				lim, name = fmt.Sprintf("%.2f", r.Limit), "**"+r.Metric+"**"
			}
			fmt.Fprintf(w, "| %s | %s | %d→%d | %d | %d | %s | %s |\n", s.Name, name, r.FromN, r.ToN, r.From, r.To, ratioText(r), lim)
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "### Clocks and memory (recorded, never gated)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| shape | N | duration_ms | wall_ms | peak memory (MiB) |")
	fmt.Fprintln(w, "|---|--:|--:|--:|--:|")
	for _, s := range rep.Shapes {
		for _, r := range s.Runs {
			fmt.Fprintf(w, "| %s | %d | %d | %d | %.1f |\n", s.Name, r.N, r.DurationMS, r.WallMS, float64(r.PeakMemoryBytes)/(1<<20))
		}
	}
	writeExtractorTimes(w, rep)
	writeGraphTimes(w, rep)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "gated: "+strings.Join(gatedSummary(rep), "; "))
}

func gatedSummary(rep *Report) []string {
	var out []string
	for _, s := range rep.Shapes {
		out = append(out, fmt.Sprintf("%s %s ≤ %.2f", s.Name, strings.Join(s.Gate, "+"), s.Limit))
	}
	return out
}

// writeGraphTimes: the times of rivus index and rivus graph (recorded, never gated). Nothing is written when no run has them (the shapes of Go).
func writeGraphTimes(w io.Writer, rep *Report) {
	var rows []string
	for _, s := range rep.Shapes {
		for _, r := range s.Runs {
			if r.IndexMS != nil || r.CallersMS != nil || r.PathMS != nil {
				rows = append(rows, fmt.Sprintf("| %s | %d | %s | %s | %s |", s.Name, r.N, msOrDash(r.IndexMS), msOrDash(r.CallersMS), msOrDash(r.PathMS)))
			}
		}
	}
	if len(rows) == 0 {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "### rivus index and rivus graph (wall ms; recorded, never gated)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| shape | N | index_ms | graph callers_ms | graph path_ms |")
	fmt.Fprintln(w, "|---|--:|--:|--:|--:|")
	for _, row := range rows {
		fmt.Fprintln(w, row)
	}
}

// msOrDash: a time that was not measured (a step that failed before it) is "-", not 0.
func msOrDash(p *int64) string {
	if p == nil {
		return "-"
	}
	return fmt.Sprint(*p)
}

// writeExtractorTimes: the time of the extractor and of rivus's own part of a run of Dart or Rust (recorded, never gated). The IR bytes are a count (ir_bytes in the ratios).
func writeExtractorTimes(w io.Writer, rep *Report) {
	var rows []string
	for _, s := range rep.Shapes {
		for _, r := range s.Runs {
			if r.ExtractorMS != nil || r.ReadMS != nil {
				rows = append(rows, fmt.Sprintf("| %s | %d | %s | %s |", s.Name, r.N, msOrDash(r.ExtractorMS), msOrDash(r.ReadMS)))
			}
		}
	}
	if len(rows) == 0 {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "### extractor and rivus (ms; recorded, never gated)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| shape | N | extractor_ms | rivus read_ms |")
	fmt.Fprintln(w, "|---|--:|--:|--:|")
	for _, row := range rows {
		fmt.Fprintln(w, row)
	}
}
