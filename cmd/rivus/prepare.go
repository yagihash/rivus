package main

import (
	"fmt"
	"os"
	"time"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/valuecalls"
)

// prepared is what the stages before the analysis (extract and load) make for it.
type prepared struct {
	l         *loaded
	replaced  []report.BodyReplacedPackage
	packages  []string
	sites     *sites.Result
	unmatched []report.UnmatchedRule
	bodies    map[string]string
	graph     *sg.Program
}

// beforeAnalysis runs prepare. With -stop-memory it is run so that the run can end at the limit while a step of it is
// still going on (memwait.go). A batch waits for the step: the process goes on to the next job, which must not run beside
// what is left of this one (the jobs share the loaded packages, and the memory).
func (o *analyzeOpts) beforeAnalysis(stop *memoryStop, patterns []string, rules *model.Rules, phase func(string)) (*prepared, error) {
	if stop == nil || o.session != nil {
		return o.prepare(stop, patterns, rules, phase)
	}
	// prepare writes to its options: it has a copy, which nothing reads when the run ends without it
	work := *o
	var out *prepared
	err := stop.await(func() (err error) {
		out, err = work.prepare(stop, patterns, rules, phase)
		return err
	})
	// phase writes the memory of each phase into the options of the run, not into the copy
	work.memPhases = o.memPhases
	*o = work
	return out, err
}

// prepare reads the code into the IR and makes the graph of it.
func (o *analyzeOpts) prepare(stop *memoryStop, patterns []string, rules *model.Rules, phase func(string)) (*prepared, error) {
	goir.ResetCallgraphTime()
	stop.stall(stageExtract)
	l, err := o.read(patterns, rules, phase)
	// the places at which -stop-memory ends the run before the analysis (memstage.go); it is also why a read fails
	stop.checkpoint()
	if err != nil {
		return nil, err
	}
	if o.verbose {
		if d := goir.CallgraphTime(); d > 0 {
			fmt.Fprintf(os.Stderr, "rivus: ir: callgraph %v (included in the ir phase above)\n", d.Round(time.Millisecond))
		}
	}
	// what the rule files declare is not read: the functions go before the sites and the graph see them, and the
	// packages that are listed as analysed
	stop.enter(stageLoad)
	stop.stall(stageLoad)
	stop.checkpoint()
	src := l.source()
	replaced := dropReplacedBodies(src, rules, os.Stderr)
	dropped := dropFunctions(src, o.dropFuncs)
	if len(replaced) > 0 || dropped > 0 {
		// what only the code that was left out reached is left out too: it is what the extractor that is told not to
		// read the package makes (the instances of generic functions and the wrappers that the code made, the packages
		// that only it imports). Nothing the project reaches is lost
		ir.PruneDepsOf(src)
	}
	// the functions are final here: the readers get them from the source
	// The graph drops the IR as it is built: what was analysed is listed first.
	packages := l.packages(src)
	noteNotBuiltin(os.Stderr, src, rules)
	// The sites read the IR, and the graph drops it as it is built.
	canonicalizeRules(rules, src)
	expandSubtypes(rules, src)
	phase("prep")
	stop.checkpoint()
	// Enumerate resolves the calls of function values first; done here, it is its own phase (the second call does nothing)
	valuecalls.Resolve(src)
	phase("valuecalls")
	stop.checkpoint()
	st := sites.Enumerate(src, l.texts, rules)
	phase("sites")
	stop.checkpoint()
	unmatched := unmatchedRules(src, rules.Sets, o.userRuleSet)
	noteUnmatchedRules(os.Stderr, unmatched)
	var bodies map[string]string
	if o.afterRead != nil {
		bodies = bodyHashes(l, src)
	}
	graph, err := sg.BuildConsumingContext(stop.context(), src)
	stop.checkpoint()
	if err != nil {
		return nil, err
	}
	phase("graph")
	stop.checkpoint()
	if o.verbose {
		noteSpill(os.Stderr, l.disk)
		for _, d := range l.moreDisks {
			noteSpill(os.Stderr, d)
		}
	}
	return &prepared{l: l, replaced: replaced, packages: packages, sites: st, unmatched: unmatched, bodies: bodies, graph: graph}, nil
}
