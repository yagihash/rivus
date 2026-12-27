// Package lib is what the rules name: sources, and sinks whose argument is declared `any` or `string`.
package lib

type DB struct{ x int }

func (d *DB) Where(q any)     {}
func (d *DB) WhereS(q string) {}
func (d *DB) Note(q any)      {}
func (d *DB) NoteS(q string)  {}

func Src() string { return "" }
func SrcInt() int { return 0 }
func SrcAny() any { return nil }
