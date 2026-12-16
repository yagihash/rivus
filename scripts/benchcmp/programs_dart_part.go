package main

import (
	"bytes"
	"regexp"
)

// dartPartOf matches the `part of` directive at the start of a file, after blank lines, `//` comments and block comments (the generated
// code starts with a comment such as "// Code generated ... DO NOT EDIT.").
var dartPartOf = regexp.MustCompile(`^(?:\s|//[^\n]*\n|/\*(?s:.*?)\*/)*part\s+of\b`)

// dartIsPart says whether a Dart file is a part of a library (its first directive is `part of`). A part can have no other directive, so the
// import that benchcmp puts in front of the files of a program is not written to it.
func dartIsPart(src []byte) bool {
	return dartPartOf.Match(bytes.TrimPrefix(src, []byte("\xef\xbb\xbf")))
}
