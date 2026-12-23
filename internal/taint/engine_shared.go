package taint

import (
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/sg"
)

// The limits that stop the analysis of a function (Engine.degraded is a set of them). The work
// limit is the same on any machine; the other limits depend on the machine.
const (
	degBudget      uint8 = 1 << iota // Options.Budget: the number of elements added
	degFuncTimeout                   // Options.FuncTimeout: the time of one function
	degRunTimeout                    // Options.Timeout: the time of the whole run
	degMemoryStop                    // Options.MemoryStop: the memory of the run
)

// degradedDetail is the text of the uncertainty of a function that a limit stopped. A clock is
// said before the work limit: it is the one that makes the result depend on the machine.
func degradedDetail(why uint8, o Options) string {
	switch {
	case why&degFuncTimeout != 0:
		return "func_timeout: the analysis of this function used up its time (" + o.FuncTimeout.String() + ", -func-timeout) or the time that its repeated analyses may use; its summary may miss flows, and which flows depends on the load of the machine: the same run on a quieter one may find more"
	case why&degRunTimeout != 0:
		return "run_timeout: the time limit of the whole run (-timeout) was reached while this function was analysed; its summary may miss flows, and which flows depends on the load of the machine"
	case why&degMemoryStop != 0:
		return "memory_stop: the memory limit of the run (-stop-memory) was reached while this function was analysed; its summary may miss flows, and which flows depends on the machine"
	}
	return "budget: the analysis of this function added more than " + itoa(o.Budget) + " elements (the work limit); its summary may miss flows (the same on any machine)"
}

func (e *Engine) noteIdentityStore(in *sg.Instr) { e.identityStores.Store(in, struct{}{}) }

// sharedState is the evidence of a finding that goes through package variables (Finding.SharedState):
// for each variable (and path in it) the path read, the functions that wrote an element of the
// source of the finding there. It reads what the run left; it changes nothing.
func (e *Engine) sharedState(origin string, notes []*Uncertainty) []SharedState {
	type key struct {
		g    *sg.Value
		path string
	}
	var keys []key
	seen := map[key]bool{}
	for _, n := range notes {
		if n.Kind != KindGlobalVar || n.global == nil {
			continue
		}
		k := key{n.global, n.globalPath}
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return nil
	}
	var out []SharedState
	for _, k := range keys {
		flow := map[string]bool{}
		for p, em := range e.globals.writerFns[k.g] {
			if r, _, _ := pathMatch(k.path, p); r == relNone {
				continue
			}
			for el, fns := range em {
				if el.Kind != Real || el.Origin() != origin {
					continue
				}
				for _, fn := range fns {
					flow[fn] = true
				}
			}
		}
		st := SharedState{
			Place:   SharedPlace{Kind: "global", Name: k.g.Name},
			Path:    k.path,
			Writers: SharedWriters{Flow: len(flow), All: len(e.writersOf(k.g))},
			Readers: len(e.globals.readers_[k.g]),
		}
		for id := range flow {
			if fn := e.prog.ByID[id]; fn != nil && inTestFile(position(fn.Pos).File) {
				st.Writers.Test++
			}
		}
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Place.Name != out[j].Place.Name {
			return out[i].Place.Name < out[j].Place.Name
		}
		return out[i].Path < out[j].Path
	})
	return out
}

// inTestFile says, from the name of a file, that it is a test (Go, Dart; the directory of the tests of Dart and Rust).
func inTestFile(file string) bool {
	f := filepath.ToSlash(file)
	return strings.HasSuffix(f, "_test.go") || strings.HasSuffix(f, "_test.dart") ||
		strings.Contains(f, "/test/") || strings.HasPrefix(f, "test/") || strings.Contains(f, "/tests/") || strings.HasPrefix(f, "tests/")
}

// outLimitRecord is the record of the outputs of summaries that were widened (widen: more than maxOutElems
// elements, the parts of a parameter merged into the whole of it), with the number of functions and of outputs; nil
// when there is none. It reads the final summaries, so the list does not depend on the order or the time of the run.
func (e *Engine) outLimitRecord() (*Uncertainty, int, int) {
	var ids []string
	outputs := 0
	for fn, sum := range e.summaries {
		if sum != nil && sum.WidenedOutputs > 0 {
			ids = append(ids, e.funcID(fn))
			outputs += sum.WidenedOutputs
		}
	}
	if len(ids) == 0 {
		return nil, 0, 0
	}
	sort.Strings(ids)
	u := newUncertainty(KindDepthLimit, "out_limit: in "+itoa(len(ids))+" functions an output of the summary had more than "+itoa(maxOutElems)+
		" elements, and the parts of a parameter were merged into the whole of it: what is told apart in the code is not told apart here (merging adds flows and loses none; for parts left out before it, see out_trimmed)", "")
	u.Candidates = ids
	return u, len(ids), outputs
}

// outTrimmedRecord is the record of the outputs of final summaries that dropRepeatedParts dropped parts from and that
// still keep the shape of a whole parameter (a whole that was merged into one without a shape stands for the dropped
// parts); nil when there is none.
func (e *Engine) outTrimmedRecord() *Uncertainty {
	var ids []string
	for fn, sum := range e.summaries {
		if sum != nil && slices.ContainsFunc(sum.Outputs, Output.lostParts) {
			ids = append(ids, e.funcID(fn))
		}
	}
	if len(ids) == 0 {
		return nil
	}
	sort.Strings(ids)
	u := newUncertainty(KindDepthLimit, "out_trimmed: in "+itoa(len(ids))+" functions an output of the summary held parts of a parameter that go further "+
		"down than another part, and they were left out (a recursion that goes down into its parameter or does more with its own result than return it, or an output of more "+
		"than "+itoa(maxOutElems)+" elements): a flow from below such a part to another place of the output may be missed (fewer flows than there are)", "")
	u.Candidates = ids
	return u
}

// lostParts reports whether parts were dropped from the output with nothing left that stands for them.
func (o Output) lostParts() bool {
	return o.Trimmed && slices.ContainsFunc(o.Elems, func(oe OutElem) bool {
		return oe.E.Kind == Param && oe.E.Path() == "" && oe.KeepShape
	})
}
