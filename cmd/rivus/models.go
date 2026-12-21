package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

// coverageCmd is "rivus models coverage".
type coverageCmd struct {
	o    analyzeOpts
	db   *string
	top  *int
	yaml *bool
}

func coverageFlags(fs *flag.FlagSet) *coverageCmd {
	c := &coverageCmd{}
	c.o.register(fs)
	c.db = fs.String("db", "", "use the findings of a database file (written by `index -flow` or `analyze -db`) instead of analysing the source")
	c.top = fs.Int("top", 0, "only the first n symbols (0: all)")
	c.yaml = fs.Bool("yaml", false, "write a rule file to fill in instead of JSON")
	usual(fs, "db", "top", "yaml")
	kind(fs, "file", "db")
	return c
}

func runModelsCoverage(args []string) error {
	fs := flag.NewFlagSet("models coverage", flag.ExitOnError)
	c := coverageFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	o, db, top, yaml := &c.o, c.db, c.top, c.yaml

	var rep *report.Report
	var err error
	if *db != "" {
		rep, err = reportFromDB(*db)
	} else {
		rep, err = o.analyze(fs.Args())
	}
	if err != nil {
		return err
	}
	cov := rep.Coverage()
	// the coverage of an analysis that did not finish is a part of the coverage: the code of the run says so
	var inc error
	if *db == "" {
		inc = incomplete(rep)
	}
	if *yaml {
		if _, err := fmt.Fprint(os.Stdout, cov.YAML(*top)); err != nil {
			return err
		}
		return inc
	}
	if *top > 0 && len(cov.Symbols) > *top {
		cov.Symbols = cov.Symbols[:*top]
	}
	if err := writeJSON(os.Stdout, cov); err != nil {
		return err
	}
	return inc
}

// versionsCmd is "rivus models versions": the verified_versions records of the models.
type versionsCmd struct{ c common }

func versionsFlags(fs *flag.FlagSet) *versionsCmd {
	v := &versionsCmd{}
	fs.Var(&v.c.rules, "rules", "additional rule file (repeatable)")
	fs.BoolVar(&v.c.noBuiltin, "no-builtin-rules", false, "do not load the built-in rules, nor the packs that are loaded because the program uses their library; a pack named with `-rules builtin:NAME` is still loaded")
	usual(fs, "rules", "no-builtin-rules")
	kind(fs, "file", "rules")
	return v
}

func runModelsVersions(args []string) error {
	fs := flag.NewFlagSet("models versions", flag.ExitOnError)
	v := versionsFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	v.c.noProject = true
	v.c.allPacks = true
	rules, err := v.c.loadRules()
	if err != nil {
		return err
	}
	list := rules.Verified
	if list == nil {
		list = []model.Verified{}
	}
	return writeJSON(os.Stdout, struct {
		VerifiedVersions []model.Verified `json:"verified_versions"`
	}{list})
}
