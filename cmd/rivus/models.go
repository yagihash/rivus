package main

import (
	"flag"
	"fmt"
	"os"
	"slices"

	"github.com/yagihash/rivus/internal/model/builtin"

	"github.com/yagihash/rivus/internal/lastguard"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

// coverageCmd is "rivus models coverage".
type coverageCmd struct {
	o    analyzeOpts
	db   *string
	top  *int
	yaml *bool
	// stale: answer from a -db file that is old
	stale *bool
}

func coverageFlags(fs *flag.FlagSet) *coverageCmd {
	c := &coverageCmd{o: newAnalyzeOpts()}
	c.o.register(fs)
	c.db = fs.String("db", "", "use the findings of a database file (written by `index -flow` or `analyze -db`) instead of analysing the source")
	c.top = fs.Int("top", 0, "only the first n symbols (0: all)")
	c.yaml = fs.Bool("yaml", false, "write a model file to fill in instead of JSON")
	c.stale = registerStale(fs)
	usual(fs, "db", "top", "yaml")
	kind(fs, "file", "db")
	return c
}

func runModelsCoverage(args []string) error {
	fs := newFlagSet("models coverage", flag.ExitOnError)
	c := coverageFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	pats := c.o.takeArgs(fs, args)
	o, db, top, yaml := &c.o, c.db, c.top, c.yaml
	defer o.guardRun()()
	if *c.stale && *db == "" {
		return fmt.Errorf("models coverage -stale is for -db")
	}

	var rep *report.Report
	var staleReasons []string
	var err error
	if *db != "" {
		rep, err = reportFromDB(*db)
		if err == nil {
			staleReasons, err = checkDBFresh(fs, o, *db, *c.stale)
		}
	} else {
		o.flowStops = true
		rep, err = o.analyze(pats)
	}
	if err != nil {
		return err
	}
	forms, err := c.stubForms(rep)
	if err != nil {
		return err
	}
	cov := rep.Coverage(forms)
	if len(staleReasons) > 0 {
		cov.Stale, cov.StaleReasons = true, staleReasons
	}
	// the coverage of an analysis that did not finish is a part of the coverage: the code of the run says so
	var inc error
	if *db == "" {
		inc = incomplete(rep)
	}
	if *yaml {
		if _, err := fmt.Fprint(lastguard.Output(os.Stdout), cov.YAML(*top)); err != nil {
			return err
		}
		return inc
	}
	cov.Truncate(*top)
	guardStage(o.memStop, "report: write")
	if err := writeJSON(lastguard.Output(os.Stdout), cov); err != nil {
		return err
	}
	return inc
}

// stubForms says how each stub is written, by the model rows of the shipped files, the packs that the run
// loaded and the user's files. A saved index does not say which flags and packs made it, so for one the flags of this
// command decide, and every shipped pack that they do not leave out counts: the index has calls of its libraries.
func (c *coverageCmd) stubForms(rep *report.Report) (report.StubForms, error) {
	var inUse []string
	switch {
	case *c.db != "":
		if _, err := c.o.loadRules(); err != nil {
			return nil, err
		}
		all, err := loadShippedPacks(builtin.All)
		if err != nil {
			return nil, err
		}
		if c.o.noBuiltin { // no pack comes by itself: those that the flags name
			sel, err := c.o.selectPacks(nil, nil)
			if err != nil {
				return nil, err
			}
			for _, rs := range sel.Sets {
				inUse = append(inUse, rs.Pack.Ref())
			}
			break
		}
		for _, p := range all {
			if !slices.ContainsFunc(c.o.rulesExclude, p.Named) {
				inUse = append(inUse, p.Ref())
			}
		}
	case rep.Summary.Packs != nil:
		for _, p := range rep.Summary.Packs.Loaded {
			inUse = append(inUse, p.Pack)
		}
	}
	excluded, err := excludedPacks(builtin.All, c.o.rulesExclude)
	if err != nil {
		return nil, err
	}
	l := layerer{noBuiltin: c.o.noBuiltin, noBuiltinSS: c.o.noBuiltinSS, excluded: excluded}
	l.mismatched = c.o.mismatched()
	return l.stubForms(c.o.userFiles, inUse)
}

// versionsCmd is "rivus models versions": the `checked` records of the models.
type versionsCmd struct{ c common }

func versionsFlags(fs *flag.FlagSet) *versionsCmd {
	v := &versionsCmd{c: newCommon()}
	fs.Var(&v.c.rules, "rules", "additional model or rule file (repeatable)")
	fs.BoolVar(&v.c.noBuiltin, "no-builtin-rules", false, "do not load the built-in rules, nor the packs that are loaded because the program uses their library; a pack named with `-rules builtin:NAME` is still loaded")
	usual(fs, "rules", "no-builtin-rules")
	kind(fs, "file", "rules")
	return v
}

func runModelsVersions(args []string) error {
	fs := newFlagSet("models versions", flag.ExitOnError)
	v := versionsFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	sayIgnoredArgs(fs)
	v.c.noProject = true
	v.c.allPacks = true
	rules, err := v.c.loadRules()
	if err != nil {
		return err
	}
	list := append([]model.Verified{}, rules.Verified...)
	for i := range list {
		list[i].Source = rules.Written(list[i].Source)
	}
	return writeJSON(os.Stdout, struct {
		VerifiedVersions []model.Verified `json:"verified_versions"`
	}{list})
}
