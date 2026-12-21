package main

import (
	"fmt"
	"io"
)

// approxNote is the note on the guess of the callees (Source.Reach). summary.md carries it, and scripts/ci/pages/index.jq says the same on the page.
const approxNote = "Callee approximation: `x.m` is treated as every method named `m` in the fixture (the type of `x` is not resolved). " +
	"The uncertainty of an unrelated method also counts as \"the uncertainty of that row\", so silent misses come out fewer and lean toward `miss with uncertainty`. " +
	"Dart does not resolve callees, so it is outside this approximation."

// lineOnlyNote is the note on LineOnly.
const lineOnlyNote = "LineOnly: rows where the column does not match but the line does (where the truth and rivus take the position differently). In the table above they are counted in their original class (silent miss, miss with uncertainty, not reported (correct), implicit flow: not reported). This is a part of that count."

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
		p("\n### %s\n\n%s\n\n| language |", title, note)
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
	section("Callee approximation", approxNote+"\n\nThe numbers below are the rows that became \"with uncertainty\" through this approximation: rows with an uncertainty that disappears when the guess for `x.m` is removed (rows where the uncertainty may disappear even when resolved exactly. The class is not changed. A part of the table above).",
		[]Class{MatchCaveat, UncertainMiss, UncertainFalsePositive}, func(c Counts) [numClasses]int { return c.Approx })
	return err
}
