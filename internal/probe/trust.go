package probe

// A target that a limit cut is compared once more, in a process of its own, trusting the rows of what it calls: where a
// row stands for a function outside the packages of the targets, its body is not read, as in analyze. A flow that such a row leaves out cannot be seen in the caller, so what this finds is
// a section of its own (FuncReport.Trusted), which names those rows and says what the comparison of each row itself
// found. A flow that is found and that the row of the caller does not say ("not in the row") stands as any other,
// unless a trusted row says more than its body does.

import (
	"context"
	"maps"
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// Trust is what a comparison that trusts the rows of callees rests on.
type Trust struct {
	// Rows are the rows that stood for a body among what the function reaches, in the order of their symbols.
	Rows []TrustedRow
}

// TrustedRow is a row that was trusted, with what the comparison of the row itself found. Each fills it in.
type TrustedRow struct {
	Symbol string
	// Result is the worst of the verdicts of the row: NotInRow, then NotInBody, CannotConfirm and Match.
	Result Verdict
	// Flows are the flows that the row leaves out, or says and the body does not have, by Result.
	Flows []string `json:",omitempty"`
	// Trusting says that the row was itself compared trusting the rows of its callees.
	Trusting bool `json:",omitempty"`
}

// stripRowed takes out of the program the functions outside the packages of the targets that a row stands for, so that
// their bodies are not read: a call of one is a call of a function without a body, as of a declared package in analyze.
// The rest of what is outside is read as before. One stays where a call can reach it without its row: an implementation
// of a method of an interface, and a method that fmt or the like calls. The wrapper of a method value or a method
// expression stays too: it is not the body, and its call of the method is where the row applies. It returns the names of
// those taken out.
func stripRowed(src ir.Source, rules *model.Rules, targets []target) map[ir.FuncID]string {
	probed := map[string]bool{}
	for _, t := range targets {
		probed[t.pkg] = true
	}
	read := map[ir.FuncID]bool{}
	ir.Walk(src, func(_ ir.Ref, f *ir.Func) {
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				c := in.Callee
				if c == nil {
					continue
				}
				for _, id := range c.Implicit {
					read[id] = true
				}
				if c.Kind == ir.CalleeDynamic {
					for _, id := range c.Candidates {
						read[id] = true
					}
				}
			}
		}
	})
	stripped := map[ir.FuncID]string{}
	var drop []ir.Ref
	ir.Walk(src, func(ref ir.Ref, f *ir.Func) {
		name := model.FuncRowName(string(f.ID), f.Symbol)
		// a row that `read_anyway` keeps is read besides its body (taint.state.readsBody)
		if probed[model.UnitOf(name)] || read[f.ID] || ir.IsMethodWrapper(f.ID) || !rules.HasModel(name) || rules.KeepsBody(name) {
			return
		}
		stripped[f.ID] = name
		drop = append(drop, ref)
	})
	for _, ref := range drop {
		src.Drop(ref)
	}
	return stripped
}

// trustedBy are the rows that stand for a body among what fn reaches. The initializer of its package is left out: what
// it calls is not what the function does.
func trustedBy(graph *sg.Program, fn *sg.Func, stripped map[ir.FuncID]string) []TrustedRow {
	names := map[string]bool{}
	for f := range graph.Reach(fn) {
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				ids := []ir.FuncID{in.StaticID}
				if in.Callee != nil {
					for _, v := range in.Callee.ValueCands {
						ids = append(ids, v.ID)
					}
				}
				for _, id := range ids {
					if name, ok := stripped[id]; ok {
						names[name] = true
					}
				}
			}
		}
	}
	var out []TrustedRow
	for _, n := range slices.Sorted(maps.Keys(names)) {
		out = append(out, TrustedRow{Symbol: n})
	}
	return out
}

