package main

import (
	"os"
	"path/filepath"
	"strings"
)

// dartCallCol gives the column where rivus reports a source or a sink of a Dart program, from the place of the ground truth. The truth points at the start of
// the call (`sourceString('s-data')`), rivus at its opening parenthesis, so the column is the truth's plus the length of the name. A program that has
// two sources on a line (`Msg(sourceString('s-data'), source('s-n'))`) is told apart by it: by the line alone, the finding of one is taken for the
// finding of the other. dir is the program's directory of rivus-bench. A place that is not a name followed by `(` (or is on the first line, where the
// copy of the program has the import put in front) gives 0: it is compared by its line, as before.
func dartCallCol(dir string) func(Pos) int {
	lines := map[string][]string{}
	return func(p Pos) int {
		if p.Col <= 0 || p.Line <= 1 {
			return 0
		}
		ls, ok := lines[p.File]
		if !ok {
			if b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p.File))); err == nil {
				ls = strings.Split(string(b), "\n")
			}
			lines[p.File] = ls
		}
		if p.Line > len(ls) || p.Col > len(ls[p.Line-1]) {
			return 0
		}
		text := ls[p.Line-1][p.Col-1:]
		n := 0
		for n < len(text) && (text[n] == '_' || text[n] >= 'a' && text[n] <= 'z' || text[n] >= 'A' && text[n] <= 'Z' || n > 0 && text[n] >= '0' && text[n] <= '9') {
			n++
		}
		if n == 0 || n >= len(text) || text[n] != '(' {
			return 0
		}
		return p.Col + n
	}
}
