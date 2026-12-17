package main

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// The summary of the programs says how precise rivus is and how much it finds, per language, with the holdout programs on a line of their own. The numbers are
// read from the counts (progJSON), so the summary of a run and the numbers of a pull request come from one place.
//
// What is counted (the definitions are fixed here, because a rate moves by about 1% a row):
//   - found = match + match_caveat. A flow row is found, silent_miss, uncertain_miss. detection = found / flow rows. The implicit flows (implicit_reported,
//     implicit_not_reported) are another kind of row and are out of this rate, so that it is the rate of the explicit flows; the rate with them is in its own
//     column (暗黙込み).
//   - reported = match + match_caveat + implicit_reported + false_positive + uncertain_false_positive; real = reported - the last two. precision = real / reported.
//   - control_shared (a control whose places are those of a row that flows: a finding of the pair cannot be told from the finding of the row that flows) and
//     control_data_dependent (the ground truth says the path is decided at run time; #1508) are in neither the numerator nor the denominator. They are counted
//     on a line of their own. other-request is mostly of the shared rows, so it does not stand among the reasons of a false positive.
//   - no caveat = match / (match + match_caveat).
//   - a reason of a control: wrongly reported / controls, where wrongly reported = false_positive + uncertain_false_positive and controls = those + control_ok.
//   - mixed_at: for the rows counted as a wrongly reported control, the kinds of the places where rivus said it mixed values (the uncertainty notes of the
//     findings of the row, "<kind>@<place>"); a row with several kinds is in each of them.

// progHoldout is the programs of rivus-bench that are held out: they are never used to fix rivus, only to read what a fix does (docsearch, memfs).
var progHoldout = map[string]bool{"docsearch": true, "memfs": true}

const mixedNone = "(申告なし)"

// mixedKinds is the distinct kinds of the notes "<kind>@<place>" of a row.
func mixedKinds(notes []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, n := range notes {
		k, _, _ := strings.Cut(n, "@")
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// progGroups is the three lines of a language: the programs apart from the holdout, the holdout, and both.
var progGroups = []string{"programs", "holdout", "合計"}

// groupCounts sums the programs of a language that belong to a group.
func groupCounts(fc *progLangCounts, group string) *progFlowCounts {
	if group == "合計" {
		return fc.Total
	}
	sum := newProgFlowCounts()
	for n, c := range fc.Programs {
		if progHoldout[n] != (group == "holdout") {
			continue
		}
		sum.Rows += c.Rows
		for k, v := range c.Classes {
			sum.Classes[k] += v
		}
		for r, m := range c.Reasons {
			if sum.Reasons[r] == nil {
				sum.Reasons[r] = map[string]int{}
			}
			for k, v := range m {
				sum.Reasons[r][k] += v
			}
		}
		for k, v := range c.Mixed {
			sum.Mixed[k] += v
		}
	}
	return sum
}

// progMetrics are the numbers of one line.
type progMetrics struct {
	Real, Reported       int
	Found, Flow          int
	FoundAll, FlowAll    int
	Match, MatchOrCaveat int
	Shared, DataDep      int
}

func metricsOf(c *progFlowCounts) progMetrics {
	k := c.Classes
	m := progMetrics{}
	m.Match = k["match"]
	m.MatchOrCaveat = k["match"] + k["match_caveat"]
	m.Real = m.MatchOrCaveat + k["implicit_reported"]
	m.Reported = m.Real + k["false_positive"] + k["uncertain_false_positive"]
	m.Found = m.MatchOrCaveat
	m.Flow = m.MatchOrCaveat + k["silent_miss"] + k["uncertain_miss"]
	m.FoundAll = m.Real
	m.FlowAll = m.Flow + k["implicit_reported"] + k["implicit_not_reported"]
	m.Shared = k[classControlShared]
	m.DataDep = k[classControlDataDependent]
	return m
}

func ratio(n, d int) string {
	if d == 0 {
		return "-"
	}
	return fmt.Sprintf("%d/%d (%.1f%%)", n, d, 100*float64(n)/float64(d))
}

// controlsOf is wrongly reported and controls of a reason (see above).
func controlsOf(m map[string]int) (wrong, controls int) {
	wrong = m["false_positive"] + m["uncertain_false_positive"]
	return wrong, wrong + m["control_ok"]
}

// writeProgMetrics prints the precision, the detection, the reasons of the wrongly reported controls and the kinds of mixed_at, per language.
func writeProgMetrics(w io.Writer, j progJSON) {
	p := func(f string, a ...any) { fmt.Fprintf(w, f, a...) }
	p("\n### 指標(言語ごと。holdout は別の行)\n\n")
	p("- 精度 = 本物 ÷ 報告。報告 = match + match_caveat + implicit_reported + false_positive + uncertain_false_positive、本物はそのうち最後の 2 つを除いたもの。control_shared と control_data_dependent は分子にも分母にも入れない。\n")
	p("- 検出率 = (match + match_caveat) ÷ 届く組(match + match_caveat + silent_miss + uncertain_miss)。暗黙の組は含めない。含めた率は「暗黙込み」の列(分子に implicit_reported、分母に implicit_reported と implicit_not_reported を足す)。\n")
	p("- 注なし = match ÷ (match + match_caveat)。\n- holdout = %s(rivus を直す材料にしない。programs と並べて、同じ向きに動くかを見る)。\n\n", strings.Join(sortedKeys(progHoldout), ", "))
	p("| 言語 | 区分 | 精度 | 検出率 | 暗黙込み | 注なし | control_shared | control_data_dependent |\n| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, l := range j.Languages {
		for _, g := range progGroups {
			m := metricsOf(groupCounts(j.Flow[l], g))
			p("| %s | %s | %s | %s | %s | %s | %d | %d |\n", l, g, ratio(m.Real, m.Reported), ratio(m.Found, m.Flow), ratio(m.FoundAll, m.FlowAll), ratio(m.Match, m.MatchOrCaveat), m.Shared, m.DataDep)
		}
	}
	for _, l := range j.Languages {
		gs := map[string]*progFlowCounts{}
		for _, g := range progGroups {
			gs[g] = groupCounts(j.Flow[l], g)
		}
		p("\n#### %s: 誤検出の理由(誤って報告 ÷ 対照行)\n\n| reason | programs | holdout | 合計 | control_shared |\n| --- | ---: | ---: | ---: | ---: |\n", l)
		for _, r := range sortedReasons(gs["合計"].Reasons) {
			cells := make([]string, 0, len(progGroups))
			for _, g := range progGroups {
				wrong, ctl := controlsOf(gs[g].Reasons[r])
				cells = append(cells, fmt.Sprintf("%d/%d", wrong, ctl))
			}
			p("| %s | %s | %d |\n", r, strings.Join(cells, " | "), gs["合計"].Reasons[r][classControlShared])
		}
		p("\n#### %s: 誤検出の行の mixed_at(種類ごとの行数。1 行が複数の種類を持つことがある)\n\n| kind | programs | holdout | 合計 |\n| --- | ---: | ---: | ---: |\n", l)
		wrong := func(g string) int {
			k := gs[g].Classes
			return k["false_positive"] + k["uncertain_false_positive"]
		}
		p("| 誤検出の行 | %d | %d | %d |\n", wrong("programs"), wrong("holdout"), wrong("合計"))
		for _, k := range sortedKeys(gs["合計"].Mixed) {
			p("| %s | %d | %d | %d |\n", k, gs["programs"].Mixed[k], gs["holdout"].Mixed[k], gs["合計"].Mixed[k])
		}
	}
}
