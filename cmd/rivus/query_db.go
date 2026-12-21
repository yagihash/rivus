package main

import (
	"fmt"
	"sort"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sites"
)

// exitNoFlowLayer is the exit code of a question about flows that was put to a graph file written without the flow layer. It
// is none of the others in use (0, 1, 2, 3, 4, 10 and 11 of "skill check", 130), so that a caller can tell "this file cannot
// answer" from "the answer is no finding".
const exitNoFlowLayer = 5

// noFlowLayerError says that a graph file has the structure layer only: it cannot answer a question about flows, and "no
// finding" would be a wrong answer.
type noFlowLayerError struct{ path string }

func (e *noFlowLayerError) Error() string {
	return "this db has no flow layer: it was written with the structure layer only. Write it again with: rivus index -flow -db " + e.path
}

// reportFromDB makes the report that a query needs out of the taint layer of a graph file: the findings and the uncertainties,
// the state of the run (whether it finished, the revision, the stats) and the sites. It holds what the answer of "query" is
// made of, and nothing else of a report.
func reportFromDB(path string) (*report.Report, error) {
	d, err := graphdb.Open(path)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	if !d.HasFlowLayer() {
		return nil, &noFlowLayerError{path: path}
	}
	// the flow layer is marked when the file is written and the findings after the analysis: a run that stopped between has the one only
	if !d.HasFindings() {
		return nil, fmt.Errorf("%s holds no findings: write it with `rivus index -flow` or `rivus analyze -db`", path)
	}
	fs, err := d.ReadFindings()
	if err != nil {
		return nil, err
	}
	refs, err := d.SiteRefs()
	if err != nil {
		return nil, err
	}
	// the packages that were analysed are the units of the functions that have a body in the file: a bookmark of a function that is gone
	// from one of them is not_found, and one of a unit with no function there was not looked at
	syms, err := d.AllSymbols()
	if err != nil {
		return nil, err
	}
	units := map[string]bool{}
	for _, y := range syms {
		if u := report.UnitOf(y.FID); y.HasBody && u != "" {
			units[u] = true
		}
	}
	rep := &report.Report{SchemaVersion: report.SchemaVersion, Target: fs.Run.Target, Findings: fs.Findings, Uncertainties: fs.Uncertainties, Stats: fs.Run.Stats}
	for u := range units {
		rep.Packages = append(rep.Packages, u)
	}
	sort.Strings(rep.Packages)
	rep.Summary.Incomplete, rep.Summary.IncompleteReasons = fs.Run.Incomplete, fs.Run.IncompleteReasons
	for _, r := range refs {
		rep.Sites = append(rep.Sites, &sites.Site{ID: r.ID, Role: r.Role, Func: r.Func, Symbol: r.Symbol, Position: r.Position, Snippet: r.Snippet, Fingerprint: r.Fingerprint})
	}
	return rep, nil
}

// sinkRuleCategoriesInDB is the categories of the sink rules that the saved db was written with for a symbol.
func sinkRuleCategoriesInDB(path, symbol string) ([]string, error) {
	d, err := graphdb.Open(path)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	return d.SinkRuleCategories(symbol)
}
