package main

import "testing"

// A write that a callee cut to its depth, passed on by a function that only calls that callee, reaches what a closure that a
// list holds captured: the summaries keep the name that the cut dropped, also with an explicit -k, where the paths of no
// function are deeper than k.
func TestDartCutWritePassedOnReachesWhatAListedClosureCaptured(t *testing.T) {
	t.Parallel()
	const src = `typedef F = void Function(String);
class Seen { String val = ''; }
class FE { final String topic; F f; FE(this.topic, this.f); }
class FBus {
  final List<FE> subs = [];
  void sub(F f) { subs.add(FE('a', f)); }
  void go(String s) { for (final x in subs) { x.f(s); } }
}
class Hold { final Seen seen = Seen(); }
void direct(FBus b, String s) { b.go(s); }
void m2() { final b = FBus(); final seen = Seen(); b.sub((e) { seen.val = e; }); direct(b, source()); sink(seen.val); }
void m3() { final b = FBus(); final h = Hold(); b.sub((e) { h.seen.val = e; }); direct(b, source()); sink(h.seen.val); }
`
	for _, flags := range [][]string{nil, {"-k", "3"}, {"-k", "4"}} {
		r := dartLimitAnalyze(t, src, flags...)
		if !dartFound(r, "m2") {
			t.Errorf("%v: m2: no finding: the closure in the list writes the source to what it captured", flags)
		}
		// m3 writes into an object that the captured one holds. At the default depth the write is narrowed to the objects
		// whose own class has the field, so it is found only with -k, which narrows nothing.
		if len(flags) > 0 && !dartFound(r, "m3") {
			t.Errorf("%v: m3: no finding: the closure in the list writes the source to what its captured object holds", flags)
		}
	}
}
