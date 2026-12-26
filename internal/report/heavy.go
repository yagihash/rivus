package report

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/taint"
)

// The kinds of HeavyRow.
const (
	heavyFunction = "function"
	heavyPackage  = "package"
	heavyCycle    = "cycle"
)

// heavyCycleTop is how many functions of a cycle its row lists.
const heavyCycleTop = 10

// HeavyRow is one line of "rivus models heavy": a function, a dependency package (the sum of its functions), or a large
// cycle of functions that call each other (the sum too; taint.Cycle says which are large), and what it cost.
type HeavyRow struct {
	Kind string `json:"kind"`
	// Symbol is the function; absent for a package and a cycle.
	Symbol string `json:"symbol,omitempty"`
	// Package is the package; for a cycle, the one with the most of its functions.
	Package string `json:"package"`
	// Dependency: of a dependency (a cycle: every one of its functions is).
	Dependency bool `json:"dependency"`
	// Adds is the work (as stats.adds_total counts it), which the list is ordered by. TimeMilli is a clock, for reference.
	Adds      int64 `json:"adds"`
	TimeMilli int64 `json:"time_ms"`
	// HasModel: a model has a sanitizer or propagator row for the function (for a package: for one of its functions that was analysed or that a row names; for a cycle: for one of its functions).
	HasModel bool `json:"has_model"`
	// Cut: a limit stopped the function (for a package or a cycle: one of its functions), so Adds is only up to the stop. Limit says which (functions only).
	Cut   bool   `json:"cut"`
	Limit string `json:"limit,omitempty"`
	// The rest is for a cycle only: the number of its functions; its packages, the one with the most functions first (up to
	// taint.SCCPackagesListed of the PackagesCount); and the rows of its functions with the most work (up to heavyCycleTop),
	// which are the ones to write model rows for.
	Functions     int                `json:"functions,omitempty"`
	Packages      []taint.SCCPackage `json:"packages,omitempty"`
	PackagesCount int                `json:"packages_count,omitempty"`
	Top           []*HeavyRow        `json:"top,omitempty"`

	first string // the first function of a cycle by name, which orders cycles that are otherwise equal
}

// Coarse says that the result was made with coarse settings, and with which.
type Coarse struct {
	// Settings are the values of the flags of the coarse settings that the run used, by flag name.
	Settings map[string]string `json:"settings"`
	// HeavyTotal is how many rows there are before -top cut the list.
	HeavyTotal int `json:"heavy_total"`
}

// HeavyCosts collects the costs of the functions over the analyses of one run: an analysis that is run again without the
// bodies of the functions that a limit stopped no longer has them, and they are the ones that must be listed.
type HeavyCosts struct {
	funcs map[string]*taint.FuncCost
	cuts  map[string]string // the function that was stopped, and by which limit (the first)
	// cycles are the large cycles; inCycle the functions of those of earlier analyses
	cycles  []taint.Cycle
	inCycle map[string]bool
}

// Add takes the costs and the large cycles of one analysis and the functions that a limit stopped in it. A function that
// more than one analysis had keeps the larger numbers. A later analysis only lacks bodies that an earlier one had, so a
// cycle of it that shares a function with an earlier cycle is what is left of that one, and is not listed again.
func (h *HeavyCosts) Add(costs []taint.FuncCost, cycles []taint.Cycle, cuts []CutFunction) {
	if h.funcs == nil {
		h.funcs, h.cuts, h.inCycle = map[string]*taint.FuncCost{}, map[string]string{}, map[string]bool{}
	}
	for _, c := range cycles {
		if !slices.ContainsFunc(c.Funcs, func(id string) bool { return h.inCycle[id] }) {
			h.cycles = append(h.cycles, c)
		}
	}
	for _, c := range cycles {
		for _, id := range c.Funcs {
			h.inCycle[id] = true
		}
	}
	// two functions of one analysis with one name are one row: their sum
	sum := map[string]taint.FuncCost{}
	for _, c := range costs {
		s := sum[c.Func]
		sum[c.Func] = taint.FuncCost{Func: c.Func, Dep: s.Dep || c.Dep, Adds: s.Adds + c.Adds, Spent: s.Spent + c.Spent}
	}
	for id, c := range sum {
		old := h.funcs[id]
		if old == nil {
			h.funcs[id] = &c
			continue
		}
		old.Adds, old.Spent = max(old.Adds, c.Adds), max(old.Spent, c.Spent)
	}
	for _, c := range cuts {
		if _, ok := h.cuts[c.Func]; !ok {
			h.cuts[c.Func] = c.Limit
		}
	}
}

// Costed is what the functions cost, and the large cycles they are in, in each analysis of one run. It keeps names and not the rules: a Report that held
// the rules would make rivus's analysis of itself much more work.
type Costed struct {
	analyses []costedAnalysis // the earliest first
}

type costedAnalysis struct {
	costs  []taint.FuncCost
	cycles []taint.Cycle
	cuts   []CutFunction
	// modelled are the names that a model has a sanitizer or propagator row for.
	modelled []string
}

