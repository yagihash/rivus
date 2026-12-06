package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// dartDeclPlace gives the function that turns the place where rivus declares a Dart function into the one of the ground truth. rivus declares a method
// that has annotations ("@override") at the first annotation; rivus-bench at the name of the method, on a later line. The function reads the files
// of the fixture (dir) and, when the line of the place starts with "@", moves the place to the first following line that does not (an annotation of
// one line; a place that is not at an annotation is as it was).
func dartDeclPlace(dir string) func(Pos) Pos {
	lines := map[string][]string{} // base name -> the lines of the file (nil: not readable)
	return func(p Pos) Pos {
		ls, ok := lines[p.File]
		if !ok {
			if b, err := os.ReadFile(filepath.Join(dir, filepath.Base(p.File))); err == nil {
				ls = strings.Split(string(b), "\n")
			}
			lines[p.File] = ls
		}
		line := p.Line
		for line >= 1 && line <= len(ls) && strings.HasPrefix(strings.TrimSpace(ls[line-1]), "@") {
			line++
		}
		if line == p.Line || line > len(ls) {
			return p
		}
		text := ls[line-1]
		return Pos{File: p.File, Line: line, Col: len(text) - len(strings.TrimLeft(text, " \t")) + 1}
	}
}

// dartProbeLabel is a probe of rivus-bench in the source of a fixture: p('fixture.dart:11:11 K.sum'). The label has the place of the declaration of the function.
var dartProbeLabel = regexp.MustCompile(`['"]([A-Za-z0-9_./-]+\.dart):(\d+):\d+ `)

// dartProbed gives the function that says whether a Dart function declared at a place has a probe: the files of the fixture (dir) have a label of a probe
// with that line. A declaration that has none (a constructor with no body, one that rivus makes for a class that has none: line 1, column 1) is not probed. A file that cannot be read says nothing.
func dartProbed(dir string) func(Pos) bool {
	labels := map[string]map[int]bool{} // base name -> the lines that a label names
	return func(p Pos) bool {
		file := filepath.Base(p.File)
		set, ok := labels[file]
		if !ok {
			if b, err := os.ReadFile(filepath.Join(dir, file)); err == nil {
				set = map[int]bool{}
				for _, m := range dartProbeLabel.FindAllStringSubmatch(string(b), -1) {
					if m[1] == file {
						n, _ := strconv.Atoi(m[2])
						set[n] = true
					}
				}
			}
			labels[file] = set
		}
		return set == nil || set[p.Line] // a file that is not read says nothing: the function is taken as probed
	}
}
