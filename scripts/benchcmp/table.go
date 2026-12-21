package main

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

var columns = [numClasses]string{
	Match:                  "correctly detected",
	MatchCaveat:            "correctly detected (with caveat)",
	SilentMiss:             "silent miss",
	UncertainMiss:          "miss with uncertainty",
	FalsePositive:          "false positive",
	UncertainFalsePositive: "false positive with uncertainty",
	ControlOK:              "not reported (correct)",
	ImplicitReported:       "implicit flow: reported",
	ImplicitNotReported:    "implicit flow: not reported",
}

// WriteTSV prints a line per row of the ground truth, with a header. The columns that were added later (type, sink_type) come last: scripts/ci/pages-build.sh reads the first ones by their place. The rows are in the order of SortRows; the same input gives the same bytes.
func WriteTSV(w io.Writer, rows []Row) error {
	if _, err := fmt.Fprintln(w, "lang\tfixture\tkind\tid\tfunc\tsource\tsink\tflow\timplicit\tclass\tline_only\tapprox\tuncertainty_kinds\ttype\tsink_type"); err != nil {
		return err
	}
	for _, r := range rows {
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", tsv(r.Lang), tsv(r.Fixture), tsv(r.Kind()), tsv(r.ID), tsv(r.Func),
			r.Source, r.Sink, strconv.FormatBool(r.Flow), strconv.FormatBool(r.Implicit), r.Class, strconv.FormatBool(r.LineOnly), strconv.FormatBool(r.Approx), tsv(strings.Join(r.Kinds, ",")), tsv(r.Type), tsv(r.SinkType)); err != nil {
			return err
		}
	}
	return nil
}

// entrySep separates the entries of the columns caveat_places and dispatch_candidates (the unit separator, U+001F). A "," cannot: a candidate's name holds
// one (a Go generic with two type arguments, "(*g.P[string, int]).Run"), and a "|" separates the candidates inside an entry.
const entrySep = "\x1f"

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
	header, sep := "| language | kind |", "| --- | --- |"
	for _, name := range columns {
		header += " " + name + " |"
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
		_, err := fmt.Fprintln(w, line)
		return err
	}
	for _, lang := range sortedKeys(ty) {
		var total Counts
		for _, k := range sortedKeys(ty[lang]) {
			c := ty[lang][k]
			for i := range c.Plain {
				total.Plain[i] += c.Plain[i]
				total.LineOnly[i] += c.LineOnly[i]
				total.Approx[i] += c.Approx[i]
			}
			if err := row(lang, k, *c); err != nil {
				return err
			}
		}
		if err := row(lang, "**total**", total); err != nil {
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
