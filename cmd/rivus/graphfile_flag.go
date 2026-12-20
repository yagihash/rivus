package main

import (
	"flag"
	"fmt"
)

// graphFileFlag is -graph and its alias -db of the graph commands (graph info, calls, callers...): one value, so that either name
// reads the same file. Naming both with different files is an error, as it is for `index` and `analyze` (dbAlias).
type graphFileFlag struct {
	p    *string
	name string
}

func (f graphFileFlag) String() string {
	if f.p == nil {
		return ""
	}
	return *f.p
}

func (f graphFileFlag) Set(v string) error {
	if *f.p != "" && *f.p != v {
		return fmt.Errorf("-graph and -db are the same flag and name different files (%s, %s)", *f.p, v)
	}
	*f.p = v
	return nil
}

// registerGraphFile registers -graph and -db and returns the file they name.
func registerGraphFile(fs *flag.FlagSet) *string {
	p := new(string)
	fs.Var(graphFileFlag{p, "graph"}, "graph", "the graph file (default: the cache of -C)")
	fs.Var(graphFileFlag{p, "db"}, "db", "the same as -graph: the database file")
	return p
}
