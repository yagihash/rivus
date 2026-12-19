package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// SortCallRows puts the rows in the order of the output: language, fixture, site (file, line, column), callee, class. The same rows give the same bytes.
func SortCallRows(rows []CallRow) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		switch {
		case a.Lang != b.Lang:
			return a.Lang < b.Lang
		case a.Fixture != b.Fixture:
			return a.Fixture < b.Fixture
		case a.Site.File != b.Site.File:
			return a.Site.File < b.Site.File
		case a.Site.Line != b.Site.Line:
			return a.Site.Line < b.Site.Line
		case a.Site.Col != b.Site.Col:
			return a.Site.Col < b.Site.Col
		case a.Callee != b.Callee:
			return a.Callee < b.Callee
		case a.Implicit != b.Implicit:
			return !a.Implicit
		}
		return a.Class < b.Class
	})
}

// WriteCallsTSV prints a line per row, with a header: the line of the ground truth with its class, or the extra edge (class extra, implicit false).
// detail is the kinds of the edges (class edge, implicit_edge, extra) or of the uncertainties at the site (the other classes), separated by commas.
func WriteCallsTSV(w io.Writer, rows []CallRow) error {
	if _, err := fmt.Fprintln(w, "lang\tfixture\tsite\tcallee\timplicit\tclass\tdetail"); err != nil {
		return err
	}
	for _, r := range rows {
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(r.Lang), tsv(r.Fixture), r.Site, tsv(r.Callee), strconv.FormatBool(r.Implicit), r.Class, tsv(strings.Join(r.Detail, ","))); err != nil {
			return err
		}
	}
	return nil
}

// CallCounts is the number of rows of each class of a language. Lines is the number of the lines of the ground truth (the rows that are not extra).
type CallCounts struct {
	Lines             int `json:"lines"`
	Edge              int `json:"edge"`
	Uncertain         int `json:"uncertain"`
	SilentMiss        int `json:"silent_miss"`
	ImplicitEdge      int `json:"implicit_edge"`
	ImplicitNoEdge    int `json:"implicit_no_edge"`
	ImplicitUncertain int `json:"implicit_uncertain"`
	// Extra is every extra edge; ExtraContext is those of it that the flow layer alone gives (CallRow.Context), so Extra - ExtraContext is the extra edges of
	// the structure layer (and of the candidates of the cells).
	Extra         int `json:"extra"`
	ExtraContext  int `json:"extra_context"`
	ExtraUnprobed int `json:"extra_unprobed"`
	// The lines that were read from the source (derived: static), apart from Lines: no run saw them.
	StaticEdge       int `json:"static_edge"`
	StaticUncertain  int `json:"static_uncertain"`
	StaticSilentMiss int `json:"static_silent_miss"`
}

// CountCalls counts the rows per language.
func CountCalls(rows []CallRow) map[string]*CallCounts {
	out := map[string]*CallCounts{}
	for _, r := range rows {
		c := out[r.Lang]
		if c == nil {
			c = &CallCounts{}
			out[r.Lang] = c
		}
		if !r.Class.isExtra() && !r.Class.isStatic() {
			c.Lines++
		}
		switch r.Class {
		case CallEdgeFound:
			c.Edge++
		case CallUncertain:
			c.Uncertain++
		case CallSilentMiss:
			c.SilentMiss++
		case CallImplicitEdge:
			c.ImplicitEdge++
		case CallImplicitNoEdge:
			c.ImplicitNoEdge++
		case CallImplicitUncertain:
			c.ImplicitUncertain++
		case CallExtra:
			c.Extra++
			if r.Context {
				c.ExtraContext++
			}
		case CallStaticEdge:
			c.StaticEdge++
		case CallStaticUncertain:
			c.StaticUncertain++
		case CallStaticSilentMiss:
			c.StaticSilentMiss++
		case CallExtraUnprobed:
			c.ExtraUnprobed++
		}
	}
	return out
}

func sortedLangs(m map[string]*CallCounts) []string {
	var names []string
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// WriteCallsSummary prints the Markdown table of the counts: a row per language. The same input gives the same bytes.
func WriteCallsSummary(w io.Writer, counts map[string]*CallCounts) error {
	if _, err := fmt.Fprint(w, "| 言語 | 正解の行 | edge | uncertain | silent_miss | extra | うち context | extra_unprobed | 暗黙: edge | 暗黙: uncertain | 暗黙: edge なし | 静的: edge | 静的: uncertain | 静的: silent_miss |\n| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n"); err != nil {
		return err
	}
	for _, l := range sortedLangs(counts) {
		c := counts[l]
		if _, err := fmt.Fprintf(w, "| %s | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d |\n", l, c.Lines, c.Edge, c.Uncertain, c.SilentMiss, c.Extra, c.ExtraContext, c.ExtraUnprobed, c.ImplicitEdge, c.ImplicitUncertain, c.ImplicitNoEdge, c.StaticEdge, c.StaticUncertain, c.StaticSilentMiss); err != nil {
			return err
		}
	}
	_, err := fmt.Fprint(w, "\n"+callsLegend)
	return err
}

const callsLegend = `- 正解の行 = edge + uncertain + silent_miss + 暗黙の 3 欄(暗黙の行は implicit: true、別の欄に数え、silent_miss に混ぜない。暗黙: edge、暗黙: uncertain = 辺は無いがその位置に uncertainty がある、暗黙: edge なし = 辺も uncertainty も無い)。extra と extra_unprobed は正解の行ではない。
- edge: rivus に呼ぶ位置 → 呼び先の辺がある。uncertain: 辺は無いが、その位置に uncertainty がある。silent_miss: 辺も uncertainty も無い。
- 静的: 正解の行のうち "derived": "static" の行(rivus-bench v0.5.0。本体の無いコンストラクタへの呼び出しを、実行で見ずに源から読んだもの)。実行で取った行と分けて数え、「正解の行」にも edge / uncertain / silent_miss にも混ぜない。静的: edge は辺がある行、静的: uncertain は辺は無いがその位置に uncertainty がある行、静的: silent_miss は辺も uncertainty も無い行。実行が届かないコードの呼び出しの行もありうる(DESIGN.md §3)。
- extra: 正解に無い辺(比べる範囲はフィクスチャの中の関数への辺。doc.go)。うち context: extra のうち、流れの層の辺("graph calls" の "context": true: 呼び元が渡した関数を持って解き直した解析が見つけた呼び先)だけが言う辺。extra からこれを引いたものが、構造の層(と cell の候補)の extra で、2 つは別々に ratchet する。
- extra_unprobed: 正解に無い辺のうち、正解が持てない辺(呼び先が、プローブの無いコンストラクタ。rivus-bench は本体のある関数にだけプローブを入れる)。extra には数えない。
`

// WriteCallsJSON prints the counts as JSON, keys sorted (a language, then a count), one object per language.
func WriteCallsJSON(w io.Writer, counts map[string]*CallCounts) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(counts) // a map is written with its keys sorted
}
