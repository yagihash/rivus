package taint

// Measurement only (never merged): how large is the set of functions that a run narrowed to some sinks would have to
// analyse, and does the narrowed run find the same.
//
// RIVUS_SCOPE=<category|category+category>  narrow the run to the sinks of these categories
// RIVUS_SCOPE_MODE=up|down|closed           which set is analysed (closed by default)
// RIVUS_SCOPE_STATS=1                       print the sizes of the sets for each category (the run stays whole)

import (
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

type scopeSets struct {
	sinks, up, down, closed map[*sg.Func]bool
	globals                 int
}

func (e *Engine) scopeOf(cats []string, callees func(*sg.Instr) []*sg.Func) scopeSets {
	fns := e.prog.Funcs
	succ := map[*sg.Func][]*sg.Func{}
	callers := map[*sg.Func][]*sg.Func{}
	mentions := map[*sg.Func][]*sg.Value{}
	mentionedBy := map[*sg.Value][]*sg.Func{}
	for _, fn := range fns {
		seen := map[*sg.Func]bool{}
		seenG := map[*sg.Value]bool{}
		add := func(c *sg.Func) {
			if c != nil && !seen[c] {
				seen[c] = true
				succ[fn] = append(succ[fn], c)
				callers[c] = append(callers[c], fn)
			}
		}
		glob := func(g *sg.Value) {
			if g != nil && !seenG[g] && !e.rules.HoldsNothing(g.Name) {
				seenG[g] = true
				mentions[fn] = append(mentions[fn], g)
				mentionedBy[g] = append(mentionedBy[g], fn)
			}
		}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				for _, c := range callees(in) {
					add(c)
				}
				add(e.prog.EnvClosures[in])
				if in.Op == ir.OpMakeClosure && in.IR != nil {
					add(e.prog.ByID[string(in.IR.Func)])
				}
				if (in.Op == ir.OpGlobalStore || in.Op == ir.OpGlobalLoad) && in.IR != nil {
					glob(e.prog.Global(in.IR.Global))
				}
				for _, a := range in.Args {
					add(a.FuncValue())
					if a.Kind == sg.KGlobal {
						glob(a)
					}
				}
			}
		}
	}
	res := scopeSets{sinks: map[*sg.Func]bool{}}
	for _, s := range e.sites.Sites {
		if s.Role != model.RoleSink {
			continue
		}
		if slices.Contains(cats, "*") || slices.ContainsFunc(cats, func(c string) bool { return c == s.Symbol || strings.HasSuffix(s.Symbol, "."+c) }) || slices.Contains(cats, s.Category) || slices.ContainsFunc(s.Categories, func(c string) bool { return slices.Contains(cats, c) }) {
			if f := e.prog.ByID[s.Func]; f != nil {
				res.sinks[f] = true
			}
		}
	}
	close := func(set map[*sg.Func]bool, from []*sg.Func, edges map[*sg.Func][]*sg.Func) {
		work := append([]*sg.Func(nil), from...)
		for _, f := range from {
			set[f] = true
		}
		for len(work) > 0 {
			f := work[len(work)-1]
			work = work[:len(work)-1]
			for _, g := range edges[f] {
				if !set[g] {
					set[g] = true
					work = append(work, g)
				}
			}
		}
	}
	var sinkList []*sg.Func
	for f := range res.sinks {
		sinkList = append(sinkList, f)
	}
	res.up = map[*sg.Func]bool{}
	close(res.up, sinkList, callers)
	var upList []*sg.Func
	for f := range res.up {
		upList = append(upList, f)
	}
	res.down = map[*sg.Func]bool{}
	close(res.down, upList, succ)
	res.closed = map[*sg.Func]bool{}
	for f := range res.down {
		res.closed[f] = true
	}
	done := map[*sg.Value]bool{}
	for {
		var fresh []*sg.Value
		for f := range res.closed {
			for _, g := range mentions[f] {
				if !done[g] {
					done[g] = true
					fresh = append(fresh, g)
				}
			}
		}
		if len(fresh) == 0 {
			break
		}
		up := map[*sg.Func]bool{}
		var from []*sg.Func
		for _, g := range fresh {
			from = append(from, mentionedBy[g]...)
		}
		close(up, from, callers)
		for f := range up {
			if !res.closed[f] {
				close(res.closed, []*sg.Func{f}, succ)
			}
		}
	}
	res.globals = len(done)
	return res
}

func (e *Engine) scopeFuncs(fns []*sg.Func, callees func(*sg.Instr) []*sg.Func) []*sg.Func {
	v := os.Getenv("RIVUS_SCOPE")
	if v == "" {
		return fns
	}
	start := time.Now()
	s := e.scopeOf(strings.Split(v, "+"), callees)
	set := map[string]map[*sg.Func]bool{"up": s.up, "down": s.down, "": s.closed, "closed": s.closed}[os.Getenv("RIVUS_SCOPE_MODE")]
	var out []*sg.Func
	for _, f := range fns {
		if set[f] {
			out = append(out, f)
		}
	}
	fmt.Fprintf(os.Stderr, "scope: %s: %d of %d functions (set made in %s)\n", v, len(out), len(fns), time.Since(start).Round(time.Millisecond))
	return out
}

// scopeReport says, after a whole run, how much of its work was in each set.
func (e *Engine) scopeReport(w io.Writer, callees func(*sg.Instr) []*sg.Func) {
	cats := map[string]bool{}
	for _, s := range e.sites.Sites {
		if s.Role == model.RoleSink && s.Category != "" {
			cats[s.Category] = true
		}
	}
	var names []string
	for c := range cats {
		names = append(names, c)
	}
	sort.Strings(names)
	names = append(names, "*")
	elems := map[*sg.Func]int{}
	var totalElems int
	var totalTime time.Duration
	var totalAdds int64
	for _, f := range e.prog.Funcs {
		if sum := e.summaries[f]; sum != nil {
			for _, o := range sum.Outputs {
				elems[f] += len(o.Elems)
			}
		}
		totalElems += elems[f]
		totalTime += e.spent[f]
		totalAdds += e.addsTotal[f]
	}
	pct := func(a, b float64) float64 {
		if b == 0 {
			return 0
		}
		return 100 * a / b
	}
	fmt.Fprintf(w, "scope: total functions=%d summary_elems=%d adds=%d func_time=%s\n", len(e.prog.Funcs), totalElems, totalAdds, totalTime.Round(time.Millisecond))
	fmt.Fprintf(w, "scope: | category | set | functions | sink funcs | %% functions | %% summary_elems | %% adds | %% func time |\n")
	for _, c := range names {
		s := e.scopeOf(strings.Split(c, "+"), callees)
		label := c
		if c == "*" {
			label = "all sinks"
		}
		for _, m := range []struct {
			n   string
			set map[*sg.Func]bool
		}{{"up", s.up}, {"down", s.down}, {"closed", s.closed}} {
			var n, el int
			var ad int64
			var d time.Duration
			for f := range m.set {
				n++
				el += elems[f]
				ad += e.addsTotal[f]
				d += e.spent[f]
			}
			fmt.Fprintf(w, "scope: | %s | %s | %d | %d | %.1f | %.1f | %.1f | %.1f |\n", label, m.n, n, len(s.sinks),
				pct(float64(n), float64(len(e.prog.Funcs))), pct(float64(el), float64(totalElems)), pct(float64(ad), float64(totalAdds)), pct(float64(d), float64(totalTime)))
		}
	}
}
