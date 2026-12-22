# Copy of the VTA of x/tools

A copy of `golang.org/x/tools/go/callgraph/vta`, BSD-3-Clause (`LICENSE`, `PATENTS`; the copyright lines of the files are kept).

**Copied from:** `golang.org/x/tools` v0.54.0.

**Why:** on large programs the call graph step of the Go front end takes time that is the square of the size of the program, and the places that do are inside this package and what it imports. They cannot be changed from outside. So far the code behaves as upstream does.

## What was copied

| here | upstream |
|---|---|
| `*.go` | `go/callgraph/vta` |
| `internal/trie` | `go/callgraph/vta/internal/trie` |
| `internal/chautil` | `go/callgraph/internal/chautil` |
| `internal/typeparams` | `internal/typeparams` (the core type and the type set) |
| `internal/moreiters` | `internal/moreiters` (`Every`) |

## What differs from upstream

- The import paths.
- Left out: the tests and `testdata` (they use packages of x/tools that cannot be imported), `copytermlist.go` and its `go:generate` line, and of the packages under `internal/` the files and functions that VTA does not use (`free.go`, `IsTypeParam`, `Deref`, `MustDeref`, the functions of `moreiters` but `Every`). `termlist.go` and `typeterm.go`, which upstream generates from the compiler, are whole.

`internal/callgraph.TestCopyOfVTACalleesAsUpstream` compares the callees of each call with those of the `vta` of the x/tools in `go.mod`.

## Moving to a newer x/tools

1. See what upstream changed: `diff -r` of the directories of the table between the version above and the new one, in the module cache.
2. Apply those changes here, keeping the differences listed above and the changes made in this copy.
3. Raise the version above and run `go test ./internal/callgraph/...`. A difference that the test finds and that a change of this copy did not mean to make is a mistake in the merge.
