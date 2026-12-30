package graphdb

import (
	"database/sql"
	"strings"
	"sync"
)

// conn is the connection of a file opened for reading. It keeps each statement it prepared, by its text, so that a search that
// asks the same thing of every function parses it once. The texts have to be a set that does not grow with the file or with the
// question: a value goes in an argument, and a list of them goes through inArgs.
//
// The pool holds one connection (see Open), so, as with statements that are not kept, the rows of one are closed before the
// next one is run.
type conn struct {
	pool  *sql.DB
	mu    sync.Mutex
	stmts map[string]*sql.Stmt
	// prepared counts the statements that were prepared.
	prepared int
}

func newConn(pool *sql.DB) *conn { return &conn{pool: pool, stmts: map[string]*sql.Stmt{}} }

// prepare is the one place that makes a statement.
func (c *conn) prepare(query string) (*sql.Stmt, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.stmts[query]; ok {
		return s, nil
	}
	s, err := c.pool.Prepare(query)
	if err != nil {
		return nil, err
	}
	c.prepared++
	c.stmts[query] = s
	return s, nil
}

func (c *conn) Query(query string, args ...any) (*sql.Rows, error) {
	s, err := c.prepare(query)
	if err != nil {
		return nil, err
	}
	return s.Query(args...)
}

type row interface{ Scan(dest ...any) error }

type failedRow struct{ err error }

func (r failedRow) Scan(...any) error { return r.err }

func (c *conn) QueryRow(query string, args ...any) row {
	s, err := c.prepare(query)
	if err != nil {
		return failedRow{err}
	}
	return s.QueryRow(args...)
}

func (c *conn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var first error
	for _, s := range c.stmts {
		if err := s.Close(); err != nil && first == nil {
			first = err
		}
	}
	clear(c.stmts)
	if err := c.pool.Close(); err != nil && first == nil {
		first = err
	}
	return first
}

// Prepared is the number of statements that were prepared since the file was opened.
func (d *DB) Prepared() int {
	d.db.mu.Lock()
	defer d.db.mu.Unlock()
	return d.db.prepared
}

// inChunk is the most values one "IN (...)" list takes.
const inChunk = 400

// inSizes are the lengths an "IN (...)" list is brought to, so that lists of any length make a few texts.
var inSizes = [...]int{1, 4, 16, 64, inChunk}

// inArgs is the placeholders and the arguments of an "IN (...)" of the ids (1 to inChunk of them), at one of inSizes: the last id
// fills the rest, which does not change what is in the set.
func inArgs(ids []int64) (string, []any) {
	n := inChunk
	for _, size := range inSizes {
		if len(ids) <= size {
			n = size
			break
		}
	}
	args := make([]any, n)
	for i := range args {
		args[i] = ids[min(i, len(ids)-1)]
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ","), args
}
