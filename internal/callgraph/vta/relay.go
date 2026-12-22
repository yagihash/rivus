package vta

// Relay nodes and the order of the resolved callees: what this copy adds so
// that a program with many calls of one type and many candidates for them does
// not take time that is the square of its size. Only the first run uses them,
// whose candidates are the lists of chautil.LazyCallees, one list shared by all
// the calls of a signature, or of an interface method.

import (
	"fmt"
	"go/types"
	"slices"

	"golang.org/x/tools/go/ssa"
)

// relayAbove is the number of candidates above which a call goes through relay
// nodes.
const relayAbove = 32

type relayKind uint8

const (
	relayArg    relayKind = iota // the arguments of the calls to the parameters
	relayRef                     // the reference parameters back to the arguments
	relayResult                  // the results of the callees to the calls
)

// relay node stands between the N calls that share a list of candidates and the
// N candidates: N+N edges in place of N*N. It has no type of its own, so it
// adds none: what reaches a node through it is what reached it by the edges it
// replaces. That holds because each call of the group would have had an edge
// with every candidate.
type relay struct {
	group **ssa.Function // the first element of the shared list of candidates
	kind  relayKind
	index int // of the parameter (the receiver is 0) or of the result
}

func (r relay) Type() types.Type {
	return nil
}

func (r relay) String() string {
	return fmt.Sprintf("Relay(%d, %d)", r.kind, r.index)
}

// relayCall adds the flows that addArgumentFlows and call add for each of fns,
// through the relay nodes of fns.
func (b *builder) relayCall(c ssa.CallInstruction, fns []*ssa.Function) {
	group := &fns[0]
	cc := c.Common()

	offset := 0
	if cc.Method != nil {
		offset = 1
		// The receiver, for named function types only (see addArgumentFlows).
		to := relay{group: group, kind: relayArg, index: 0}
		if b.relaySide(to, func() bool {
			used := false
			for _, f := range fns {
				if len(f.Params) > 0 && isFunction(f.Params[0].Type()) {
					b.addInFlowEdge(to, b.nodeFromVal(f.Params[0]))
					used = true
				}
			}
			return used
		}) {
			b.addInFlowEdge(b.nodeFromVal(cc.Value), to)
		}
	}

	for i, v := range cc.Args {
		j := i + offset
		to := relay{group: group, kind: relayArg, index: j}
		if b.relaySide(to, func() bool {
			used := false
			for _, f := range fns {
				if j >= len(f.Params) {
					continue
				}
				if p := b.nodeFromVal(f.Params[j]); hasInFlow(p) {
					b.addInFlowEdge(to, p)
					used = true
				}
			}
			return used
		}) {
			b.addInFlowEdge(b.nodeFromVal(v), to)
		}

		// The way back, when the parameter and the argument can alias.
		arg := b.nodeFromVal(v)
		if !isReferenceNode(arg) || !hasInFlow(arg) {
			continue
		}
		from := relay{group: group, kind: relayRef, index: j}
		if b.relaySide(from, func() bool {
			used := false
			for _, f := range fns {
				if j >= len(f.Params) {
					continue
				}
				if p := b.nodeFromVal(f.Params[j]); isReferenceNode(p) {
					b.addInFlowEdge(p, from)
					used = true
				}
			}
			return used
		}) {
			b.addInFlowEdge(from, arg)
		}
	}

	site, ok := c.(ssa.Value)
	if !ok {
		return // go or defer
	}
	results := fns[0].Signature.Results()
	for i := range results.Len() {
		var dest node
		if results.Len() == 1 {
			dest = b.nodeFromVal(site)
		} else {
			dest = indexedLocal{val: site, typ: site.Type().(*types.Tuple).At(i).Type(), index: i}
		}
		if !hasInFlow(dest) {
			continue
		}
		from := relay{group: group, kind: relayResult, index: i}
		b.relaySide(from, func() bool {
			for _, f := range fns {
				b.addInFlowEdge(resultVar{f: f, index: i}, from)
			}
			return true
		})
		b.addInFlowEdge(from, dest)
	}
}

// relaySide adds the edges between r and the candidates the first time it is
// asked for r, and says whether there are any.
func (b *builder) relaySide(r relay, add func() bool) bool {
	used, ok := b.relays[r]
	if !ok {
		used = add()
		if b.relays == nil {
			b.relays = make(map[relay]bool)
		}
		b.relays[r] = used
	}
	return used
}

// candidateOrder maps the functions of a list of candidates to their position,
// for each list it was asked about.
type candidateOrder map[**ssa.Function]map[*ssa.Function]int

// pick returns the functions of resolved that are in fns, in the order of fns,
// without going over fns after the first time.
func (o candidateOrder) pick(fns []*ssa.Function, resolved map[*ssa.Function]empty) []*ssa.Function {
	at, ok := o[&fns[0]]
	if !ok {
		at = make(map[*ssa.Function]int, len(fns))
		for i, f := range fns {
			at[f] = i
		}
		o[&fns[0]] = at
	}
	var found []int
	for f := range resolved {
		if i, ok := at[f]; ok {
			found = append(found, i)
		}
	}
	slices.Sort(found)
	var res []*ssa.Function
	for _, i := range found {
		res = append(res, fns[i])
	}
	return res
}
