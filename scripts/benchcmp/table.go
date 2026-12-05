package main

import (
	"fmt"
	"io"
	"sort"
)

var columns = [numClasses]string{
	Match:                  "一致",
	SilentMiss:             "サイレントな見逃し",
	UncertainMiss:          "uncertainty つきの見逃し",
	FalsePositive:          "誤検出",
	UncertainFalsePositive: "uncertainty つきの誤検出",
	ControlOK:              "control 正常",
	ImplicitMatch:          "暗黙: 一致",
	ImplicitSilentMiss:     "暗黙: サイレントな見逃し",
	ImplicitUncertainMiss:  "暗黙: uncertainty つきの見逃し",
}

// WriteTable prints the Markdown table: a row per kind in the order of the names, then the total. The same input gives the same bytes.
func WriteTable(w io.Writer, ty Tally) error {
	kinds := make([]string, 0, len(ty))
	for k := range ty {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)

	var total Counts
	header, sep := "| kind |", "| --- |"
	for _, name := range columns {
		header += " " + name + " |"
		sep += " ---: |"
	}
	if _, err := fmt.Fprintf(w, "%s\n%s\n", header, sep); err != nil {
		return err
	}
	row := func(name string, c Counts) error {
		line := "| " + name + " |"
		for _, v := range c {
			line += fmt.Sprintf(" %d |", v)
		}
		_, err := fmt.Fprintln(w, line)
		return err
	}
	for _, k := range kinds {
		for i, v := range ty[k] {
			total[i] += v
		}
		if err := row(k, *ty[k]); err != nil {
			return err
		}
	}
	return row("**合計**", total)
}
