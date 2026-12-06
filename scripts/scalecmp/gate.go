package main

import (
	"fmt"
	"math"
)

// Ratio is the work at size ToN over the work at size FromN (ToN = 2 FromN) for one count.
type Ratio struct {
	Metric string   `json:"metric"`
	FromN  int      `json:"from_n"`
	ToN    int      `json:"to_n"`
	From   int64    `json:"from"`
	To     int64    `json:"to"`
	Value  *float64 `json:"ratio"` // null: 0/0 (no work at either size) or x/0 (see Infinite)
	// Infinite is set when there was no work at the smaller size and some at the larger: no ratio exists.
	Infinite bool    `json:"infinite,omitempty"`
	Gated    bool    `json:"gated"`
	Limit    float64 `json:"limit,omitempty"` // for a gated count
	OK       bool    `json:"ok"`              // not gated: always true
}

// ratioOf is to/from. 0/0 is no ratio at all (undefined, not a failure); x/0 is infinite.
func ratioOf(from, to int64) (v float64, defined bool, infinite bool) {
	switch {
	case from == 0 && to == 0:
		return 0, false, false
	case from == 0:
		return math.Inf(1), false, true
	}
	return float64(to) / float64(from), true, false
}

// judge makes the Ratio of a count for a doubling and decides it against the limit: a ratio equal to
// the limit passes; one above it, or an infinite one, fails. limit <= 0 is a count that is only recorded.
func judge(metric string, fromN, toN int, from, to int64, gated bool, limit float64) Ratio {
	r := Ratio{Metric: metric, FromN: fromN, ToN: toN, From: from, To: to, Gated: gated, OK: true}
	v, defined, inf := ratioOf(from, to)
	if defined {
		r.Value = &v
	}
	r.Infinite = inf
	if !gated {
		return r
	}
	r.Limit = limit
	if inf || (defined && v > limit) {
		r.OK = false
	}
	return r
}

// ratios of one shape: every count, every step (N to 2N, 2N to 4N).
func ratios(s *Shape, runs []Run) []Ratio {
	gated := map[string]bool{}
	for _, g := range s.Gate {
		gated[g] = true
	}
	var out []Ratio
	for _, m := range s.metrics() {
		for i := 1; i < len(runs); i++ {
			a, b := runs[i-1], runs[i]
			out = append(out, judge(m, a.N, b.N, a.Work[m], b.Work[m], gated[m], s.limitOf(m)))
		}
	}
	return out
}

// failures lists the gated ratios that failed, one sentence each: which shape, which count, which step.
func failures(shape string, rs []Ratio) []string {
	var out []string
	for _, r := range rs {
		if r.OK {
			continue
		}
		step := fmt.Sprintf("N=%d→%d", r.FromN, r.ToN)
		if r.Infinite {
			out = append(out, fmt.Sprintf("%s: %s %s: %d → %d, from no work to some (limit %.2f)", shape, r.Metric, step, r.From, r.To, r.Limit))
			continue
		}
		out = append(out, fmt.Sprintf("%s: %s %s: %d → %d, ratio %.3f > limit %.2f", shape, r.Metric, step, r.From, r.To, *r.Value, r.Limit))
	}
	return out
}
