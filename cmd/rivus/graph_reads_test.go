package main

import (
	"flag"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/graphdb"
)

// A question reads the key of the file once and does not count its rows: the counts are for "graph info", which prints them.
// Not parallel: graphdb.OnRead is one for the process.
func TestGraphQuestionReads(t *testing.T) {
	app, _ := graphProject(t)
	db := filepath.Join(app, "g.db")
	runIn(t, binary, app, nil, "index", "-db", "g.db", "./...")
	places := filepath.Join(t.TempDir(), "places")
	if err := os.WriteFile(places, []byte("main.go:1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		run  func() error
		want map[string]int
	}{
		{"callees", func() error { return runGraphQuery("callees", []string{"-db", db, "-C", app, "-stale", "main"}) }, map[string]int{"keyparts": 1}},
		{"places", func() error { return runGraphPlaces([]string{"-db", db, "-C", app, "-stale", places}) }, map[string]int{"keyparts": 1}},
		{"query -db", func() error {
			o := newAnalyzeOpts()
			fs := newFlagSet("query", flag.ContinueOnError)
			o.register(fs)
			_, err := checkDBFresh(fs, &o, db, true)
			return err
		}, map[string]int{"keyparts": 1}},
		{"info", func() error { return runGraphInfo([]string{"-db", db}) }, map[string]int{"counts": 1}},
		{"info -C", func() error { return runGraphInfo([]string{"-db", db, "-C", app}) }, map[string]int{"counts": 1, "keyparts": 1}},
	} {
		got := map[string]int{}
		graphdb.OnRead = func(what string) { got[what]++ }
		err := c.run()
		graphdb.OnRead = nil
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if !maps.Equal(got, c.want) {
			t.Errorf("%s: reads %v, want %v", c.name, got, c.want)
		}
	}
}
