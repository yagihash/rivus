package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus/internal/lastguard"
	"github.com/yagihash/rivus/internal/report"
)

// heavyCmd is "rivus models heavy".
type heavyCmd struct {
	o   analyzeOpts
	top *int
}

func heavyFlags(fs *flag.FlagSet) *heavyCmd {
	c := &heavyCmd{o: newAnalyzeOpts()}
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
	o.funcCosts = true
	rep, err := o.analyze(pats)
	if err != nil {
		return err
	}
	rep.Sites = nil
	rows := rep.Costed.Rows()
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
