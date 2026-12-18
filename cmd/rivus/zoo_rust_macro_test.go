package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The run of the Rust zoo says where a call of the harness was made by the line that invokes the macro (`emit!(v)`), while rivus puts the
// call that a macro_rules! macro of the project writes at the line of the macro's body (the lines of a macro's body are the same for every
// invocation, and the graph of the calls and the ground truth of rivus-bench say so). A hit on the line that invokes such a macro is the
// hit on the lines of its body that are annotated as a sink, so that the annotation sits where rivus reports the call. Nothing else is
// moved: a hit on a line that invokes a macro whose body has no annotated sink stays where it is.

var zooMacroDef = regexp.MustCompile(`^\s*macro_rules!\s+([A-Za-z_][A-Za-z0-9_]*)\s*\{`)

type zooMacro struct {
	name  string
	sinks []int // the lines of the body that carry a @sink or a @noisy
}

// zooMacrosOf reads the macro_rules! macros that a file defines, and the lines of their bodies that are annotated sinks.
func zooMacrosOf(lines []string) (macros []zooMacro, body map[int]bool) {
	body = map[int]bool{}
	for i := 0; i < len(lines); i++ {
		m := zooMacroDef.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		mac := zooMacro{name: m[1]}
		depth := 0
		for j := i; j < len(lines); j++ {
			depth += strings.Count(lines[j], "{") - strings.Count(lines[j], "}")
			body[j+1] = true
			if j > i && (strings.Contains(lines[j], "@sink(") || strings.Contains(lines[j], "@noisy(")) {
				mac.sinks = append(mac.sinks, j+1)
			}
			if depth <= 0 {
				i = j
				break
			}
		}
		macros = append(macros, mac)
	}
	return macros, body
}

// zooMoveMacroHits moves the hits on the lines that invoke a macro of the cells to the annotated sink lines of its body, and returns the
// cells whose hits it moved (the file and line it was, the lines it became).
func zooMoveMacroHits(root string, obs *zooObserved) []string {
	byLine := map[string]map[int][]int{} // file -> invoking line -> body sink lines
	files, _ := filepath.Glob(filepath.Join(root, "cells", "src", "*", "*.rs"))
	more, _ := filepath.Glob(filepath.Join(root, "cells", "src", "*.rs"))
	for _, f := range append(files, more...) {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		lines := strings.Split(string(b), "\n")
		macros, body := zooMacrosOf(lines)
		rel, err := filepath.Rel(root, f)
		if err != nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		for _, m := range macros {
			if len(m.sinks) == 0 {
				continue
			}
			call := regexp.MustCompile(`\b` + regexp.QuoteMeta(m.name) + `!\s*[(\[{]`)
			for i, l := range lines {
				if !body[i+1] && call.MatchString(l) {
					if byLine[rel] == nil {
						byLine[rel] = map[int][]int{}
					}
					byLine[rel][i+1] = m.sinks
				}
			}
		}
	}
	var log []string
	for id, hs := range obs.Hits {
		var out []zooObsHit
		seen := map[string]bool{}
		for _, h := range hs {
			to, ok := byLine[h.File][h.Line]
			if !ok {
				out = append(out, h)
				continue
			}
			for _, l := range to {
				c := h
				c.Line = l
				k := c.File + ":" + strconv.Itoa(l)
				if seen[k] {
					continue
				}
				seen[k] = true
				out = append(out, c)
			}
			log = append(log, id+" "+h.File)
		}
		obs.Hits[id] = out
	}
	return log
}
