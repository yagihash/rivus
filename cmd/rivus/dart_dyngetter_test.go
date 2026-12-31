package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// testdata/dart/cases/dyngetter holds the reads and the writes of a member of a `dynamic` value: a function whose name ends
// in F has a flow that is found, one that ends in C has none.
func TestDartDynamicAccessors(t *testing.T) {
	t.Parallel()
	f := dartFixture(t, "dyngetter")
	names := regexp.MustCompile(`(?m)^(?:Future<void>|void) (\w+[FC])\(`).FindAllStringSubmatch(f.read(t, "lib.dart"), -1)
	if len(names) < 16 {
		t.Fatalf("the case functions were not found: %d", len(names))
	}
	// the case is the function that the flow starts in, or ends in (a setter, a getter that reads a source)
	seen := map[string]bool{}
	for _, fd := range f.analyze(t, nil).Findings {
		for _, fn := range []string{fd.Source.Func, fd.Sink.Func} {
			seen[fn[strings.LastIndex(fn, "#")+1:]] = true
		}
	}
	for _, m := range names {
		n := m[1]
		if want := strings.HasSuffix(n, "F"); seen[n] != want {
			t.Errorf("%s: finding %v, want %v", n, seen[n], want)
		}
	}
}

// A read (a write) of a member of a `dynamic` value calls at most 32 getters (setters) of the name: with 32 they are all
// followed, and with 33 none is, and the function that holds the read says so. Where the class of the receiver is known,
// only its getter counts.
func TestDartLimitNoteDynamicAccessors(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	for _, n := range []int{32, 33} {
		for i := range n {
			fmt.Fprintf(&b, "class G%d_%d { String get g%d => source(); set s%d(String v) { sink(v); } }\n", n, i, n, n)
		}
		fmt.Fprintf(&b, "void read%d(dynamic d) { sink(d.g%d as String); }\n", n, n)
		fmt.Fprintf(&b, "void write%d(dynamic d) { d.s%d = source(); }\n", n, n)
	}
	b.WriteString("void narrowed() { dynamic d = G33_0(); sink(d.g33 as String); }\n")
	r := dartLimitAnalyze(t, b.String())
	found := map[string]bool{}
	for _, f := range r.Findings {
		found[f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]] = true
		found[f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]] = true
	}
	noted := map[string]bool{}
	for _, u := range r.Uncertainties {
		if u.Kind == "depth_limit" && strings.HasPrefix(u.Detail, "candidate_limit: ") {
			noted[u.Func[strings.LastIndex(u.Func, "#")+1:]] = true
		}
	}
	for _, c := range []struct {
		fn            string
		found, noteIt bool
	}{{"read32", true, false}, {"write32", true, false}, {"read33", false, true}, {"write33", false, true}, {"narrowed", true, false}} {
		if found[c.fn] != c.found {
			t.Errorf("%s: finding %v, want %v", c.fn, found[c.fn], c.found)
		}
		if noted[c.fn] != c.noteIt {
			t.Errorf("%s: candidate_limit note %v, want %v", c.fn, noted[c.fn], c.noteIt)
		}
	}
}
