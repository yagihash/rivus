package main

import (
	"fmt"
	"io"
)

// approxNote is the note on the guess of the callees (Source.Reach). summary.md carries it, and scripts/ci/pages/index.jq says the same on the page.
const approxNote = "呼び先の近似: `x.m` を、フィクスチャの中の `m` という名前の全部のメソッドとして扱う(`x` の型は解かない)。" +
	"関係のないメソッドの uncertainty も「その行の uncertainty」に数えるので、サイレントな見逃しは少なめに出て、`uncertainty つきの見逃し` に寄る。" +
	"Dart は呼び先を解かないので、この近似の対象外。"

// lineOnlyNote is the note on LineOnly.
const lineOnlyNote = "LineOnly: 列が合わず、行だけ合う行(位置の取り方が、正解と rivus で違う所)。上の表では、元の分類(サイレントな見逃し、uncertainty つきの見逃し、検出なし(正常)、暗黙の流れ: 検出されない)に含めて数えている。ここは、その内数。"

// WriteNotes prints what the table of WriteSummary leaves out, in the order of the languages: the rows that are counted in a class but have a mark
// (LineOnly, Approx), and the notes on them. Every number here is a part of a number of the table, never added to it. The same input gives the same bytes.
func WriteNotes(w io.Writer, ty Tally) error {
	var err error
	p := func(format string, a ...any) {
		if err == nil {
			_, err = fmt.Fprintf(w, format, a...)
		}
	}
	section := func(title, note string, classes []Class, pick func(Counts) [numClasses]int) {
		p("\n### %s\n\n%s\n\n| 言語 |", title, note)
		for _, c := range classes {
			p(" %s |", columns[c])
		}
		p("\n| --- |")
		for range classes {
			p(" ---: |")
		}
		p("\n")
		for _, lang := range sortedKeys(ty) {
			var t [numClasses]int
			for _, c := range ty[lang] {
				for i, v := range pick(*c) {
					t[i] += v
				}
			}
			p("| %s |", lang)
			for _, c := range classes {
				p(" %d |", t[c])
			}
			p("\n")
		}
	}
	section("LineOnly", lineOnlyNote, []Class{SilentMiss, UncertainMiss, ControlOK, ImplicitNotReported}, func(c Counts) [numClasses]int { return c.LineOnly })
	section("呼び先の近似", approxNote+"\n\n下の数は、この近似で uncertainty ありになった行: uncertainty ありだが、`x.m` の推測を外すと uncertainty がなくなる行(正確に解いても、なくなるかもしれない行。分類は変えていない。上の表の内数)。",
		[]Class{MatchCaveat, UncertainMiss, UncertainFalsePositive}, func(c Counts) [numClasses]int { return c.Approx })
	return err
}
