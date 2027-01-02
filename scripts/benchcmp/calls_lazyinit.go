package main

import "strings"

// intoInitializer says whether the edge e of a Dart graph is a call of an initializer function that the extractor made (`x$init`, which a read of a
// `late` variable calls). The name alone does not say it: a function of the fixture may be called `a$init`. A function that the code declares has a
// symbol and one that the extractor made has none (ir.Func.Symbol), so both are asked.
//
// Such an edge is the way from the read to what the initializer calls, not a call of the source: the ground truth has one line for the two hops (the
// read calls the function), which the edge inside the initializer stands for (sameStmtConvention). So it is never the edge of a line, and never extra.
func (e CallEdge) intoInitializer(lang string) bool {
	return lang == "dart" && e.Symbol == "" && strings.HasSuffix(e.CalleeID, "$init")
}

// splitInitializers parts the edges into the calls of initializer functions (intoInitializer) and the others, in their order.
func (r *CallResult) splitInitializers(lang string) (calls, inits []CallEdge) {
	for _, e := range r.Edges {
		if e.intoInitializer(lang) {
			inits = append(inits, e)
		} else {
			calls = append(calls, e)
		}
	}
	return calls, inits
}

// ranInitializers adds to ran the initializers that a read that ran calls: one from a function that ran, or at the site of a lazy-init line (a read
// that the ground truth saw). The edges inside them are then in the scope of the ground truth, as when the caller itself had the edge: the line
// takes the one of its callee, and another is extra. An initializer may read another, so it goes on until nothing is added.
func ranInitializers(truths []CallTruth, inits []CallEdge, cols bool, ran map[string]bool) {
	readRan := func(e CallEdge) bool {
		if ran[e.Caller] {
			return true
		}
		for _, t := range truths {
			if t.Kind == "lazy-init" && e.Site.at(t.Site, cols) {
				return true
			}
		}
		return false
	}
	for again := true; again; {
		again = false
		for _, e := range inits {
			if !ran[e.CalleeID] && readRan(e) {
				ran[e.CalleeID], again = true, true
			}
		}
	}
}
