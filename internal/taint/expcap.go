package taint

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/yagihash/rivus/internal/sg"
)

// Experiment (not for merge): the upper bound of what a fall to depth 1 of heavy mutual recursions can change. Every
// recursion of expPrecapDefault functions or more, with all that it calls, is solved with access paths cut at depth 1
// from the start. RIVUS_EXP_SCC_ELEMS instead starts a component over once its summaries hold more elements than that,
// looked at between rounds.
const (
	expPrecapDefault = 2
	expScopeDefault  = "callees"
)

var expStart time.Time

type expComp struct {
	scc    []*sg.Func
	capped atomic.Bool
	at     int // the elements when it was capped
	most   int
}

func expThreshold() int {
	if v := os.Getenv("RIVUS_EXP_SCC_ELEMS"); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return 0
}

func expEnv(name, def string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return def
}

func (e *Engine) expInit(sccs [][]*sg.Func, callers map[*sg.Func][]*sg.Func) {
	expStart = time.Now()
	e.expComps = map[*sg.Func]*expComp{}
	for _, scc := range sccs {
		if len(scc) < 2 {
			continue
		}
		c := &expComp{scc: scc}
		// capped from the start: every recursion of this many functions or more
		if n, _ := strconv.Atoi(expEnv("RIVUS_EXP_PRECAP", strconv.Itoa(expPrecapDefault))); n > 0 && len(scc) >= n {
			c.capped.Store(true)
		}
		e.expList = append(e.expList, c)
		for _, fn := range scc {
			e.expComps[fn] = c
		}
	}
	e.expWiden(callers)
}

// expWiden caps, besides the components capped from the start, their transitive callers and/or callees
// (RIVUS_EXP_SCOPE: callers, callees, both).
func (e *Engine) expWiden(callers map[*sg.Func][]*sg.Func) {
	scope := expEnv("RIVUS_EXP_SCOPE", expScopeDefault)
	if scope == "" {
		return
	}
	callees := map[*sg.Func][]*sg.Func{}
	for to, froms := range callers {
		for _, from := range froms {
			callees[from] = append(callees[from], to)
		}
	}
	e.expExtra = map[*sg.Func]bool{}
	walk := func(next map[*sg.Func][]*sg.Func) {
		seen := map[*sg.Func]bool{}
		var todo []*sg.Func
		for _, c := range e.expList {
			if c.capped.Load() {
				todo = append(todo, c.scc...)
			}
		}
		for len(todo) > 0 {
			fn := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			for _, n := range next[fn] {
				if !seen[n] {
					seen[n] = true
					e.expExtra[n] = true
					todo = append(todo, n)
				}
			}
		}
	}
	if scope == "callers" || scope == "both" {
		walk(callers)
	}
	if scope == "callees" || scope == "both" {
		walk(callees)
	}
}

func (e *Engine) expCapped(fn *sg.Func) bool {
	if e.expExtra[fn] {
		return true
	}
	c := e.expComps[fn]
	return c != nil && c.capped.Load()
}

// expCheck runs after a round of a component. It reports whether the component was started over.
func (e *Engine) expCheck(scc []*sg.Func) bool {
	c := e.expComps[scc[0]]
	if c == nil || c.capped.Load() {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	n := 0
	for _, fn := range scc {
		if sum := e.summaries[fn]; sum != nil {
			for _, o := range sum.Outputs {
				n += len(o.Elems)
			}
		}
	}
	c.most = max(c.most, n)
	if os.Getenv("RIVUS_EXP_TRACE") != "" {
		fmt.Fprintf(os.Stderr, "exptrace t=%.1f size=%d elems=%d\n", time.Since(expStart).Seconds(), len(c.scc), n)
	}
	if t := expThreshold(); t <= 0 || n <= t {
		return false
	}
	c.at = n
	c.capped.Store(true)
	for _, fn := range scc {
		delete(e.summaries, fn)
		delete(e.states, fn)
		delete(e.coarsened, fn)
		e.dirty[fn] = true
	}
	return true
}

// expRecords are the scc_coarsened notes of the capped components.
func (e *Engine) expRecords() []*Uncertainty {
	var out []*Uncertainty
	for _, c := range e.expList {
		if !c.capped.Load() {
			continue
		}
		var ids []string
		for _, fn := range c.scc {
			ids = append(ids, e.funcID(fn))
		}
		sort.Strings(ids)
		u := newUncertainty(KindDepthLimit, "scc_coarsened: a group of "+strconv.Itoa(len(ids))+
			" functions that call each other was solved, with all that it calls, with access paths cut at depth 1", "")
		u.Candidates = ids
		out = append(out, u)
	}
	return out
}

func (e *Engine) expReport() {
	path := os.Getenv("RIVUS_EXP_REPORT")
	if path == "" {
		return
	}
	most, size, name := 0, 0, ""
	for _, c := range e.expList {
		if c.most > most {
			most, size, name = c.most, len(c.scc), e.funcID(c.scc[0])
		}
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	wd, _ := os.Getwd()
	fmt.Fprintf(f, "most=%d mostsize=%d mostfn=%s comps=%d wd=%s args=%s\n", most, size, name, len(e.expList), wd, strings.Join(os.Args[1:], " "))
}
