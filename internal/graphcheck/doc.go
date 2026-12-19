// Package graphcheck measures how far the call graph that "rivus index" writes (the structure only) and the one that
// "rivus analyze -graph" writes (after the analysis) differ, and whether the graph shows what the analysis followed. It
// reads the outputs of the commands, it does not run them (cmd/rivus tests and scripts/driftcheck do).
//
// Five invariants, each counted as violations:
//
//   - same_calls: for the same input the calls of the index and of analyze -graph are the same (per call site: the
//     functions it may call, and whether it is left unresolved);
//   - hop_is_edge: every hop of the path of a finding from one function into another is an edge of the graph (a call hop
//     goes caller -> callee, a return hop goes from the callee back, so the edge is caller -> callee);
//   - traced_in_calls: every function the analysis followed at a call of a function value is a candidate of that call in the
//     graph (a function that the call only lists as "found" is not an edge);
//   - flow_same_calls: the graph of "rivus index -taint" (the flow layer) and the one of "analyze -graph" have the same calls.
//     The structure-only index is allowed to differ from them (it says "not followed", not "no candidates"); two graphs with
//     the flow layer are not;
//   - structure_in_flow: a callee that the structure-only graph names at a call is a callee of the same call in the graph with the flow
//     layer. The structure layer may say less, never a function that the flow layer does not reach there (in Go it resolves function
//     values by itself, in internal/valuecalls, and the engine's answer is the other; Dart has no such resolver and Rust has the
//     narrowing, so any count here is a place where the two disagree).
//
// The goal is that every count is 0. Until then the counts are the recorded values, and they may not grow.
package graphcheck
