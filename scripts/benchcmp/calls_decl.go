package main

import (
	"os"
	"path/filepath"
	"strings"
)

// dartDeclPlace gives the function that turns the place where rivus declares a Dart function into the one of the ground truth. rivus declares a method
// that has annotations ("@override") at the first annotation; rivus-bench at the name of the method, on a later line. The function reads the files
// of the fixture (dir) and, when the line of the place starts with "@", moves the place to the first following line that does not (an annotation of
// one line; a place that is not at an annotation is as it was).
func dartDeclPlace(dir string) func(Pos) Pos {
	return dartDeclMover(dir, func(t string) bool { return strings.HasPrefix(t, "@") })
}

// dartDeclMover is the reading and the moving that dartDeclPlace and dartProgDeclPlace share; skip says, of a trimmed line, whether the place moves past it.
func dartDeclMover(dir string, skip func(trimmed string) bool) func(Pos) Pos {
	lines := map[string][]string{} // the file (fileKey: a path below dir) -> its lines (nil: not readable)
	return func(p Pos) Pos {
		ls, ok := lines[p.File]
		if !ok {
			if b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p.File))); err == nil {
				ls = strings.Split(string(b), "\n")
			}
			lines[p.File] = ls
		}
		line := p.Line
		for line >= 1 && line <= len(ls) && skip(strings.TrimSpace(ls[line-1])) {
			line++
		}
		if line == p.Line || line > len(ls) {
			return p
		}
		text := ls[line-1]
		return Pos{File: p.File, Line: line, Col: len(text) - len(strings.TrimLeft(text, " \t")) + 1}
	}
}
