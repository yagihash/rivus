package graphcheck

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// The invariants, as the names of the violations.
const (
	SameCalls     = "same_calls"
	HopIsEdge     = "hop_is_edge"
	TracedInCalls = "traced_in_calls"
	// FlowSameCalls: the graph of "rivus index -flow -db" (the flow layer) and the one of "rivus analyze -graph" have the same calls. Both are
	// written from what the analysis followed, so any difference is a second answer to the same question.
	FlowSameCalls = "flow_same_calls"
	// StructureInFlow: a callee that the structure-only graph names at a call is a callee of that call in the graph with the flow layer. The
	// structure layer may say less (it did not follow the call), never a function that the flow layer does not reach there: that would be
	// two answers to the same question (in Go the structure layer resolves function values by itself, in valuecalls).
	StructureInFlow = "structure_in_flow"
)

// Call is one line of "rivus graph calls".
type Call struct {
	Site       string `json:"site"`
	Caller     string `json:"caller"`
	Kind       string `json:"kind"`
	Candidates int    `json:"candidates"`
	Name       string `json:"name"`
	Callee     *struct {
		ID string `json:"id"`
	} `json:"callee"`
	Unresolved string `json:"unresolved"`
	Implicit   bool   `json:"implicit"`
	Context    bool   `json:"context"`
}

// Graph is the calls of a graph file.
type Graph struct {
	Calls []Call
	// edges: caller -> callee, for every line that names a callee
	edges map[string]map[string]bool
	// bySite: caller + "\x00" + line:col of the site -> the lines
	bySite map[string][]*Call
	// registered says which functions a function registers as callbacks (see Registers); nil: none are known
	registered func(caller string) map[string]bool
}

// SetRegistered gives the graph the callbacks that a function registers (Stream.listen: it keeps the function and calls it later, so
// the graph holds it as a reference, not as a call edge).
func (g *Graph) SetRegistered(f func(caller string) map[string]bool) { g.registered = f }

// Registers says that caller gives callee to a registration (a reference of the graph). A path of a finding goes through it as a
// "call callee" hop, though the graph has no call edge there: the call is made where the callback is run, not where it is registered.
func (g *Graph) Registers(caller, callee string) bool {
	return g.registered != nil && g.registered(caller)[callee]
}

// ParseCalls reads the output of "rivus graph calls" (JSON Lines).
func ParseCalls(out []byte) (*Graph, error) {
	g := &Graph{edges: map[string]map[string]bool{}, bySite: map[string][]*Call{}}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		ln := bytes.TrimSpace(sc.Bytes())
		if len(ln) == 0 {
			continue
		}
		var c Call
		if err := json.Unmarshal(ln, &c); err != nil {
			return nil, fmt.Errorf("graph calls: %v: %s", err, ln)
		}
		g.Calls = append(g.Calls, c)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	for i := range g.Calls {
		c := &g.Calls[i]
		if c.Callee != nil && c.Callee.ID != "" {
			m := g.edges[c.Caller]
			if m == nil {
				m = map[string]bool{}
				g.edges[c.Caller] = m
			}
			m[c.Callee.ID] = true
		}
		if c.Site != "" {
			k := c.Caller + "\x00" + lineCol(c.Site)
			g.bySite[k] = append(g.bySite[k], c)
		}
	}
	return g, nil
}

// lineCol is "line:col" of a site "file:line:col".
func lineCol(site string) string {
	i := strings.LastIndex(site, ":")
	if i < 0 {
		return site
	}
	j := strings.LastIndex(site[:i], ":")
	if j < 0 {
		return site
	}
	return site[j+1:]
}

// HasEdge says that the graph has a call from caller to callee.
func (g *Graph) HasEdge(caller, callee string) bool { return g.edges[caller][callee] }

