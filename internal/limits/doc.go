// Package limits lists the limits of rivus that cut off candidates, elements, paths or depth, and says for each what
// happens past it: whether a flow can be lost, and whether the result then says so. The list is table_test.go; the
// tests beside it fail when a limit is added without a row. It has no code of its own: a limit stays where it is used.
//
// The classes of a row:
//
//   - a: past the limit the result is coarser (more flows, or a kind of note that was there already); no flow is lost.
//   - b: a flow can be lost, and a note says so.
//   - c: a flow can be lost, and no note says that it was.
//   - d: only what is shown, or only time and memory; no finding depends on it.
package limits
