package main

import (
	"context"
	"database/sql"

	"rivuslab/lab"
)

// first keeps the first of two results.
func first[A, B any](a A, _ B) A { return a }

func main() {
	lab.SinkAny(first((&sql.Conn{}).ExecContext(context.Background(), "SELECT 1 WHERE a = ?", lab.Source())))
}
