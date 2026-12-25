package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus/internal/lastguard"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// heavyCmd is "rivus models heavy".
type heavyCmd struct {
	o   analyzeOpts
	top *int
}

func heavyFlags(fs *flag.FlagSet) *heavyCmd {
	c := &heavyCmd{}
	c.o.register(fs)
	c.top = fs.Int("top", 30, "list only the n rows with the most work (0: all)")
	usual(fs, "top")
	sidesOf(fs).header = "Usage of " + fs.Name() + ":\n" + coarseUsage()
	return c
}

// runModelsHeavy analyses with the coarse settings and writes the report of analyze with the list of what cost the most.
func runModelsHeavy(args []string) error {
	fs := flag.NewFlagSet("models heavy", flag.ExitOnError)
	c := heavyFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	pats := c.o.takeArgs(fs, args)
	o := &c.o
	used, err := applyCoarse(fs, o)
	if err != nil {
		return err
	}
	defer o.guardRun()()
	if *c.top < 0 {
		return fmt.Errorf("-top %d: it is a number of rows, or 0 for all", *c.top)
	}
	o.heavy = &heavyRun{}
	rep, err := o.analyze(pats)
	if err != nil {
		return err
	}
	rep.Sites = nil
	rows := o.heavy.rows()
	rep.Summary.Coarse = &report.Coarse{Settings: used, HeavyTotal: len(rows)}
	if *c.top > 0 && len(rows) > *c.top {
		rows = rows[:*c.top]
	}
	rep.Heavy = rows
	guardStage(o.memStop, "report: write")
	if err := o.writeResult(lastguard.Output(os.Stdout), rep); err != nil {
		return err
	}
	return incomplete(rep)
}

// heavyRun is what "models heavy" keeps of the analyses of its run (analyzeOpts.heavy).
type heavyRun struct {
	costs report.HeavyCosts
	rules *model.Rules // of the last analysis that ran
}

func (h *heavyRun) add(res *taint.Result, rules *model.Rules) {
	h.costs.Add(res.FuncCosts, res.Cycles, report.CutFunctionsOf(res.Uncertainties))
	h.rules = rules
}

func (h *heavyRun) rows() []*report.HeavyRow {
	if h.rules == nil { // no analysis ran (-stop-memory)
		return nil
	}
	return h.costs.Rows(h.rules.Symbols(), h.rules.HasModel)
}
