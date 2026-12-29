package taint

import (
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
)

// cpos has no room for the place that a //line directive gives, and few positions have one: its file number is then of
// one string that holds both. The string goes to the table of strings, not to a table of its own: every position
// passes here, and another package variable that all of them go into makes the analysis of rivus itself far larger.
//
// The string is NUL, the line, NUL, the column, NUL, the length of the file's name, NUL, and the two names. A name may
// hold any byte (a stream of the IR says what it likes), so a file's name with a NUL is stored this way too, and a
// stored name that does not start with one is the file's name as it is.

// packFile is the cpos.file of a position.
func packFile(p ir.Pos) strID {
	d := p.Directive
	if d == (ir.DirectivePos{}) && !strings.Contains(p.File, "\x00") {
		return intern(p.File)
	}
	return intern("\x00" + strconv.Itoa(d.Line) + "\x00" + strconv.Itoa(d.Column) + "\x00" + strconv.Itoa(len(p.File)) + "\x00" + p.File + d.File)
}

// unpackFile is the inverse of packFile.
func unpackFile(id strID) (file string, directive ir.DirectivePos) {
	s := id.str()
	rest, both := strings.CutPrefix(s, "\x00")
	if !both {
		return s, directive
	}
	line, rest, _ := strings.Cut(rest, "\x00")
	column, rest, _ := strings.Cut(rest, "\x00")
	length, names, _ := strings.Cut(rest, "\x00")
	// packFile wrote the three numbers
	n, _ := strconv.Atoi(length)
	directive.Line, _ = strconv.Atoi(line)
	directive.Column, _ = strconv.Atoi(column)
	directive.File = names[n:]
	return names[:n], directive
}
