package main

import (
	"path/filepath"
	"testing"
)

// "rivus graph calls" lists the callees of a call of what was received from a channel by a range over it or with ok.
func TestGoGraphCallsReceivedByRangeAndOK(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/recv\n\ngo 1.22\n")
	write(t, filepath.Join(dir, "main.go"), `package main

type job interface{ run() }
type impl struct{}

func (impl) run() {}

func ranged(c chan func(), d chan job) {
	for f := range c {
		f()
	}
	for j := range d {
		j.run()
	}
}

func withOK(c chan func(), d chan job) {
	if f, ok := <-c; ok {
		f()
	}
	if j, ok := <-d; ok {
		j.run()
	}
}

func main() {
	c, d := make(chan func(), 1), make(chan job, 1)
	c <- func() {}
	d <- impl{}
	ranged(c, d)
	withOK(c, d)
}
`)
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-lang", "go", "-db", db, "-C", dir, "./...")
	got := map[string]string{}
	for _, l := range parseCalls(t, runIn(t, binary, dir, nil, "graph", "calls", "-db", db)) {
		if (l.Kind == "value" || l.Kind == "interface") && l.Callee != nil {
			got[l.Caller+" "+l.Kind] += l.Callee.ID + " "
		}
	}
	for _, fn := range []string{"ranged", "withOK"} {
		caller := "example.com/recv." + fn
		for kind, want := range map[string]string{"value": "example.com/recv.main$1 ", "interface": "(example.com/recv.impl).run "} {
			if g := got[caller+" "+kind]; g != want {
				t.Errorf("%s: callees of the %s call %q, want %q", fn, kind, g, want)
			}
		}
	}
}
