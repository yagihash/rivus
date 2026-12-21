package taint

import (
	"context"
	"fmt"
	"os"
	"runtime/pprof"
	"sort"
	"strings"
	"time"

	"github.com/yagihash/rivus/internal/sg"
)

// throwaway instrumentation of the investigation (never merged)
type instrStat struct {
	label string
	n     int
	d     time.Duration
	adds  int
	c     trCounts
}

type instrTrace struct {
	m    map[*sg.Instr]*instrStat
	iter []time.Duration
	a0   []int
}

func traceWanted(fn *sg.Func) bool {
	v := os.Getenv("RIVUS_TRACE_FN")
	return v != "" && fn != nil && strings.Contains(string(fn.IR.ID), v)
}

func (s *state) traceInstr(in *sg.Instr, t *instrTrace) {
	st := t.m[in]
	if st == nil {
		lab := fmt.Sprintf("b%d.i%d %v line %d", in.Block.Index, in.Index, in.Op, in.Pos.Line)
		if in.Callee != nil {
			lab += " callee=" + string(in.Callee.Func) + "/" + in.Callee.Symbol
		}
		st = &instrStat{label: lab}
		t.m[in] = st
	}
	a := s.adds
	if s.trc == nil {
		s.trc = &trCounts{}
	}
	c0 := *s.trc
	b := time.Now()
	pprof.Do(context.Background(), pprof.Labels("instr", st.label), func(context.Context) { s.transfer(in) })
	st.d += time.Since(b)
	st.n++
	st.adds += s.adds - a
	c1 := *s.trc
	st.c.addCalls += c1.addCalls - c0.addCalls
	st.c.dup += c1.dup - c0.dup
	st.c.dupCmp += c1.dupCmp - c0.dupCmp
	st.c.applies += c1.applies - c0.applies
	st.c.sumElems += c1.sumElems - c0.sumElems
	st.c.elems += c1.elems - c0.elems
	st.c.xs += c1.xs - c0.xs
	st.c.dstsSum += c1.dstsSum - c0.dstsSum
	if c1.dstsMax > st.c.dstsMax {
		st.c.dstsMax = c1.dstsMax
	}
	st.c.addsNothingCalls += c1.addsNothingCalls - c0.addsNothingCalls
	st.c.skipped += c1.skipped - c0.skipped
}

func (s *state) traceReport(t *instrTrace, iters int) {
	var all []*instrStat
	var tot time.Duration
	for _, st := range t.m {
		all = append(all, st)
		tot += st.d
	}
	sort.Slice(all, func(i, j int) bool { return all[i].d > all[j].d })
	fmt.Fprintf(os.Stderr, "TRACE fn=%s iters=%d total_instr_time=%v adds=%d cells_roots=%d\n", s.fn.IR.ID, iters, tot, s.adds, len(s.cells))
	for i, d := range t.iter {
		fmt.Fprintf(os.Stderr, "TRACE iter %d: %v adds+%d\n", i, d, t.a0[i])
	}
	for i, st := range all {
		if i >= 25 {
			break
		}
		fmt.Fprintf(os.Stderr, "TRACE %v n=%d adds=%d %s | %+v\n", st.d, st.n, st.adds, st.label, st.c)
	}
	nc, maxSet, totSet := 0, 0, 0
	for _, m := range s.cells {
		for _, set := range m {
			nc++
			totSet += len(set)
			if len(set) > maxSet {
				maxSet = len(set)
			}
		}
	}
	fmt.Fprintf(os.Stderr, "TRACE cells=%d sum_set=%d max_set=%d\n", nc, totSet, maxSet)
}

type trCounts struct {
	addCalls, dup, dupCmp, applies, sumElems, outputs, elems, xs, dstsSum, dstsMax, addsNothingCalls, skipped int
}
