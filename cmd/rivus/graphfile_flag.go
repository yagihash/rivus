package main

import "flag"

// registerGraphFile registers -db, the database file of the graph commands (graph info, calls, callers...), and returns it.
func registerGraphFile(fs *flag.FlagSet) *string {
	return fs.String("db", "", "the database file (default: the cache of -C)")
}