// CostedOf is what the functions cost in the analysis that made res (taint.Options.FuncCosts) with rules.
func CostedOf(res *taint.Result, rules *model.Rules) *Costed {
	a := costedAnalysis{costs: res.FuncCosts, cycles: res.Cycles, cuts: CutFunctionsOf(res.Uncertainties)}
	for _, s := range rules.Symbols() {
		if rules.HasModel(s) {
			a.modelled = append(a.modelled, s)
		}
	}
	return &Costed{analyses: []costedAnalysis{a}}
}

// Keep puts the analyses that ran before those of c in front of them (nil: none).
func (c *Costed) Keep(earlier *Costed) {
	if earlier != nil {
		c.analyses = append(slices.Clip(earlier.analyses), c.analyses...)
	}
}

// Rows is HeavyCosts.Rows of all the analyses. nil has none: no analysis ran (-stop-memory).
func (c *Costed) Rows() []*HeavyRow {
	if c == nil {
		return nil
	}
	var h HeavyCosts
	modelled := map[string]bool{}
	for _, a := range c.analyses {
		h.Add(a.costs, a.cycles, a.cuts)
		for _, name := range a.modelled {
			modelled[name] = true
		}
	}
	return h.Rows(slices.Collect(maps.Keys(modelled)), func(name string) bool { return modelled[name] })
}

// Rows are the functions that cost anything or were stopped, the dependency packages they are in and the large cycles, the
// most work first (equal work: packages, functions, cycles, then the name). symbols are the names that the rules mention, and hasModel says whether a
// model has a row for one.
func (h *HeavyCosts) Rows(symbols []string, hasModel func(string) bool) []*HeavyRow {
	// the row of a generic function of Go is kept under the name without type arguments, the function is an instance
	has := func(id string) bool { return hasModel(id) || hasModel(model.StripTypeArgs(id)) }
	modelled := map[string]bool{} // packages
	for _, s := range symbols {
		if hasModel(s) {
			modelled[taint.UnitOf(s)] = true
		}
	}
	var rows []*HeavyRow
	pkgs := map[string]*HeavyRow{}
	spent := map[string]time.Duration{}
	funcRows := map[string]*HeavyRow{}
	for id, c := range h.funcs {
		limit, cut := h.cuts[id]
		if c.Adds == 0 && !cut {
			continue
		}
		unit := taint.UnitOf(id)
		row := &HeavyRow{Kind: heavyFunction, Symbol: id, Package: unit, Dependency: c.Dep, Adds: c.Adds,
			TimeMilli: c.Spent.Milliseconds(), HasModel: has(id), Cut: cut, Limit: limit}
		rows = append(rows, row)
		funcRows[id] = row
		if row.HasModel {
			modelled[unit] = true
		}
		if !c.Dep {
			continue
		}
		p := pkgs[unit]
		if p == nil {
			p = &HeavyRow{Kind: heavyPackage, Package: unit, Dependency: true}
			pkgs[unit] = p
		}
		p.Adds += c.Adds
		spent[unit] += c.Spent
		p.Cut = p.Cut || cut
	}
	for unit, p := range pkgs {
		p.TimeMilli, p.HasModel = spent[unit].Milliseconds(), modelled[unit]
		rows = append(rows, p)
	}
	for _, c := range h.cycles {
		rows = append(rows, h.cycleRow(c, funcRows, has))
	}
	slices.SortFunc(rows, compareHeavyRows)
	return rows
}

// compareHeavyRows orders the list.
func compareHeavyRows(a, b *HeavyRow) int {
	// "package" sorts after "function" and "function" after "cycle", so the kinds are compared the other way round
	return cmp.Or(cmp.Compare(b.Adds, a.Adds), cmp.Compare(b.Kind, a.Kind), cmp.Compare(a.Package, b.Package),
		cmp.Compare(a.Symbol, b.Symbol), cmp.Compare(a.first, b.first))
}

// cycleRow is the row of one cycle, from the costs of its functions.
func (h *HeavyCosts) cycleRow(c taint.Cycle, funcRows map[string]*HeavyRow, has func(string) bool) *HeavyRow {
	pkgs := taint.SCCPackages(c.Funcs)
	row := &HeavyRow{Kind: heavyCycle, Package: pkgs[0].Package, Dependency: c.Deps == len(c.Funcs), Functions: len(c.Funcs),
		Packages: pkgs[:min(len(pkgs), taint.SCCPackagesListed)], PackagesCount: len(pkgs)}
	// functions of one name have one cost (Add)
	ids := slices.Clone(c.Funcs)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	row.first = ids[0]
	var spent time.Duration
	for _, id := range ids {
		if f := h.funcs[id]; f != nil {
			row.Adds += f.Adds
			spent += f.Spent
		}
		_, cut := h.cuts[id]
		row.Cut = row.Cut || cut
		row.HasModel = row.HasModel || has(id)
		if r := funcRows[id]; r != nil {
			row.Top = append(row.Top, r)
		}
	}
	row.TimeMilli = spent.Milliseconds()
	slices.SortFunc(row.Top, compareHeavyRows)
	row.Top = row.Top[:min(len(row.Top), heavyCycleTop)]
	return row
}
