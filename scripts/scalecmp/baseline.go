package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// baselineCounts are the counts of work that -baseline compares. They depend on the input only (-workers is 1), so a
// number above its baseline is more work by rivus or another input, never the machine.
var baselineCounts = []string{"summary_elems", "largest_summary_elems", "reanalyses", "passes", "adds_total", "adds_max_single_run",
	"value_candidates_examined", "capture_scan_elems"}

// Baseline is the file of -baseline: shape -> size (the value of the grown parameter) -> count -> number.
type Baseline struct {
	Schema int                                    `json:"schema"`
	Shapes map[string]map[string]map[string]int64 `json:"shapes"`
}

const baselineSchema = 1

// loadBaseline reads and checks the file: every size of every shape has every count of baselineCounts and no other.
func loadBaseline(path string) (*Baseline, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var base Baseline
	if err := decodeStrict(b, &base); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if base.Schema != baselineSchema {
		return nil, fmt.Errorf("%s: schema %d, want %d", path, base.Schema, baselineSchema)
	}
	for name, sizes := range base.Shapes {
		for n, counts := range sizes {
			if len(counts) != len(baselineCounts) {
				return nil, fmt.Errorf("%s: %s %s has %d counts, want %s", path, name, n, len(counts), strings.Join(baselineCounts, ", "))
			}
			for _, m := range baselineCounts {
				if _, ok := counts[m]; !ok {
					return nil, fmt.Errorf("%s: %s %s has no %s", path, name, n, m)
				}
			}
		}
	}
	return &base, nil
}

// compare adds to the report what is above the baseline (a failure) and what is below it (a note: the baseline can be
// lowered). A size that was measured and has no baseline is a failure, and so is a shape or size of the baseline that
// was not measured (all: the run measured every shape of the configuration): nothing is left out in silence.
func (base *Baseline) compare(rep *Report, all bool) (notes []string) {
	fail := func(format string, args ...any) {
		rep.OK = false
		rep.Failures = append(rep.Failures, fmt.Sprintf(format, args...))
	}
	measured := map[string]map[string]bool{}
	for _, s := range rep.Shapes {
		measured[s.Name] = map[string]bool{}
		for _, r := range s.Runs {
			n := strconv.Itoa(r.N)
			measured[s.Name][n] = true
			want, ok := base.Shapes[s.Name][n]
			if !ok {
				fail("%s %s=%d: not in the baseline", s.Name, s.Param, r.N)
				continue
			}
			for _, m := range baselineCounts {
				switch got, was := r.Work[m], want[m]; {
				case got > was:
					more := fmt.Sprintf("+%d", got-was)
					if was != 0 {
						more += fmt.Sprintf(", +%.1f%%", 100*float64(got-was)/float64(was))
					}
					fail("%s %s=%d: %s %d → %d (%s) is above the baseline", s.Name, s.Param, r.N, m, was, got, more)
				case got < was:
					notes = append(notes, fmt.Sprintf("%s %s=%d: %s %d → %d is below the baseline", s.Name, s.Param, r.N, m, was, got))
				}
			}
		}
	}
	if !all {
		return notes
	}
	var gone []string
	for name, sizes := range base.Shapes {
		for n := range sizes {
			if !measured[name][n] {
				gone = append(gone, name+" "+n)
			}
		}
	}
	sort.Strings(gone)
	for _, g := range gone {
		fail("%s: in the baseline and not measured", g)
	}
	return notes
}

// writeBaseline puts the counts of the report into the file. all: the report has every shape of the configuration, so
// the file is exactly the report; otherwise the shapes of the report replace their entries and the others stay. The
// same report gives the same bytes.
func writeBaseline(path string, rep *Report, all bool) error {
	base := &Baseline{Schema: baselineSchema, Shapes: map[string]map[string]map[string]int64{}}
	if !all {
		old, err := loadBaseline(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if old != nil && old.Shapes != nil {
			base = old
		}
	}
	for _, s := range rep.Shapes {
		sizes := map[string]map[string]int64{}
		for _, r := range s.Runs {
			counts := map[string]int64{}
			for _, m := range baselineCounts {
				counts[m] = r.Work[m]
			}
			sizes[strconv.Itoa(r.N)] = counts
		}
		base.Shapes[s.Name] = sizes
	}
	return os.WriteFile(path, base.encode(), 0o644)
}

// encode writes one line per size, so that a changed number is one line of the diff.
func (base *Baseline) encode() []byte {
	var w bytes.Buffer
	fmt.Fprintf(&w, "{\n  \"schema\": %d,\n  \"shapes\": {\n", base.Schema)
	names := make([]string, 0, len(base.Shapes))
	for n := range base.Shapes {
		names = append(names, n)
	}
	sort.Strings(names)
	for i, name := range names {
		fmt.Fprintf(&w, "    %q: {\n", name)
		var sizes []int
		for n := range base.Shapes[name] {
			v, _ := strconv.Atoi(n)
			sizes = append(sizes, v)
		}
		slices.Sort(sizes)
		for j, n := range sizes {
			counts, _ := json.Marshal(base.Shapes[name][strconv.Itoa(n)])
			fmt.Fprintf(&w, "      \"%d\": %s%s\n", n, counts, comma(j, len(sizes)))
		}
		fmt.Fprintf(&w, "    }%s\n", comma(i, len(names)))
	}
	w.WriteString("  }\n}\n")
	return w.Bytes()
}

func comma(i, n int) string {
	if i == n-1 {
		return ""
	}
	return ","
}

// writeRewriteHint says how to take the baseline again. It follows a comparison that found a count above or below it.
func writeRewriteHint(w io.Writer, config, baseline string) {
	fmt.Fprintf(w, "\nIf the change of the counts is meant, rewrite the baseline on a build of this commit, commit it with the change and say why a number went up (scripts/scalecmp/doc.go; Dart needs RIVUS_DART_EXTRACTOR of the same source):\n\n"+
		"    go build -o rivus ./cmd/rivus\n    go run ./scripts/scalecmp -rivus ./rivus -config %s -steps 2 -baseline %s -write-baseline\n", config, baseline)
}

// writeBaselineMarkdown writes the report of a comparison with a baseline: what failed, then the counts and clocks.
func writeBaselineMarkdown(w io.Writer, rep *Report, notes []string) {
	status := "ok"
	if !rep.OK {
		status = "FAILED"
	}
	fmt.Fprintf(w, "## scale, heavy shapes against the baseline: %s\n\n", status)
	for _, f := range rep.Failures {
		fmt.Fprintf(w, "- %s\n", f)
	}
	for _, n := range notes {
		fmt.Fprintf(w, "- note: %s\n", n)
	}
	if len(rep.Failures)+len(notes) > 0 {
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "The counts are compared with the baseline; the time and the memory are recorded only.")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "| shape | N | %s | wall_ms | peak memory (MiB) |\n", strings.Join(baselineCounts, " | "))
	fmt.Fprintf(w, "|---|--:|%s--:|--:|\n", strings.Repeat("--:|", len(baselineCounts)))
	for _, s := range rep.Shapes {
		for _, r := range s.Runs {
			fmt.Fprintf(w, "| %s | %d |", s.Name, r.N)
			for _, m := range baselineCounts {
				fmt.Fprintf(w, " %d |", r.Work[m])
			}
			fmt.Fprintf(w, " %d | %.1f |\n", r.WallMS, float64(r.PeakMemoryBytes)/(1<<20))
		}
	}
}
