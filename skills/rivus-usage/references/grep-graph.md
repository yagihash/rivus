# Find a place with grep, and follow it to the sources and sinks with graph

When some place in the code worries you (what calls this function, does this call go to a dangerous place), before analysing everything, find the place with grep, follow the calls with `graph`, and if needed check with `analyze` whether a value flows.

1. **Find it with grep**: look for the function name or the line of the call with `rg` or `grep`. This is not a command of rivus. Note the function name (and `file:line` if you have it).
2. **Read once with `rivus index`**: it reads the code once and saves the call graph. After that `graph` only looks it up and is fast. When you fix the code, run `index` again (if it is old, `snapshot.fresh` is false and a warning is printed on standard error).
3. **Follow with `graph`**: take the function found with grep as the target, and look up its callers and callees.
4. **Check with `analyze` whether a value flows**: the answer of `graph` is `"flows": "not_checked"`, that is, calls and not the flow of values. Even where there is a path, a value does not necessarily reach, and even where there is none (function values, reflection, calls from a framework), it does not necessarily fail to reach.

```sh example
rivus index ./cases/stdcalls
rivus graph callers -C . lib.Sink
rivus graph callers -C . --depth 2 lib.Sink
rivus graph path -C . --from cases/stdcalls.Fmt --to lib.Sink
```

- A target may be just the end of the name found with grep (`lib.Sink`). If another function ends the same, the answer lists the candidates. `file:line:col` and `file:line` (the position in grep's output) can also be a target.
- Follow the callers upward with `callers --depth N`, the callees downward with `callees`, and get the path between two points with `path --from <a> --to <b>`. Ask `path` whether there is a path from an entry (a function that has a source) to a sink.
- When a path is found, compare the functions on it with the result of grep, to narrow down what to read.

## Moving on to analyze

When a path was found, or when none could be drawn but you are still worried, check whether a value flows. First get a hold of the matches of sources and sinks with `sites`, then narrow `analyze` by category.

```sh example
rivus sites -rules rules.yaml -rules rules.rules.yaml -role sink ./cases/stdcalls
rivus analyze -rules rules.yaml -rules rules.rules.yaml -categories test -detail summary ./cases/stdcalls
```

- `sites` does no analysis, so it is fast. See whether the place found with grep matches a rule of a sink or a source.
- `analyze -categories <name>` prints only the findings of the kind you want to see (the analysis is the same). The name of the category is the value of `category` in `sites`.
- If no finding comes out, before saying "none", read `uncertainties` and `summary` (`references/output.md`).

## Watch for the differences between graph and analyze

What the Go standard library calls, in its own code, on what it was given (the `String()` and `Error()` that `fmt` calls, the `Is` and `Unwrap` that `errors.Is` calls, the `Less` that `sort.Sort` calls, the function given to `sort.Slice`, and so on) is not written in the call. `graph` and `analyze` read the same table, and both see these callees.

- The edge in `graph` gets `"kind": "implicit"` and `candidates`. The `certainty` of a path through such an edge is `uncertain` (`hub` if the candidates are many), and never `certain`. The path from `Fmt` to `lib.Sink` in the example above is one (`fmt.Println` calls `String()`).
- In `rivus graph calls`, the line gets `"implicit": true`. When the type or the function value is not known and something else may be called, the call gets one more line with `"unresolved": "implicit_callee_unknown"` (no `callee`). A `path` that finds no way prints this in `not_exhaustive_because.unresolved_calls`. Before saying there is no path, look at `calls` too.
- In `analyze`, a value reaches a sink inside these callees, and a finding comes out. What could not be solved is said as an uncertainty (`implicit_callee_unknown`, `dynamic_dispatch` and so on; `references/output.md`).
- The callbacks of the Dart core library (`forEach`, `map`, `where`, `List.sort` and so on) show in `graph` as edges to closures, tear-offs and constructors. The edge is `"kind": "implicit"` and the line of `calls` is `"implicit": true`, the same marks as for Go's `fmt` and the like. The edges are made from the rows of `calls` of the built-in models (the same table that `analyze` reads). When the function value passed cannot be decided as one (an argument, a field, several candidates), the edge is not dropped silently: the call gets a line with `"unresolved": "implicit_callee_unknown"`. A function with no body and no model (a function of the core library with no row, such as `Map.updateAll`, also where code that is read implements it too) is read as `analyze` reads it: each function value given to it is taken to be called, and has the same edge (or the same line, when it cannot be told which function it is).
- In Dart, when a function calls a function value that it read from a field or a list of an object given to it (`saved()`, `r.h(ev)`, `next(ev)`), `analyze` analyses the called function again with the function that the caller passed, and follows the value into that function. This callee is a callee only when the caller passes it, so it comes as an edge of kind `context` (the line of `calls` is `"context": true`; in a database with the flow layer, made by `rivus index -flow -db` or `analyze -db`). `callers` and `path` follow this edge too, and treat it as an uncertain edge (not every caller calls it). That call also gets a line with `"unresolved": "implicit_callee_unknown"` (no `callee`), since something else may be called. How to read it: **an edge of `context` is the callee when the caller passed that function, and not every case of the call. A database with the structure only (a graph with no flow layer; `layers` of `graph info` has no `flow`) has no `context` edges, and says that call is "not followed". Do not read it as there being no path: write it again with `rivus index -flow -db`.**
- Dart's `Stream.listen`: passing a callback is "registering", not a call made on the spot. `calls` has no edge for the callback; it comes as a `ref` edge (`ref_kind: arg`, `via_callee: dart:async#Stream.listen`; `callees --refs`, `path --refs`). With `StreamController(sync: true)`, when `analyze` follows the controller through the flow of values and knows it is the same, it adds an edge of `context` to the listener on the `add` call. In a database with no flow layer (made by `index` alone), the `add` call is not followed, so it gets `"unresolved": "implicit_callee_unknown"` (not "no callee"). When several `listen` calls give more than four functions in all, the `add` has no edge and carries `"unresolved": "implicit_callee_unknown"`. An `add` for which it is not known whether it is the same controller has no edge even with the flow layer.
- The return value of the called side flows, in `analyze`, into the result of the calling side. In Go, the return values of the `String()`, `Error()` and `GoString()` that `fmt` calls go into the result of `Sprint*`, `Errorf` and `Append*`, the destination written by `Fprint*`, and the result of `errors.Unwrap` (if the result of a `String()` that returns a source reaches a sink, a finding comes out). In Dart, the return value of the `t.toString()` that the interpolation `'x ${t}'` calls goes into the interpolated text. The value `t` itself goes into the text as well (so a field that `toString()` does not return is reported too), unless every class that `t` may be is one of the project whose `toString()`s are all `Object`'s or read. Those whose return value does not go into the result (`errors.Is` and `errors.As` give a bool and a pointer, `sort.*`, and `fmt.Print*` with no result) do not use the return value.

```sh example
rivus analyze -rules rules.yaml -rules rules.rules.yaml -categories test -detail summary ./cases/stdcallsret
```

- The differences that remain: `graph` has only the edges and says nothing of the flow of values (`"flows": "not_checked"`). Where the callee cannot be decided, `graph` says `implicit_callee_unknown` and `analyze` says an uncertainty (`implicit_callee_unknown`, `dynamic_dispatch`); neither reads the lack of a path or a finding as "does not reach". A finding of `analyze` may not come out even with an edge in `graph` (the value does not reach the callee, the type cannot be decided, and so on). Then read the `uncertainties` of `analyze`.
