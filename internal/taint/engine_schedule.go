package taint

import (
	"sort"
	"sync"
	"sync/atomic"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// parallelSCC is the size from which the functions of a strongly connected
// component are analysed together.
const parallelSCC = 8

// takeDirty says whether the function is to be analysed (it is marked, and
// not given up), and clears the mark.
func (e *Engine) takeDirty(fn *sg.Func) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	d := e.dirty[fn]
	e.dirty[fn] = false
	return d && e.degraded[fn] == 0
}

// markDirty marks a function to be analysed. The components of a level run at the same time, so the marks are written
// under e.mu.
func (e *Engine) markDirty(fn *sg.Func) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.dirty[fn] = true
}

// runLevel runs f on the components, at most workers at a time, and waits.
func runLevel(level [][]*sg.Func, workers int, f func(scc []*sg.Func)) {
	runParallel(len(level), workers, func(i int) { f(level[i]) })
}

// runParallel runs f(0) ... f(n-1), at most workers at a time, and waits.
func runParallel(n, workers int, f func(i int)) {
	if workers <= 1 || n == 1 {
		for i := 0; i < n; i++ {
			jitter(i)
			f(i)
		}
		return
	}
	if workers > n {
		workers = n
	}
	var wg sync.WaitGroup
	var next atomic.Int64
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				jitter(i)
				f(i)
			}
		}()
	}
	wg.Wait()
}

// levelsOf groups the components (callees first) into levels: a component is
// one level above the highest component it calls, so the components of a level
// do not depend on each other, and a level depends only on the ones before it.
func levelsOf(sccs [][]*sg.Func, callees func(*sg.Instr) []*sg.Func) [][][]*sg.Func {
	of := map[*sg.Func]int{}
	for i, scc := range sccs {
		for _, fn := range scc {
			of[fn] = i
		}
	}
	level := make([]int, len(sccs))
	top := 0
	for i, scc := range sccs {
		for _, fn := range scc {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					for _, c := range callees(in) {
						if j, ok := of[c]; ok && j != i && level[j]+1 > level[i] {
							level[i] = level[j] + 1
						}
					}
				}
			}
		}
		if level[i] > top {
			top = level[i]
		}
	}
	out := make([][][]*sg.Func, top+1)
	for i, scc := range sccs {
		out[level[i]] = append(out[level[i]], scc)
	}
	return out
}

func (e *Engine) anyDirty(dirty map[*sg.Func]bool) bool {
	for _, d := range dirty {
		if d {
			return true
		}
	}
	return false
}

func selfCalls(fn *sg.Func, callees func(*sg.Instr) []*sg.Func) bool {
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpCall {
				for _, c := range callees(in) {
					if c == fn {
						return true
					}
				}
			}
		}
	}
	return false
}

// order computes the strongly connected components of the call graph with
// callees before callers, and the reverse edges.
func order(fns []*sg.Func, callees func(*sg.Instr) []*sg.Func) ([][]*sg.Func, map[*sg.Func][]*sg.Func) {
	inSet := map[*sg.Func]bool{}
	for _, fn := range fns {
		inSet[fn] = true
	}
	succ := map[*sg.Func][]*sg.Func{}
	callers := map[*sg.Func][]*sg.Func{}
	for _, fn := range fns {
		seen := map[*sg.Func]bool{}
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				for _, c := range callees(in) {
					if inSet[c] && !seen[c] {
						seen[c] = true
						succ[fn] = append(succ[fn], c)
						callers[c] = append(callers[c], fn)
					}
				}
			}
		}
	}
	// Tarjan's algorithm yields components in reverse topological order,
	// that is, callees first.
	index := map[*sg.Func]int{}
	low := map[*sg.Func]int{}
	on := map[*sg.Func]bool{}
	var stack []*sg.Func
	var sccs [][]*sg.Func
	n := 0
	var visit func(v *sg.Func)
	visit = func(v *sg.Func) {
		index[v], low[v] = n, n
		n++
		stack = append(stack, v)
		on[v] = true
		for _, w := range succ[v] {
			if _, seen := index[w]; !seen {
				visit(w)
				if low[w] < low[v] {
					low[v] = low[w]
				}
			} else if on[w] && index[w] < low[v] {
				low[v] = index[w]
			}
		}
		if low[v] == index[v] {
			var comp []*sg.Func
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				on[w] = false
				comp = append(comp, w)
				if w == v {
					break
				}
			}
			sort.Slice(comp, func(i, j int) bool { return comp[i].ID < comp[j].ID })
			sccs = append(sccs, comp)
		}
	}
	for _, fn := range fns {
		if _, seen := index[fn]; !seen {
			visit(fn)
		}
	}
	return sccs, callers
}

// --- globals ---
