package main

import (
	"fmt"
	"io"
	"sort"
	"strconv"
)

var columns = [numClasses]string{
	Match:                  "正しく検出",
	MatchCaveat:            "正しく検出(注意つき)",
	SilentMiss:             "サイレントな見逃し",
	UncertainMiss:          "uncertainty つきの見逃し",
	FalsePositive:          "誤検出",
	UncertainFalsePositive: "uncertainty つきの誤検出",
	ControlOK:              "検出なし(正常)",
}

// implicitClasses are the classes that a flow by control dependence can have; they are counted in columns of their own.
var implicitClasses = []Class{Match, MatchCaveat, SilentMiss, UncertainMiss}

// WriteTSV prints a line per row of the ground truth, with a header. The rows are in the order of SortRows; the same input gives the same bytes.
func WriteTSV(w io.Writer, rows []Row) error {
	if _, err := fmt.Fprintln(w, "lang\tfixture\tkind\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\tline_only\tapprox"); err != nil {
		return err
	}
	for _, r := range rows {
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(r.Lang), tsv(r.Fixture), tsv(r.Kind()), tsv(r.ID), tsv(r.Func),
			r.Source, r.Sink, strconv.FormatBool(r.Flow), strconv.FormatBool(r.Implicit), r.Class, strconv.FormatBool(r.LineOnly), strconv.FormatBool(r.Approx)); err != nil {
			return err
		}
	}
	return nil
}

// tsv keeps a tab or a newline of a value from breaking the line.
func tsv(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c == '\t' || c == '\n' || c == '\r' {
			b[i] = ' '
		}
	}
	return string(b)
}

// WriteSummary prints the Markdown table: a row per language and kind, in the order of the names, and a total per language. The same input gives
// the same bytes.
func WriteSummary(w io.Writer, ty Tally) error {
	header, sep := "| 言語 | kind |", "| --- | --- |"
	for _, name := range columns {
		header += " " + name + " |"
		sep += " ---: |"
	}
	for _, c := range implicitClasses {
		header += " 暗黙: " + columns[c] + " |"
		sep += " ---: |"
	}
	if _, err := fmt.Fprintf(w, "%s\n%s\n", header, sep); err != nil {
		return err
	}
	row := func(lang, name string, c Counts) error {
		line := "| " + lang + " | " + name + " |"
		for _, v := range c.Plain {
			line += fmt.Sprintf(" %d |", v)
		}
		for _, cl := range implicitClasses {
			line += fmt.Sprintf(" %d |", c.Implicit[cl])
		}
		_, err := fmt.Fprintln(w, line)
		return err
	}
	for _, lang := range sortedKeys(ty) {
		var total Counts
		for _, k := range sortedKeys(ty[lang]) {
			c := ty[lang][k]
			for i := range c.Plain {
				total.Plain[i] += c.Plain[i]
				total.Implicit[i] += c.Implicit[i]
				total.LineOnly[i] += c.LineOnly[i]
				total.Approx[i] += c.Approx[i]
			}
			if err := row(lang, k, *c); err != nil {
				return err
			}
		}
		if err := row(lang, "**合計**", total); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