// Reaches says that callee is caller itself, or is reached from it by calls of the graph (a wrapper such as a bound method
// or a closure stands between the function a step names and the function the path goes on in).
func (g *Graph) Reaches(from, to string) bool {
	if from == to {
		return true
	}
	seen := map[string]bool{from: true}
	queue := []string{from}
	for len(queue) > 0 {
		f := queue[0]
		queue = queue[1:]
		for c := range g.edges[f] {
			if c == to {
				return true
			}
			if !seen[c] {
				seen[c] = true
				queue = append(queue, c)
			}
		}
	}
	return false
}

// Violation is one violation, with the shape of the call it is on.
type Violation struct {
	Invariant string `json:"invariant"`
	Shape     string `json:"shape"`
	Detail    string `json:"detail"`
}

// siteState is what a graph says of one call site.
type siteState struct {
	kind       string
	callees    []string
	unresolved string
	// contextOnly: every callee of the site is an edge of the flow layer (Context), and there is at least one
	contextOnly bool
}

func (g *Graph) states() map[string]*siteState {
	out := map[string]*siteState{}
	for i := range g.Calls {
		c := &g.Calls[i]
		if c.Site == "" {
			continue
		}
		k := c.Caller + " " + c.Site
		s := out[k]
		if s == nil {
			s = &siteState{kind: c.Kind}
			out[k] = s
		}
		if c.Callee != nil && c.Callee.ID != "" {
			s.callees = append(s.callees, c.Callee.ID)
			if len(s.callees) == 1 {
				s.contextOnly = c.Context
			} else {
				s.contextOnly = s.contextOnly && c.Context
			}
		}
		if c.Unresolved != "" {
			s.unresolved = c.Unresolved
		}
	}
	for _, s := range out {
		sort.Strings(s.callees)
	}
	return out
}

// shapeOf names the shape of a call: its kind (from the index, or from analyze when the index has no such site).
func shapeOf(a, b *siteState) string {
	s := a
	if s == nil {
		s = b
	}
	return s.kind
}

// SameCallsViolations compares the calls of the index (structure only) with those of analyze -graph: a call site whose
// callees or whose "unresolved" differ is one violation, except a call that the index says it did not follow.
func SameCallsViolations(index, analyze *Graph) []Violation {
	return sameCalls(SameCalls, true, index, analyze)
}

// FlowSameCallsViolations compares the calls of "rivus index -flow -db" with those of analyze -graph.
func FlowSameCallsViolations(index, analyze *Graph) []Violation {
	return sameCalls(FlowSameCalls, false, index, analyze)
}

// sameCalls compares the calls of two graphs. With notFollowedOK, a call that the first graph leaves with no callee and the mark
// "not followed" (implicit_callee_unknown) is not a violation whatever the second says: a graph written without the analysis
// of the flow says it did not follow the call, and that is a true answer that the graph with the flow layer may refine. What it
// must not do is name a callee that the other graph does not have, or call it "no_candidates".
func sameCalls(invariant string, notFollowedOK bool, index, analyze *Graph) []Violation {
	ix, an := index.states(), analyze.states()
	keys := map[string]bool{}
	for k := range ix {
		keys[k] = true
	}
	for k := range an {
		keys[k] = true
	}
	var out []Violation
	for k := range keys {
		i, a := ix[k], an[k]
		var what string
		switch {
		case notFollowedOK && i != nil && a != nil && len(i.callees) == 0 && i.unresolved == "implicit_callee_unknown":
			continue
		case notFollowedOK && i == nil && a.contextOnly:
			// a site that only the flow layer has: a closure applied where it is made (assumed_call) is a call of a function value
			// there, and the structure does not know it
			continue
		case i == nil:
			what = "only in analyze"
		case a == nil:
			what = "only in index"
		case strings.Join(i.callees, ",") != strings.Join(a.callees, ","):
			what = fmt.Sprintf("callees differ: index %v, analyze %v", i.callees, a.callees)
		case i.unresolved != a.unresolved:
			what = fmt.Sprintf("unresolved differs: index %q, analyze %q", i.unresolved, a.unresolved)
		default:
			continue
		}
		out = append(out, Violation{invariant, shapeOf(i, a), k + ": " + what})
	}
	sortViolations(out)
	return out
}