// resultOf is what the comparison of the row of one function found; f is nil where it was not compared.
func resultOf(symbol string, f *FuncReport) TrustedRow {
	out := TrustedRow{Symbol: symbol, Result: CannotConfirm}
	if f == nil || f.Cut || f.Why != "" {
		return out
	}
	out.Trusting = f.Trusted != nil
	flows := map[Verdict][]string{}
	for _, e := range f.Entries {
		if e.To == "" {
			flows[e.Verdict] = append(flows[e.Verdict], e.From)
			continue
		}
		flows[e.Verdict] = append(flows[e.Verdict], e.From+" -> "+e.To)
	}
	switch {
	case len(flows[NotInRow]) > 0:
		out.Result, out.Flows = NotInRow, flows[NotInRow]
	case len(flows[NotInBody]) > 0:
		out.Result, out.Flows = NotInBody, flows[NotInBody]
	case len(flows[CannotConfirm]) > 0:
	// a row of which only flows of numbers are left was not compared
	case len(flows[Match]) > 0 || len(flows[NumberArg]) == 0:
		out.Result = Match
	}
	return out
}

// trusted compares the rows that were trusted, each symbol once, as Each compares any row.
type trusted struct {
	// of is what each probes with: the rows that the analysis is given, and no others.
	of      Config
	lim     Limits
	command []string
	found   map[string]TrustedRow
}

// fill puts into the trusted rows of r what the comparison of each found.
func (t *trusted) fill(ctx context.Context, r *Report) error {
	todo := map[string][]string{}
	for _, f := range r.Funcs {
		if f.Trusted == nil {
			continue
		}
		for _, row := range f.Trusted.Rows {
			if _, ok := t.found[row.Symbol]; !ok {
				t.found[row.Symbol] = resultOf(row.Symbol, nil)
				todo[model.UnitOf(row.Symbol)] = append(todo[model.UnitOf(row.Symbol)], row.Symbol)
			}
		}
	}
	for _, pkg := range slices.Sorted(maps.Keys(todo)) {
		// a built-in of the language (`(error).Error`) is of no package and has no body
		if pkg == "" {
			continue
		}
		one := t.of
		one.Unrowed, one.Rows = pkg, slices.Compact(slices.Sorted(slices.Values(todo[pkg])))
		p := probePackage(ctx, one, t.lim, t.command)
		if err := ctx.Err(); err != nil {
			return err
		}
		if p.Report == nil {
			continue
		}
		for i, f := range p.Report.Funcs {
			t.found[f.Symbol] = resultOf(f.Symbol, &p.Report.Funcs[i])
		}
	}
	for _, f := range r.Funcs {
		if f.Trusted != nil {
			for i, row := range f.Trusted.Rows {
				f.Trusted.Rows[i] = t.found[row.Symbol]
			}
		}
	}
	return nil
}

// probePackage probes the rows of one package: it reads the bodies, and then compares what was cut trusting the rows of
// the callees, in a process with limits of its own.
func probePackage(ctx context.Context, cfg Config, lim Limits, command []string) PackageReport {
	r := PackageReport{Package: cfg.Unrowed, Symbols: cfg.Rows}
	j := job{Config: cfg, Memory: lim.Memory, Time: lim.Package, Shipped: cfg.shipped}
	r.Outcome, r.Report, r.Err = child(ctx, j, command)
	var cut []string
	switch r.Outcome {
	case OutOfTime, OutOfMemory:
		cut = r.Symbols
	case Done:
		for _, f := range r.Report.Funcs {
			if f.Cut && !f.NoRow {
				cut = append(cut, f.Symbol)
			}
		}
	}
	if len(cut) == 0 || ctx.Err() != nil {
		return r
	}
	j.TrustRows, j.Config.Rows = true, cut
	outcome, second, failure := child(ctx, j, command)
	if outcome != Done {
		r.TrustFailed = &Unfinished{Outcome: outcome, Err: failure}
		return r
	}
	if r.Report == nil {
		r.CutFirst, r.Outcome, r.Report = r.Outcome, Done, second
		return r
	}
	for i, f := range r.Report.Funcs {
		at := slices.IndexFunc(second.Funcs, func(s FuncReport) bool { return s.Symbol == f.Symbol && s.Trusted != nil })
		if f.Cut && at >= 0 {
			r.Report.Funcs[i] = second.Funcs[at]
		}
	}
	return r
}
