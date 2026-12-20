// Package graphcheck measures how far the call graph that "rivus index" writes (the structure only) and the one that
// "rivus analyze -graph" writes (after the analysis) differ, and whether the graph shows what the analysis followed. It
// reads the outputs of the commands, it does not run them (cmd/rivus tests and scripts/driftcheck do).
//
// Five invariants, each counted as violations:
//
//   - same_calls: for the same input the calls of the index and of analyze -graph are the same (per call site: the
//     functions it may call, and whether it is left unresolved);
//   - hop_is_edge: every hop of the path of a finding from one function into another is an edge of the graph. A call step names
//     the function it calls ("call X"): the caller has an edge to X, and X reaches the function of the next step by edges (X is
//     a wrapper such as a bound method when it is not that function). A "call F (unmodeled)" step has no edge to ask for; the
//     hops left out so are counted (HopStats.Unmodeled). A call step whose callee the caller gives to Stream.listen is an edge too: the
//     graph holds that as a reference (listen registers the callback, the call is made where it runs), which Graph.Registers reads. A return hop is an edge when the caller reaches the callee, directly or
//     through the call hops that came down from the caller earlier in the same path;
//   - traced_in_calls: every function the analysis followed at a call of a function value is a candidate of that call in the
//     graph (a function that the call only lists as "found" is not an edge);
//   - flow_same_calls: the graph of "rivus index -flow -db" (the flow layer) and the one of "analyze -graph" have the same calls.
//     The structure-only index is allowed to differ from them (it says "not followed", not "no candidates"); two graphs with
//     the flow layer are not;
//   - structure_in_flow: a callee that the structure-only graph names at a call is a callee of the same call in the graph with the flow
//     layer. The structure layer may say less, never a function that the flow layer does not reach there (in Go it resolves function
//     values by itself, in internal/valuecalls, and the engine's answer is the other; Dart has no such resolver and Rust has the
//     narrowing, so any count here is a place where the two disagree).
//
// The goal is that every count is 0. Until then the counts are the recorded values, and they may not grow.
package graphcheck