// StructureInFlowViolations lists the call sites where the structure-only graph names a callee that the graph with the flow layer does not
// have at the same call. The shape is the kind of the call.
func StructureInFlowViolations(index, analyze *Graph) []Violation {
	ix, an := index.states(), analyze.states()
	var out []Violation
	for k, i := range ix {
		a := an[k]
		have := map[string]bool{}
		if a != nil {
			for _, c := range a.callees {
				have[c] = true
			}
		}
		for _, c := range i.callees {
			if !have[c] {
				out = append(out, Violation{StructureInFlow, i.kind, k + ": only the structure layer has " + c})
			}
		}
	}
	sortViolations(out)
	return out
}

// Step is a step of the path of a finding.
type Step struct {
	Func string `json:"func"`
	Desc string `json:"desc"`
}

type findingsDoc struct {
	Findings []struct {
		Paths []struct {
			Steps []Step `json:"steps"`
		} `json:"paths"`
	} `json:"findings"`
}

// HopStats counts the hops of the paths.
type HopStats struct {
	Findings int `json:"findings"`
	Paths    int `json:"paths"`
	// Hops are the steps that go from one function into another; Checked are those of them that are a call or a return
	// (the others, a store read by another function and the like, are not calls)
	Hops    int `json:"hops"`
	Checked int `json:"checked"`
	// Unmodeled are the call hops that were not checked: the step says "call F (unmodeled)", the call of a function that has no body
	// and no model, so the graph has no edge to ask for. Watch it: a rise is a place where the check stopped looking.
	Unmodeled int `json:"unmodeled"`
}

const unmodeledSuffix = " (unmodeled)"

// movedNote starts the note that "rivus analyze" appends to a call step it moved to the loop that runs a sync* generator
// (internal/taint/runsite_path.go); what is before it is the function that is called.
const movedNote = " (the body runs in this loop;"

// calledFunc is the function a "call X" step names, without a note that the step carries.
func calledFunc(desc string) string {
	x := strings.TrimPrefix(desc, "call ")
	if i := strings.Index(x, movedNote); i >= 0 {
		x = x[:i]
	}
	return x
}

// HopViolations checks that every call hop and return hop of the paths of the findings (the JSON of "rivus analyze")
// is an edge of the graph of analyze -graph. A call step names the function it calls ("call X"): the caller must have an edge
// to X, and X must reach the function of the next step by edges (X is a wrapper, a bound method or a closure, when it is not that
// function). A return hop is an edge when the callee is reached from the function it returns to, directly or through the call
// hops that came down from there earlier in the same path.
func HopViolations(findings []byte, analyze *Graph) ([]Violation, HopStats, error) {
	var d findingsDoc
	if err := json.Unmarshal(findings, &d); err != nil {
		return nil, HopStats{}, fmt.Errorf("findings: %v", err)
	}
	st := HopStats{Findings: len(d.Findings)}
	seen := map[string]bool{}
	var out []Violation
	report := func(shape, detail string) {
		if !seen[shape+detail] {
			seen[shape+detail] = true
			out = append(out, Violation{HopIsEdge, shape, detail})
		}
	}
	for _, f := range d.Findings {
		for _, p := range f.Paths {
			st.Paths++
			for i := 0; i+1 < len(p.Steps); i++ {
				a, b := p.Steps[i], p.Steps[i+1]
				if a.Func == b.Func {
					continue
				}
				st.Hops++
				switch {
				case strings.HasPrefix(a.Desc, "call "):
					st.Checked++
					if strings.HasSuffix(a.Desc, unmodeledSuffix) {
						st.Unmodeled++
						continue
					}
					x := calledFunc(a.Desc)
					switch {
					case !analyze.HasEdge(a.Func, x) && !analyze.Registers(a.Func, x):
						report("call", "no edge "+a.Func+" -> "+x)
					case !analyze.Reaches(x, b.Func):
						report("call", "no path "+x+" -> "+b.Func)
					}
				case a.Desc == "return":
					st.Checked++
					if analyze.HasEdge(b.Func, a.Func) || returnReached(p.Steps[:i], b.Func, a.Func, analyze) {
						continue
					}
					report("return", "no edge "+b.Func+" -> "+a.Func)
				}
			}
		}
	}
	sortViolations(out)
	return out, st, nil
}

