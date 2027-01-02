package main

import "strings"

// intoInitializer says whether the edge e of a Dart graph is a call of an initializer function that the extractor made (`x$init`, which a read of a
// `late` variable calls). The name alone does not say it: a function of the fixture may be called `a$init`. A function that the code declares has a
// symbol and one that the extractor made has none (ir.Func.Symbol), so both are asked.
//
// Such an edge is the way from the read to what the initializer calls, not a call of the source: the ground truth has one line for the two hops (the
// read calls the function), which the edge inside the initializer stands for (sameStmtConvention). So it is never the edge of a line, and never extra.
func (e CallEdge) intoInitializer(lang string) bool {
	return e.Symbol == "" && initializerName(lang, e.CalleeID)
}

// initializerName says whether the id of a function is the one that an initializer function has.
func initializerName(lang, id string) bool { return lang == "dart" && strings.HasSuffix(id, "$init") }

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

// followInitializers adds to set the initializers that are called by one in set, or by an edge that start says is a beginning. An initializer may
// read another, so it goes on until nothing is added.
func followInitializers(inits []CallEdge, set map[string]bool, start func(CallEdge) bool) {
	for again := true; again; {
		again = false
		for _, e := range inits {
			if !set[e.CalleeID] && (set[e.Caller] || start(e)) {
				set[e.CalleeID], again = true, true
			}
		}
	}
}

// ranInitializers adds to ran the initializers that a read that ran calls: one from a function that ran, or at the site of a lazy-init line that ran
// (a read that the ground truth saw). The edges inside them are then in the scope of the ground truth, as when the caller itself had the edge: the
// line takes the one of its callee (see initializers.mayTake), and another is extra.
func ranInitializers(truths []CallTruth, inits []CallEdge, cols bool, ran map[string]bool) {
	followInitializers(inits, ran, func(e CallEdge) bool {
		for _, t := range truths {
			if t.Kind == "lazy-init" && t.observed() && e.Site.at(t.Site, cols) {
				return true
			}
		}
		return false
	})
}

// initializers is what the graph says of the initializer functions: the calls of them, and the ids that have the name of one and are functions of
// the code (they are called with a symbol).
type initializers struct {
	lang     string
	calls    []CallEdge
	declared map[string]bool
	cols     bool
}

func newInitializers(lang string, calls, inits []CallEdge, cols bool) initializers {
	declared := map[string]bool{}
	for _, e := range calls {
		if e.Symbol != "" {
			declared[e.CalleeID] = true
		}
	}
	return initializers{lang: lang, calls: inits, declared: declared, cols: cols}
}

// mayTake says whether the line may have the edge e. A lazy-init line has an edge from inside an initializer only when the read of the line leads
// to that initializer, directly or through others: with the call of the initializer lost at this read, the edge that another read reaches is not the
// line's, or the loss would not show.
func (in initializers) mayTake(t CallTruth, e CallEdge) bool {
	if t.Kind != "lazy-init" || !initializerName(in.lang, e.Caller) || in.declared[e.Caller] {
		return true
	}
	reached := map[string]bool{}
	followInitializers(in.calls, reached, func(c CallEdge) bool { return c.Site.at(t.Site, in.cols) })
	return reached[e.Caller]
}
