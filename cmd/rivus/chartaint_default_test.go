package main

import (
	"flag"
	"testing"
)

// -char-taint is on by default. A graph file records it always, and a record that has no -char-taint (a file made before it was the
// default) is taken as made without it, so that a question with -C does not hold it against an analysis that has the mark.
func TestCharTaintDefaultAndStoredRecord(t *testing.T) {
	parse := func(args ...string) *analyzeOpts {
		t.Helper()
		fs := flag.NewFlagSet("t", flag.ContinueOnError)
		o := withRun(analyzeOpts{})
		o.register(fs)
		if err := fs.Parse(args); err != nil {
			t.Fatal(err)
		}
		return o
	}
	if o := parse("-lang", "go"); !o.charTaint || o.charTaintSet || o.flagValues(nil)["char-taint"] != "true" {
		t.Errorf("default: charTaint=%v set=%v record=%q", o.charTaint, o.charTaintSet, o.flagValues(nil)["char-taint"])
	}
	if o := parse("-lang", "go", "-char-taint=false"); o.charTaint || o.flagValues(nil)["char-taint"] != "false" {
		t.Errorf("-char-taint=false: charTaint=%v record=%q", o.charTaint, o.flagValues(nil)["char-taint"])
	}
	if o := parse("-lang", "go", "-numeric-taint"); o.flagValues(nil)["char-taint"] != "false" {
		t.Errorf("-numeric-taint: the mark does nothing, so it is not recorded as on: %q", o.flagValues(nil)["char-taint"])
	}

	if o := parse("-lang", "dart"); o.flagValues(nil)["char-taint"] != "false" || o.charTaintOn(nil) {
		t.Errorf("Dart: the default is not changed: %q", o.flagValues(nil)["char-taint"])
	}
	if o := parse("-lang", "dart", "-char-taint"); !o.charTaintOn(nil) {
		t.Error("-char-taint given with Dart is followed (as before)")
	}

	adopt := func(stored map[string]string, args ...string) bool {
		t.Helper()
		fs := flag.NewFlagSet("t", flag.ContinueOnError)
		o := withRun(analyzeOpts{})
		o.register(fs)
		if err := fs.Parse(args); err != nil {
			t.Fatal(err)
		}
		adoptStoredFlags(fs, stored)
		return o.charTaint
	}
	if adopt(map[string]string{"lang": "go", "k": "3"}) {
		t.Error("a record without -char-taint (an older file) was taken as made with it")
	}
	if !adopt(map[string]string{"lang": "go", "char-taint": "true"}) {
		t.Error("a record with -char-taint=true was not taken")
	}
	if !adopt(map[string]string{"lang": "go"}, "-char-taint") {
		t.Error("the flag given by the person lost to the record")
	}
}