// returnReached: a return from callee to caller whose call hop came down earlier in the same path (the nearest step of the caller
// that says "call X", with X reaching the callee by edges).
func returnReached(before []Step, caller, callee string, g *Graph) bool {
	for j := len(before) - 1; j >= 0; j-- {
		s := before[j]
		if s.Func == caller && strings.HasPrefix(s.Desc, "call ") && !strings.HasSuffix(s.Desc, unmodeledSuffix) {
			return g.Reaches(calledFunc(s.Desc), callee)
		}
	}
	return false
}

// TracedViolations checks that every function that the analysis followed at a call (the file of
// RIVUS_INTERNAL_TRACED_CALLS: caller, line:col, function; tab separated) is a candidate of that call in the graph. A
// function the call does not have as a line (a candidate, an implicit or a context callee) is a violation.
func TracedViolations(traced []byte, analyze *Graph) []Violation {
	var out []Violation
	for _, ln := range strings.Split(strings.TrimSpace(string(traced)), "\n") {
		if ln == "" {
			continue
		}
		f := strings.Split(ln, "\t")
		if len(f) != 3 {
			out = append(out, Violation{TracedInCalls, "malformed", ln})
			continue
		}
		caller, pos, callee := f[0], f[1], f[2]
		lines := analyze.bySite[caller+"\x00"+pos]
		shape, edge := "no_call", false
		for _, c := range lines {
			shape = "no_edge"
			if c.Callee != nil && c.Callee.ID == callee {
				edge = true
			}
		}
		if edge {
			continue
		}
		out = append(out, Violation{TracedInCalls, shape, fmt.Sprintf("%s %s -> %s", caller, pos, callee)})
	}
	sortViolations(out)
	return out
}

func sortViolations(vs []Violation) {
	sort.Slice(vs, func(i, j int) bool {
		if vs[i].Invariant != vs[j].Invariant {
			return vs[i].Invariant < vs[j].Invariant
		}
		if vs[i].Shape != vs[j].Shape {
			return vs[i].Shape < vs[j].Shape
		}
		return vs[i].Detail < vs[j].Detail
	})
}

// Counts is the number of violations of each invariant, and of each shape of it ("invariant/shape").
type Counts map[string]int

// Count tallies violations: the key "invariant" holds the total, "invariant/shape" the shape's.
func Count(vs []Violation) Counts {
	c := Counts{SameCalls: 0, HopIsEdge: 0, TracedInCalls: 0, FlowSameCalls: 0, StructureInFlow: 0}
	for _, v := range vs {
		c[v.Invariant]++
		c[v.Invariant+"/"+v.Shape]++
	}
	return c
}

// Add adds the counts of o.
func (c Counts) Add(o Counts) {
	for k, n := range o {
		c[k] += n
	}
}

// Exceeds lists the counts of c that are above the recorded values (a count with no recorded value is recorded as 0,
// unless it is a shape of an invariant: those are recorded too, so a new shape is an increase), and the ones that fell.
func (c Counts) Exceeds(recorded Counts) (up, down []string) {
	keys := map[string]bool{}
	for k := range c {
		keys[k] = true
	}
	for k := range recorded {
		keys[k] = true
	}
	var ks []string
	for k := range keys {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		switch {
		case c[k] > recorded[k]:
			up = append(up, fmt.Sprintf("%s: %d, recorded %d", k, c[k], recorded[k]))
		case c[k] < recorded[k]:
			down = append(down, fmt.Sprintf("%s: %d, recorded %d", k, c[k], recorded[k]))
		}
	}
	return up, down
}
