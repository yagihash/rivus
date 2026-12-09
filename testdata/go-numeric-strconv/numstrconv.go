// Package numstrconv is a number that is written as a text and read back as a number (the port of rivus-bench's cfgreader), and the two halves of it.
// With -numeric-taint a number carries taint, and the formatting and the parsing of strconv carry it between a number and a text.
package numstrconv

import "strconv"

func SourceInt() int       { return 1 }
func SourceString() string { return "1" }
func SinkInt(n int)        {}
func SinkString(s string)  {}

// FormatFlows: the digits of a number are a text that holds it (line 14).
func FormatFlows() {
	SinkString(strconv.Itoa(SourceInt()))
}

// ParseFlows: a text that is read as a number gives a number that holds it (line 20).
func ParseFlows() {
	n, _ := strconv.Atoi(SourceString())
	SinkInt(n)
}

// RoundTrip: a number as a text in a line, read back as a number (line 27).
func RoundTrip() {
	line := "port = " + strconv.Itoa(SourceInt())
	n, _ := strconv.Atoi(line[7:])
	SinkInt(n)
}
