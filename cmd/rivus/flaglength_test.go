package main

import (
	"flag"
	"testing"
)

// maxFlagUsage is the longest description of a flag: -h is read whole, often, so a description says what the flag does, the form of
// its value and its default, and no more. The rest is in skills/rivus-usage/references/flags.md.
const maxFlagUsage = 160

// longFlagUsage are the flags ("command -flag") whose descriptions are not yet cut to maxFlagUsage. Nothing is added to it.
var longFlagUsage = map[string]bool{
	"analyze -batch":                  true,
	"analyze -categories":             true,
	"analyze -db":                     true,
	"analyze -skip-categories":        true,
	"cache clean -older-than":         true,
	"debug extract -allow-fetch-host": true,
	"graph callers -avoid-call":       true,
	"graph callers -only-impl":        true,
	"graph callers -refs":             true,
	"graph callees -avoid-call":       true,
	"graph callees -only-impl":        true,
	"graph callees -refs":             true,
	"graph impls -avoid-call":         true,
	"graph impls -only-impl":          true,
	"graph impls -refs":               true,
	"graph dispatchers -avoid-call":   true,
	"graph dispatchers -only-impl":    true,
	"graph dispatchers -refs":         true,
	"graph path -avoid-call":          true,
	"graph path -only-impl":           true,
	"graph path -refs":                true,
	"setup dart -source":              true,
	"setup rust -source":              true,
	"version -expected-hash":          true,
	"version -unsafe-host-exec":       true,
}

func TestFlagUsageLength(t *testing.T) {
	t.Parallel()
	listed := map[string]bool{}
	checked := 0
	var walk func(prefix string, cs []*command)
	walk = func(prefix string, cs []*command) {
		for _, c := range cs {
			name := prefix + c.name
			walk(name+" ", c.sub)
			if c.flags == nil {
				continue
			}
			fs := flag.NewFlagSet(c.name, flag.ContinueOnError)
			c.flags(fs)
			fs.VisitAll(func(f *flag.Flag) {
				checked++
				key := name + " -" + f.Name
				n := len([]rune(f.Usage))
				switch {
				case longFlagUsage[key]:
					listed[key] = true
					if n <= maxFlagUsage {
						t.Errorf("%s is short enough now: take it out of longFlagUsage", key)
					}
				case n > maxFlagUsage:
					t.Errorf("%s: the description is %d characters, at most %d (put the details in skills/rivus-usage/references/flags.md)", key, n, maxFlagUsage)
				}
			})
		}
	}
	walk("", commands)
	if checked == 0 {
		t.Fatal("no flag was checked")
	}
	for key := range longFlagUsage {
		if !listed[key] {
			t.Errorf("longFlagUsage names %s, which is not a flag", key)
		}
	}
}
