# index, graph, resolve: calls, and following the places you saw

`graph` answers about **calls** (who calls whom), **not the flow of values**. Whether a value reaches is for `analyze` and `query` (`references/analyze.md`). The answers of `graph` carry `"flows": "not_checked"`.

## index: save the call graph

```sh example
rivus index ./cases/hello
```

- `rivus index [flags] [packages]`: reads the code once and writes a database file to the user's cache (one per absolute path of `-C`). It writes nothing inside the analysed directory. `-db FILE` says where to write instead.
- When none of the Go packages could be read (a type error, or a `go` on PATH that is older than the module's `go.mod` / `go.work` asks for), no database file is written, by `index` or `analyze -db`, and the exit code is 4, as for an incomplete `analyze` (a file that was there before is left as it was; standard error says that it was not written). When only some could not be read, the file is written, the exit code stays 0 (with `-flow`, 4 as for `analyze`) and standard error names them: an answer from that file does not cover them. rivus reads with the toolchain that the `go` command switches to for the module (not with `-untrusted`), so an older `go` on PATH is enough where `go build` passes. Standard error also has a line naming both versions when a too old Go is why: put the newer `go` on PATH, or, when the line says rivus was built with an older Go, use a newer rivus.
- `-flow`: also runs the analysis (slow) and writes the findings and uncertainties to the database. A database without `-flow` holds the structure only (functions, calls, edges, places) and cannot answer a question about flows: `query -db` and `resolve -db` end with exit code 5 and say `this db has no flow layer: it was written with the structure layer only. Write it again with: rivus index -flow -db <file>`.
- An example that makes a database that answers flow questions too, and asks it (it needs a file to write with `-db`, so it is not run here):

```text
rivus index -flow -db g.db ./...
rivus query -db g.db -sink example.com/cases/lib.Sink
rivus graph callers -db g.db lib.Sink
```

- `analyze -db FILE` makes the same database (with the findings of that run). When you ask many times without reading the code again, use this database.

## graph: look up

```sh example
rivus graph info -C .
rivus graph callers -C . lib.Sink
rivus graph callees -C . --depth 2 cases/hello.Direct
rivus graph path -C . --from cases/hello.Direct --to lib.Sink
```

- The database is read from `-db <file>` or from the cache for `-C` (a file inside the analysed directory is not read). On every read, the input the database was made from (the source, the flags, the rules, and the versions of rivus, the IR and the layers) is compared with the current one. The comparison is made against `-C`, or, without it, the dir that the file recorded (for a file made with `-ir`, the IR it recorded). If they differ, it does not answer: it prints the list of differences on standard error and ends with exit code 6. If an old answer will do, add `-stale`: the answer's `snapshot` then has `stale: true` and `stale_reasons` (the answer is of the old input). When in doubt (the dir cannot be read, for one) it counts as old. `info` never refuses; with `-C` it reports `snapshot.fresh`.
- `query -db FILE` and `resolve -db FILE` (with `-bookmarks`) answer from a database made by `index -flow -db` or `analyze -db`, without reading the code again. They make the same check, and so does `models coverage -db FILE` (`references/models.md`). They refuse with exit code 6; with `-stale` the result carries `stale: true` and `stale_reasons`.
- `info`: what the file holds, when and from what it was made.
- `callers <target>`, `callees <target>`: the calling side and the called side. `--depth N`, `--limit K`. `--refs` adds the relations of holding or passing a function as a value (edges of kind `ref`). Calls of builtins (`len`, `append`) are left out and their number is in `omitted` (`--include-builtin` puts them in).
- `path --from <target> | --from-entry --to <target>`: up to K paths, shortest first. It takes the static calls only; if there is none, the dynamic ones; if none, the calls with more than 20 candidates (hubs); if none, a way through references. A path through a reference says `"relation": "calls+refs"` and `"certainty": "reference"`, and is not a call. `searched` says how far it looked.
- `impls <interface method>`: the functions that calls of the interface method may reach. `dispatchers <implementation>`: the calls through an interface or a function value that have the implementation among their candidates.
- `calls`: every call edge as JSON Lines (`rivus.calls/1`). `--include-deps` adds the dependencies. A line with `"implicit": true` is a callee that the call does not write: what a function with no body (the standard library) calls, in its own code, on what it was given (the `String` that `fmt.Println` calls, the function that `sort.Slice` calls). When something else may also be called (the type or the function value is not known), that call has one more line with `"unresolved": "implicit_callee_unknown"` (no `callee`). A call of a function value with no edge (`kind: "value"`, `candidates: 0`) carries the same "not followed" mark (`no_callee` means "followed, and no function is known as the callee", and is not put on a call of a function value; the same call never has two lines). A closure made and called on the spot (`go func(){…}()`, `defer func(){…}()`) is `kind: "static"`. The mark is also put, in Dart, on a call of a function value read from a field or a list (`r.h(ev)`): the callees that `analyze` followed with the function the caller passed come as lines with `"context": true` (edge kind `context`; in a database with the flow layer, which `index -flow -db` and `analyze -db` write; `references/grep-graph.md`). Dart's `Stream.listen` only registers the callback and does not call it, so `calls` has no line for the callback; it comes as a `ref` edge (`--refs`). The `add` of a `StreamController(sync: true)` gives its listeners as lines of `context`, at most four of them (when several `listen` calls give more in all, the `add` has no edge and carries `implicit_callee_unknown`; a `listen` whose callback alone may be more than four functions is not followed). In a database without the flow layer, `add` carries `implicit_callee_unknown`.
- `places <FILE>` (`-` for standard input): for many places found by grep or ast-grep, one `file:line` or `file:line:col` per line (lines and columns count from 1). `bundles` has one entry for each function: its `places` (with the calls of that function on each line) and its `code`. A line with several functions on it (a closure that begins or ends there) is in each of their bundles; the column picks among them only when a call begins at it. Every place is in a bundle or in `not_found` (with a `reason`). The code is quoted only when the file is the one the database was made from, else `code_omitted` says why (a changed file is answered only with `-stale`). A line that cannot be read as a place fails the whole input, with its line number.
- Narrowing: `--avoid <symbol>` (do not go through it), `--avoid-call <file:line:col>` (do not go through that one call), `--via <symbol>`, `--only-impl <type>`. The answer's `filters` lists what was given.

How to write a target: a function (`os/exec.Command`, `(*pkg.T).Method`; the front may be left out if no other function ends the same; if several do, the answer lists the candidates), `file:line:col` (the call at that position), `file:line`, `site:<id>` (a place of `rivus sites`). Under a `//line` directive the position may also be the one it gives (`parser.y:10` of a goyacc grammar; also in `places` and `--avoid-call`): a position of the code is taken first, the answer prints the positions of the code, and a line of the `.y` on which the graph has no code is not found.

A dynamic call (an interface, a function value) and an implicit edge have `kind` and `candidates` (the number of functions that may be reached). The `certainty` of a path that goes through an edge of `kind: "implicit"` (it shows in the steps of `path` and in `callers`/`callees`) is `uncertain`, not `certain` (`hub` if the candidates are many), because the callee is not written in the call. When `path` finds no way, `not_exhaustive_because.unresolved_calls` lists the calls it did not follow (with `not followed`). The `frontier` of `callees` has a `reason` for each call it stopped at: `too_many_candidates` (more than 3 candidates), `not_followed` (not followed; something else may be called), `no_callee` (followed, and the callee is not known; an interface call with 0 candidates is here too: "there is no callee" and "there is one and it is not known" cannot be told apart by this `reason`). When some call was not followed, `callers` says in a hint that the callers through it are not in the answer.

## resolve: find the place you saw, in the current code

`rivus resolve -bookmarks <file>` (`-` for standard input) finds where a site or a finding that rivus gave earlier (copied as it was) is in the current code. Use it to carry on the earlier result after the code moved. A bookmark has a `fingerprint`, so pass the output as it is (the very output of `analyze`, the very output of `sites`, or an array of them; one without `id` and `fingerprint` is an error). A site's ID (`s2:`) comes from the function, the symbol, the category and the content of the expression, and does not depend on the line or on the number of other sites. If a function is renamed it is another function, and the result is `unresolved` (`not_found`).

- The output's `schema_version` is `rivus.resolve/2` (the meaning of the status changed from `/1`: a call with the same structure and another expression is `changed`, not `rematched`, and a change of the body alone is `unchanged`, not `changed`). The output of an `analyze` with no `findings` and no `sites` is read as 0 bookmarks.
- The `status` of each bookmark: `unchanged` (the same call; if the line moved, the position in `current` says the new line), `changed` (a call at the same place, with the expression changed; compare the two snippets), `rematched` (there are several calls with the same expression, and it became another one), `ambiguous` (several candidates), `unresolved` (the reason is `not_found` or `not_analyzed`).
- The bookmark of a finding also says whether the flow is still there: `present`, `absent_now`, `not_evaluated`.
- `-db <file>`: answer from a saved database (`index -flow -db`, `analyze -db`); see `graph` above for exit codes 5 and 6.

The example of `resolve` needs a bookmark file, so it is not run here (it is not under test).
