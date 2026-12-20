package main

import (
	"database/sql"

	"rivuslab/lab"
)

// first keeps the first of two results.
func first[A, B any](a A, _ B) A { return a }

func main() {
	lab.SinkAny(first((&sql.Stmt{}).Exec(lab.Source())))
}
