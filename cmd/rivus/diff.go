package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/report"
)

const diffUsage = `usage: rivus diff OLD.json NEW.json

Compare two results of "rivus analyze": the findings that are gone and new (by sink), and the difference of the work.
`

func runDiff(args []string) error {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	sidesOf(fs).header = diffUsage
	prepareFlags(fs, args)
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 2 {
		return &usageError{fmt.Errorf("diff takes two arguments: the old and the new result of analyze")}
	}
	old, err := readResult(fs.Arg(0))
	if err != nil {
		return err
	}
	cur, err := readResult(fs.Arg(1))
	if err != nil {
		return err
	}
	return writeJSON(os.Stdout, report.Compare(old, cur))
}

// readResult reads the JSON that analyze wrote. A file that is something else, or that lacks a part that diff compares,
// is refused: read as an empty result, it would say that every finding is gone or that the work is 0.
func readResult(path string) (*report.Report, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	refuse := func(format string, a ...any) (*report.Report, error) {
		return nil, fmt.Errorf("%s: not a result of analyze: %s", path, fmt.Sprintf(format, a...))
	}
	var probe struct {
		SchemaVersion string `json:"schema_version"`
		Findings      *[]*struct {
			Source       placeProbe   `json:"source"`
			Sink         placeProbe   `json:"sink"`
			OtherSources []placeProbe `json:"other_sources"`
		} `json:"findings"`
		Stats *struct {
			AddsTotal    *int64 `json:"adds_total"`
			Reanalyses   *int64 `json:"reanalyses"`
			SummaryElems *int64 `json:"summary_elems"`
		} `json:"stats"`
		Summary *struct {
			Incomplete *bool `json:"incomplete"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return refuse("%v", err)
	}
	version, isResult := resultVersion(probe.SchemaVersion)
	newest, _ := resultVersion(report.SchemaVersion)
	switch {
	case !isResult:
		return refuse("its schema_version is %q, not rivus.result/N", probe.SchemaVersion)
	case version > newest:
		return refuse("its schema_version is %q, newer than the %s that this rivus reads", probe.SchemaVersion, report.SchemaVersion)
	case probe.Findings == nil:
		return refuse("it has no findings")
	case probe.Stats == nil || probe.Stats.AddsTotal == nil || probe.Stats.Reanalyses == nil || probe.Stats.SummaryElems == nil:
		return refuse("it has no stats.adds_total, stats.reanalyses and stats.summary_elems")
	case probe.Summary == nil || probe.Summary.Incomplete == nil:
		return refuse("it has no summary.incomplete")
	}
	for i, finding := range *probe.Findings {
		if finding == nil {
			return refuse("findings[%d] is null", i)
		}
		// the identity of a finding is made of its places: one that is not there would be read as the same empty place
		for _, place := range append([]placeProbe{finding.Source, finding.Sink}, finding.OtherSources...) {
			if place.Position == nil {
				return refuse("findings[%d] has a source or a sink without a position", i)
			}
		}
	}
	var r report.Report
	if err := json.Unmarshal(data, &r); err != nil {
		return refuse("%v", err)
	}
	for i, finding := range r.Findings {
		if finding.Source.Symbol == "" || finding.Sink.Symbol == "" {
			return refuse("findings[%d] has no source or no sink", i)
		}
	}
	return &r, nil
}

// placeProbe looks whether a source or a sink says where it is.
type placeProbe struct {
	Position *struct{} `json:"position"`
}

// resultVersion is the N of "rivus.result/N".
func resultVersion(schema string) (uint64, bool) {
	n, found := strings.CutPrefix(schema, "rivus.result/")
	v, err := strconv.ParseUint(n, 10, 32)
	return v, found && err == nil
}
