# zoo: cases of one shape each, with answers that a run backs

The design document (`docs/DESIGN-zoo.md`) was removed from the repository together with `docs/` (4f277a8f); this is how to work with what is built
(stage 1: Go, `bench/zoo-go`; stage 2: Dart, `bench/zoo-dart`, see the last section; stage 4: Rust, `bench/zoo-rust`, the section "Rust" at the end; all three follow the same `spec.json`).

**The answer is what the case does when it runs, not what rivus says.** A source returns a marker; a sink
records what it got and does nothing else. The three runs of the cases (`TestZooExecGo`) say whether the
dangerous part of the marker reached each sink, and `TestZooTruthGo` holds the annotations to that. When
rivus disagrees with an annotation, the annotation stays and the case gets `@miss` or `@fp` (a ratchet: the test
fails the day rivus agrees, and the mark is to be removed). **Never change an annotation to what rivus says.**

## Files

| file | what |
| --- | --- |
| `bench/zoo/spec.json` | the marker, the dangers of both variants, the judgement of "reached" of each class, the probes. Every language copies it into constants and checks them against this file |
| `bench/zoo-go/mark` | what the cases call: `Src`, `SrcBytes`, `NewIn` (a parameter-type source), `SinkCmd`/`SinkCmdBytes`/`SinkSQL`/`SinkHTML`/`SinkPath(base, s)`/`SinkAny` (structs and containers only), `CleanCmd` ..., `Case`. `mark.go` is what rivus reads: declarations with empty bodies. `mark_exec.go` (`-tags zooexec`) records |
| `bench/zoo-go/rules.yaml` | the meaning of `mark` for rivus: public rules only |
| `bench/zoo-go/cells/<family>/<shape>/` | one cell = one package = three cases |
| `bench/zoo-go/cmd/observe` | the harness (`-tags zooexec -cover`); `imports.go` lists every cell (the test checks it) |
| `bench/zoo-go/pure`, `cmd/pure` | calls the `pure` rows of the built-in model with the marker (R-03) |
| `cmd/rivus/zoo_*_test.go` | `TestZooExecGo`, `TestZooTruthGo`, `TestZooGo`, `TestZooMarkIndependent`, `TestZooPureGo` |

## Adding a cell

A PR that adds a cell in one language runs `TestZoo*` of all three languages (Go, Dart and Rust, with `RIVUS_DART` and `RIVUS_RUST` set), not only the one it touches: each of them checks that a cell of another language is either present, or said to be `@na` / `@todo(...: PARITY: ...)` (a cell added to Go that the Rust zoo does not say anything about fails `TestZooRust`).

1. `cells/<family>/<shape>/<shape>.go`, package `<shape>` (underscores), with in the package comment
   `@cell(F/<family>/<shape>)` and `@shape: <the shape in one line>`. Add the package to `cmd/observe/imports.go`.
2. Three cases, registered in `init` with `mark.Case("F/<family>/<shape>/vuln" | "fixed" | "decoy", fn)`; the function
   has no argument and no result, and the line of its `func` has `@vuln`, `@fixed` or `@decoy`. A cell with more than one
   vulnerable case (the chains of 3, 13 and 30 stages) names the others `vuln13` ...
   **A Go cell has a counterpart in the other two zoos:** `TestZooRust` fails when a cell of the Go zoo has no Rust cell
   of the same name, nor an `@na(F/<family>/<shape>: reason)` (the form does not exist in Rust) or `@todo(F/<family>/<shape>:
   PARITY: reason)` in `bench/zoo-rust/cells/src/lib.rs` (the Dart zoo counts a Go cell with no mark as a `@todo`; it has
   `@na` lines in `bench/zoo-dart/na.txt`). The other way round, a Dart cell that Go can have and has not: `@todo(F/<family>/<shape>: PARITY: reason)` in `bench/zoo-go/parity-todo.txt` (read by `TestZooDart`; no lock; the reason has no `)`). `@na` and `@todo` are marks that loosen the truth: they need the user's approval.
   A Dart cell that has no Go cell of the same name says which of the two it is: `@na(go: <why>)` (the form does not exist in Go: no getters and setters, no mixins) or `@elsewhere(go: <where>)` (the form exists in Go and is measured in another place; `<where>` is a cell of `bench/zoo-go-pkg`, `F/pkg/<package>/<cell>`, or a case of `bench/gcp`, `bench/gcp/<package>/<case>`; `TestZooDart` fails when the place is not there, and counts the cell as `elsewhere-miss` when the place has a `@miss`). `@elsewhere` is a loosening mark too (lock kind `elsewhere`, `Zoo-Loosened:`).
   Run `make test` before the push when a cell changes (it fails, and does not skip, when the Dart SDK or the Rust extractor is
   not there, as CI does); `make check` is the short check.
3. Annotate (the same syntax as the curated projects, plus the ones below). Tags are `[a-z0-9-]+`, one source per tag,
   and the tag of the source is the tag given to `mark.Src` / `mark.NewIn`:

   ```go
   v := mark.Src("call-direct-vuln") // @source(call-direct-vuln)
   mark.SinkCmd(v)                   // @sink(call-direct-vuln)
   ```

   * **vuln**: the value reaches the sink: `@sink(tag)`.
   * **fixed**: a sanitizer first; the sink line is `@sink(none)`. (No `@source` there: a tag with a source needs a sink.)
   * **decoy**: the same shape, but the tainted value goes to another object, argument or field and reaches a *different* sink
     line (`@sink(tag)`, the flow that lives beside), and the line that must stay quiet is `@sink(none) @nosink(tag)`. The
     decoy must run that quiet line (a `@sink(none)` that never ran proves nothing).
   * Every statement of the cell must run (a branch: call the case twice with the condition changed).
   * A sink of another class (`SinkSQL`) beside `SinkCmd` is the usual way to give the tainted value a different line.
     The sanitizer of a class does not clean the others, so a `SinkAny` cell (all classes) cleans with all four.
4. `go test ./cmd/rivus -run 'TestZoo' -v`. A line that the run contradicts, a missing role, a statement that did not run,
   or a reverse run that saw something else fails `TestZooExecGo` / `TestZooTruthGo`. Then see what rivus says.

### When rivus does not agree

* A flow that rivus does not find: `@source(tag) @miss(silent) @ref(<item>)` (the flow is there; `silent`: no uncertainty in
  the function of the source or of the sink; or `@miss(<kind>)`, the kinds of the curated projects; the test says which one
  is true). `@miss(recursion_approximation)` is for a run that stopped by its pass limit: the uncertainty is of the whole
  program, and `converged: false` is then expected (and checked from both sides).
* A report that must not be there: `@sink(none) @fp @nosink(tag) @fp @ref(<item>)` (the `@fp` goes after `@sink(none)` and after
  `@nosink(...)`).
* `@ref(...)` is required on both (a review item such as `CORE-J`, an issue of `docs/ISSUES.md` such as `#77`, a CWE). A `@miss` without it fails.
* `@manual(<reason>)` on a sink line: only for what a run cannot show. At most 3% of the cases and one to a cell.
* When the whole zoo fails, each cell is analysed alone (`ZOO_ALONE=1` asks for it): green alone and red in the whole is a
  mix with the others (the engine's problem); red alone is the cell.

### Fixing the engine

A change that makes a `@miss` true no longer fails the test with "found now (remove @miss)": remove the mark in the same
commit. Do not change the case to make it pass: the commit that changes a cell and removes a `@miss` or `@fp` together is the
one to look at (`@shape` says what the cell is about; if the shape changed, say why).

## The headline numbers

`go test ./cmd/rivus -run 'TestZoo' -v` prints, per language, one line:

```
zoo-go: cells 29 / cases 89 | found 25 / 31 | @miss 6 (trace 2, silent 4, no rule 0) | fixed reported wrongly 0 | decoys reported wrongly 2 / 29 (with the trace container_element_imprecision 2, without 0) | carry map[] | manual 0 (0.0%) | run and annotation disagree 0 | statements not run 0
```

* **cells / cases**: cells with all three roles, and their cases.
* **found a / b**: of the vulnerable tags, those that rivus reports (the others are `@miss`).
* **@miss**: the vulnerable tags that are not found, split by what the engine left: a trace (a kind), `silent`, or
  `no rule` (`@miss(norule)`: the API has no rule. Only for the APIs of the standard library and of the de facto
  libraries; an API outside that scope is not counted as a miss. Stage 3; none in stage 1).
* **fixed / decoys reported wrongly**: `@fp` on the quiet lines of the fixed and decoy cases. The decoy count is split: a finding that carries `container_element_imprecision` is an over-approximation that says so; one without it is a false report with no trace.
* **carry**: `@carry(tag, encode|digest|numeric)` lines by kind (a value that depends on the marker and has not reached:
  the text differs between the two variants).
* **manual**: `@manual` lines. **run and annotation disagree**: always 0. **statements not run**: always 0.

`TestZooPureGo` adds one more line: the `pure` rows of the model that were called with the marker, and how many depend on it
(R-03; `knownWrongPure` holds them as a ratchet).
`TestZooMarkIndependent` holds that the findings are the same with the real implementation of `mark` and the registration
of the cases in the analysis (the design says the analysis must not see them).

## Light tier

`bench/compare.sh --light` has `zoo-go` (`./...` of `bench/zoo-go`: the cells and `mark`; the harness, the `pure` package and
`cmd/` are behind the `zooexec` tag). A cell added in head shows as `+N` of that benchmark. `zoo-dart` is the same for Dart (`bench/zoo-dart/cells`; the Dart extractor, about 9 s and 1.1 GB). `zoo-rust` is the same for Rust (`bench/zoo-rust`: the Rust extractor builds the cells and `zoo-mark`, which have no dependency, with `cargo check`).

## Dart (`bench/zoo-dart`)

The same marker, the same judgement (`spec.json`), the same annotations and the same checks as Go. What differs:

| file | what |
| --- | --- |
| `bench/zoo-dart/cells` | the package that rivus analyses (`rivus analyze` reads this directory; `compare.sh` has `zoo-dart`). `lib/<family>/<shape>.dart` is one cell = one file = three cases; `rules.yaml`; `packages/zoo_mark` has the **declarations** of the marks with empty bodies (`src`, `In`, `sinkCmd`/`sinkCmdBytes`/`sinkSql`/`sinkHtml`/`sinkPath(base, s)`/`sinkAny`, `cleanCmd` ..., `zooCase`) |
| `bench/zoo-dart/exec` | the harness: the recording `zoo_mark` (`exec/zoo_mark`, put in place of the declarations by `dependency_overrides`), `lib/cases.dart` (the list of the cells' `register()`: **generated** from the files of `cells/lib` that have a `void register()`, not committed; the tests write it, `make zoo-dart-gen` writes it by hand), `test/zoo_test.dart` (one `test()` per case) and `test/spec_test.dart` (the constants and the probes of `spec.json`, in both variants). rivus does not read this directory |
| `cmd/rivus/zoo_dart_test.go` | `TestZooExecDart` (`dart test --coverage` three times: variant 0, variant 1, variant 0 in the reverse order, in different processes; the lines of `cells/lib` that no run executed fail), `TestZooTruthDart`, `TestZooDart`, `TestZooMarkIndependentDart`. They share the comparison of the runs, the checks of the cells and of the lines, and the headline with the Go ones (`zoo_test.go`). `RIVUS_DART` names the Dart command; without it they skip (`RIVUS_REQUIRE_DART=1`: they fail) |

Adding a cell: `cells/lib/<family>/<shape>.dart` with `// @cell(F/<family>/<shape>)` and `// @shape: ...` in the first lines, `void register() { zooCase('F/<family>/<shape>/vuln', vuln); ... }`, the three functions with `// @vuln`, `// @fixed`, `// @decoy` on the line of their declaration (more vulnerable cases are `vuln2` ... with their own tags: `<family>-<shape>-vuln2`), and nothing else to register (`exec/lib/cases.dart` is generated). A skeleton package for a cell is a directory in `cells/packages/<name>/`; `make zoo-dart-gen` adds it to `cells/pubspec.yaml` (path dependencies in the order of the names, held by `TestZooDartGenerate`).
The rest is as for Go (steps 3 and 4 above). Things that are Dart's:

* The position of a sink is the first frame of the stack that is in `package:zoo_cells/` (a sink that a callback of the core library calls is the line of the callback). Keep a call of a sink on one line.
* `sinkAny` records the `toString` of the value: a struct that is given to it needs a `toString` that prints every field.
* A case may be `async` (the harness awaits it). An Isolate cannot be a case yet: its code runs in another isolate and the coverage does not see it.
* `In` (a source that is a parameter type, `rules.yaml` `param_type`) is a class with a final field `value`; the handler under test takes it: `void handle(In req) { // @source(tag)`.
* Flutter itself is not in the zoo: `build`, `onPressed` and the state store are written as small skeletons in the cell (`state/provider-store`, `dart/tearoff-instance` `vuln3`).
* No pubspec.lock is committed for `cells` and `exec` (`.gitignore`: two branches that add a cell would conflict on it); CI and `scripts/dev-setup.sh` run `dart pub get`, and the tests run it when `.dart_tool/package_config.json` is missing.

Stage 2 has 33 cells: **25 common forms** (the first 14 below, and `dyn/sink-behind-own-interface`, then 10 that came with the closure and global-variable cells of all three languages, see "Closure and global cells" at the end), which have the name of the Go cell (`call/direct`, `call/direct-in`, `call/depth3`, `call/multiret`,
`clos/inline`, `clos/returned`, `clos/to-own-helper`, `cont/slice` (a list), `cont/map-key-vs-value`, `state/global-direct`,
`state/handler-then-reader`, `state/receiver-field-across-entries`, `guard/sanitize-before`, `guard/one-branch`, `dyn/sink-behind-own-interface`), written in Dart's own words, so that
the difference between the languages is read from one table; and **8 Dart forms** (`dart/patterns-record` (also the variables of a for-in),
`dart/tearoff-instance`, `dart/interp-tostring`, `dart/super-mixin-impl`, `state/provider-store`, `dart/flutter-field-read`,
`dart/flutter-override-arg`, `dart/flutter-route-args`), each with `// @na(go: <why>)` in its first lines: the form does not exist in the other language. (A Dart cell that models a `package:` dependency whose Go side is measured in another place has `// @elsewhere(go: F/pkg/<package>/<cell>)` or `// @elsewhere(go: bench/gcp/<package>/<case>)`, not `@na`: the form is there.)
`TestZooDart` prints the parity line: the common cells in which Go finds the flow and Dart has a `@miss` (the `@miss` then says `@ref(..., PARITY)`; the
test fails without it), and the cells that only Dart has. A common form that the other language has not written yet is logged, not failed. The line `zoo-go: parity classes: common N | @na N | @elsewhere N | @todo N | not classified N | the cells of the Dart zoo N` always has the five classes (they add up to the cells of the Dart zoo), and the line `parity marks:` has `@elsewhere N [..] | elsewhere-miss N [..]` after `@na` and `@todo`.
Some cells have more than one vulnerable case (`vuln2` ...): the forms that one review item (R-14, R-15, R-16) names are separate cases, because a `@miss` is a mark of one flow.

Flutter is not in the zoo: `packages/zoo_flutter` has a skeleton of what the cells need (`TextEditingController`, `RouteSettings`, `Navigator`,
`MethodChannel`, `State.setState`), real code of a few lines. What the user gives to the framework in a case is `typed(tag)` (the marker, which is **not**
a source of `rules.yaml`): the source of such a cell is the framework's API: a getter that is read (`TextEditingController.text`, `call_result`), a field that is read
(`RouteSettings.arguments`, `kind: field`) or the parameter of a method that an app overrides (`kind: param` with the symbol of each override; the rules
`match: implementations` and `extends` + `with_param_type` of an interface did not fire for a Dart class that extends or implements it, so each override is named,
and the position of such a source is the line of the `@override` of the method).

### What the Dart zoo found (the refs of its `@miss` and `@fp`)

| ref | what | cells |
| --- | --- | --- |
| `R-14` | the tear-off of an instance method swaps the receiver and the arguments: the flow is not found (`f = Printer('x').run; f(src())`, `stream.listen(c.onData)`, `Button(onPressed: form.submit)`), and the receiver's value is reported at the sink of the argument | `dart/tearoff-instance` (`vuln`, `vuln2`, `vuln3`, `decoy`) |
| `R-15` | a variable that a pattern (`var (a, _) = ...`) or a for-in (`for (var x in ...)`) declares is not a cell: a closure that assigns it is not seen | `dart/patterns-record` `vuln4`, `vuln7` (a pattern, an if-case, a switch case and a for-in whose variable is only read are found) |
| `R-16` | the interpolation `'$w'` does not call the `toString` (the result carries the whole object). (The other half, the implementation that a class takes from a mixin or a superclass and a call through the interface, is fixed: `dart/super-mixin-impl`) | `dart/interp-tostring` `decoy` |
| `KEYED-MAP` | the keys of a list or a map are not told apart (also a `Map<Object, _>` that a store keeps by provider) | `cont/slice`, `cont/map-key-vs-value`, `state/provider-store` (the decoys) |

## Rust (`bench/zoo-rust`)

The same marker, the same judgement (`spec.json`), the same annotations and the same checks as Go and Dart. **The zoo has no dependency at all** (std only: no registry crate, no `build.rs`, no proc macro, no network): the Rust extractor runs `cargo check` on what it reads, and that runs the build scripts and proc macros of the target and of its dependencies, so the zoo is code of our own and nothing else. `Cargo.lock` is committed (no packages); every command is `--locked --offline`.

| file | what |
| --- | --- |
| `bench/zoo-rust` | the workspace that rivus analyses (`cells`, `zoo-mark`; `exec` is excluded). `rules.yaml` is next to `Cargo.toml` |
| `bench/zoo-rust/zoo-mark` | what the cases call (`src`, `src_bytes`, `In`, `sink_cmd` / `sink_cmd_own` (ownership moves in) / `sink_cmd_bytes` / `sink_sql` / `sink_html` / `sink_path(base, s)` / `sink_any` (structs and containers: the `Debug` text), `clean_cmd` ..., `case`). `src/decl.rs` is what rivus reads: declarations with empty bodies. `src/exec.rs` (feature `exec`) records, with `#[track_caller]` for the line of the call |
| `bench/zoo-rust/cells/src/<family>/<shape>.rs` | one cell = one file = three cases; `register()` hands them to `zoo_mark::case`. `lib.rs` lists the modules inline (`dyns` is the family `dyn`: a keyword). The family `rust` is the shapes of Rust |
| `bench/zoo-rust/exec` | the harness, a workspace of its own: `zoo-observe` (the three runs), `tests/spec.rs` (`cargo test`: the constants and the probes of `spec.json`, with a small JSON reader of its own), `tests/cases.rs`, `src/cases.rs` (the table of the cells' `register()`; the test checks that every file is there). `zoo-cells` is built with its feature `extra` (the cell `rust/cfg-feature`) |
| `cmd/rivus/zoo_rust_test.go` | `TestZooExecRust` (`cargo test` of the harness in both variants; the harness built with `-C instrument-coverage` by the toolchain of `extractor/rust/rust-toolchain.toml` (the nightly that has `llvm-tools`), run three times (variant 0, variant 1, variant 0 in the reverse order, in different processes); `llvm-profdata merge` and `llvm-cov export`: every code region of `cells/src` must have run), `TestZooTruthRust`, `TestZooRust`, `TestZooMarkIndependentRust` (the analysis with `default = ["exec"]` and the table of the cases inside the cells crate: the same findings). They share the comparison of the runs, the checks of the cells and of the lines, and the headline with Go and Dart (`zoo_test.go`). `RIVUS_RUST` names the extractor; without it they skip (`RIVUS_REQUIRE_RUST=1`: they fail) |

Adding a cell: `cells/src/<family>/<shape>.rs` with `// @cell(F/<family>/<shape>)` and `// @shape: ...` in the first lines, `pub fn register() { m::case("F/<family>/<shape>/vuln", vuln); ... }`, the three functions with `// @vuln`, `// @fixed`, `// @decoy` on the line of the `fn` (more vulnerable cases: `vuln2` ..., registered too, with their own tags), the module in `cells/src/lib.rs` and the file in `exec/src/cases.rs` (both are plain lists). A shape that Rust cannot have at all is told in `lib.rs` as `@na(F/<family>/<shape>: the reason)`; a shape that Rust can have and the cell is not written yet is `@todo(F/<family>/<shape>: PARITY: the reason)` (the parity table counts the two apart); the test fails for a cell of the Go zoo that the Rust zoo has neither as a cell nor as `@na`. Things that are Rust's:

* The place of a sink is `Location::caller()`: the line of the call, so keep a call of a sink on one line. In a macro (`macro_rules!`) the place is the line of the invocation.
* Every code region must run (`if let` without `else` makes a region for the missing branch; a `Write` impl needs its `flush` called; a branch of `?` needs both outcomes). A case may start threads (they must be joined) and use a future (`cells/src/rust/async_await.rs` has its own `block_on` with `Waker::noop()`; no executor crate).
* `In` has a public field `value`; the handler under test takes it: `fn handle(i: m::In) { // @source(tag)`.
* The 29 cells of the Go zoo have the same names (`F/call/direct` ...), the same tags and the same three roles; where Rust has no such form the closest one is used (a method value is a method taken as a function `Printer::run`; an interface is a trait and `dyn`; `io.Writer` is `std::io::Write`; a goroutine is a thread). `cmd/rivus` prints the parity with the Go zoo: the flows that are found in Go and not in Rust (each such `@miss` or `@fp` has `@ref(PARITY)`; the test fails without it).

### What the Rust zoo found (the refs of its `@miss`, `@fp` and `@noisy`)

New names (not from a review) say what the zoo saw; the cause is not investigated yet.

| ref | what | cells |
| --- | --- | --- |
| `R-17` | `Drop::drop` is not called for a value that is nested (a field, `Some(..)`, `Box`, explicit `drop(g)`); a function without a receiver through a type parameter (`T::read()`) is a call without a body; the initialiser of a `static LazyLock` does not reach the reader; the code of a feature that is not a default one is not in the IR | `rust/drop` (`vuln2` .. `vuln5`), `rust/assoc-fn`, `rust/static-lazylock`, `rust/cfg-feature` |
| `R-35` | a call inside a macro has the line of the macro's definition; the flow is reported there and not at the invocation | `rust/macro-rules` `vuln2` |
| `R-58` | two entry points that share a state through a field of the receiver (`Arc<AppState>` with a `Mutex` field) | `state/receiver-field-across-entries` (`vuln`, `decoy`) |
| `PARITY` | found (or quiet) in the Go zoo with the same tag, not in the Rust zoo. Together with the name of what is known: `GEN-DYN` (a generic trait through `&dyn`), `KEYED-MAP` (the elements of a Vec and the keys of a HashMap are not told apart), `DYN-IMPLS` (the call through `dyn Handler` / `dyn Execer` reaches the implementations of the other cases) | `dyn/generics-ptr`, `cont/slice`, `cont/map-key-vs-value`, `dyn/http-middleware-chain`, `dyn/sink-in-method-iface`, `guard/one-branch` (the fixed case's sink), `state/save-restore` (the decoy) |
| `R-04`, `CORE-K`, `R-44` | as in Go: `impl io::Write` through `dyn Write`, `write_str` into a `String`, a chain of 13 and 30 statics (the pass limit) | `dyn/stdlib-writer-own`, `conv/buffer-writestring`, `state/global-chain` |
| `CAP`, `STD-MODEL`, `ASYNC` | `thread::spawn` and the closure it takes; `mpsc::channel` has no model; an `async` block / `.await` | `rust/arc-mutex`, `rust/channel`, `rust/async-await` |
| `ENV-PTR` (fixed, ADR-072) | a closure that writes through a captured `&mut` (`FnMut`, `for_each`): the pointer in the field of the environment is the variable, and the fields of the environment are named for their closure, so that a call that cannot tell which closure it runs does not mix the closures (`@noisy` and `@fp` of the family `clos` and `rust/closure-fnonce` are gone). What is left in `clos/capture-write-by-ref` is not this: `vuln3` (the variable of a loop: `FUNC-VALUE-MEMORY`), `vuln5` (`Once::call_once` reading a variable written later) | `rust/closure-fnmut`, `rust/iterator-chain` `vuln2`, `clos/capture-write-by-ref` |

## Reachability: the app of the Rust zoo (`bench/zoo-rust-app`)

The cells of the three zoos have no `main`: their `from_entry` is the reading of a library (every exported function of the code that was read is a root), and it does not measure whether a program reaches its handlers. `bench/zoo-rust-app` has a `main` (a workspace of its own, so that the cells of `bench/zoo-rust` and their findings do not change): `main` builds an `HttpServer` with a closure, the closure configures an `App` with a function, and the function registers handlers that implement a trait of the framework (`zoo_web`, a skeleton in the shape of actix-web; the trait is re-exported in `dev`). `TestZooRustReach` (`RIVUS_RUST`) reads the comment of each `sink_cmd` line of `app/src/*.rs`, as `TestDartFrameworkCallbacks` does for the Dart app, and compares it with the `reachability` of the finding:

* `// from_entry`: the finding is not `not_from_entry` (`from_entry` or `from_framework_callback`: it holds whichever way the handlers come to be found).
* `// from_entry @miss(not_from_entry) @ref(#234)`: the same expectation, and the engine says `not_from_entry` today. A ratchet: when it does not, the test fails, and the `@miss(not_from_entry)` goes in the same commit. These rows are in `marks.d/rust/app/`.
* `// not_from_entry`: the contrast, code that nothing registers. It must stay `not_from_entry`, or the label tells nothing. There are two: `other::unused` (an impl of a trait, `Unused`, that no dyn call and no call through a type parameter uses) and `lookalike` (a type that implements a trait of the same name, `other::HttpServiceFactory`, in another module of the app: a fix that compares traits must not take it for the trait of `zoo_web`). `other::hooked` is a `// from_entry` that main reaches through a dyn call of another trait of that module: the dyn call must not give an impl of another trait a caller. `orphan` (a handler that no route registers) is a `// from_entry`: the candidates of the call of `register` through a type parameter (`ServiceConfig::service<F>`) are all the impls of the trait, as for every call through a trait, so an impl that nothing registers is reached too (an over-approximation, the side that misses less; it is dealt with in another issue).

The test logs `zoo-rust-app: reach cells N | miss M | contrast ok`. `miss 0` is necessary for #234 on the real targets and not sufficient. There is no new mark: the comments above are read by the test, and only the `@miss(not_from_entry)` is a mark of the lock.

## Closure and global cells (all three languages)

Cells for the two ways a flow loses who wrote it and who reads it: through a package variable, and through a function value.
Each has the vulnerable, fixed and decoy case, and the decoys are the point (the other field, the other closure, the other
caller). `clos/two-callers` (a helper that calls its argument with a value, two callers with their own closures),
`clos/relay` (`wrapper(g)` calls `run(g)`), `clos/to-lib` (`sync.Once.Do`, `sync.OnceValue`; Dart `forEach`, `map`,
`Future.then`; Rust `Once::call_once`, `OnceLock::get_or_init`), `clos/stored` (a closure kept in a field, a package variable and a
slice, then called by another function), `dyn/func-field`, `dyn/func-map`, `state/global-field` (one field of a package
variable that is a struct; the decoy reads another), `state/global-struct-copy` (the struct is copied whole, then a field of the
copy is read). Dart also has `state/save-restore` and `state/global-chain` (they were Go and Rust only).

Two things the cells are written around. **A case has its own function types** (Go: a named function type for each case; Rust: a
newtype of the marker for the argument of each case), because the candidates of a call of a function value are the functions of the
same type, and cases of one cell that share a type would meet at the call. The decoy is where the type is shared on purpose. The
refs are `XTALK` (a call of a function value reaches a closure that was given to another caller), `CALLBACK-MODEL` (a function of
the standard library calls its argument, and no model says so), `CLOSURE-IN-MEMORY` and `FUNC-VALUE-MEMORY` (a function value that
was kept in a field, a variable, a list or a map is not followed to its call).

## 並べて出す PR が触るファイル(共有の一覧を持たない置き方)

モデル(組み込みの 1 パッケージ)や zoo のセルを足す PR は、**そのパッケージ・セル専用のファイルだけ**を触る。次の共有の一覧は、持たないか、ディレクトリから作るか、セルごとに分けてある。

| もとの共有のファイル | 今の置き方 | 並べて出したときの conflict |
| --- | --- | --- |
| `bench/zoo/marks.lock` | `bench/zoo/marks.d/<言語>/<セルのパス>.lock`(1 セル 1 ファイル。下の節) | なし(セルごとに別のファイル) |
| `bench/parity/dead-allow.txt` | `internal/model/builtin/<モデルのファイル>.dead-allow`(1 モデルのファイル 1 ファイル。`bench/parity/README.md`) | なし |
| `bench/zoo-dart/exec/lib/cases.dart` | `cells/lib` から**生成**(コミットしない。`make zoo-dart-gen`、テストも書く) | なし |
| `bench/zoo-dart/{cells,exec}/pubspec.lock` | コミットしない(`.gitignore`。CI と `make setup` が `dart pub get`) | なし |
| `bench/zoo-dart/{cells,exec}/pubspec.yaml` | **生成**(コミットしない。`make zoo-dart-gen`、テストも書く)。cells は `cells/packages/` のディレクトリごとの path 依存、exec は、骨組みの `pubspec.yaml` の `zoo_exec_override: <範囲>` から、ぶつかる名前の `dependency_overrides` | なし(パッケージのディレクトリだけ) |
| `docs/ISSUES.md` の「次の番号」の行と表 | 行は廃止(最大 + 1)。モデルの PR の課題は `docs/issues/model-<パッケージ>-<名前>.md`(番号なし、表に載せない) | なし |
| `docs/DESIGN-deps-cost.md`(ADR は `docs/adr/` のファイルで、足すのは段階の PR とモデルの範囲の変更だけ) | モデルの PR は触らない(ADR は段階の PR とモデルの範囲の変更だけ。測定は PR の本文) | なし |

## 正解を緩めるマークの固定(`marks.d`)

`@miss` / `@fp` / `@noisy` / `@na` / `@elsewhere` / `@todo` / `@manual` / `@sink(none)` を、3 言語の zoo から集めて `bench/zoo/marks.d` に固定している(1 行 = 言語、ファイル、種類、その行の注釈、ケース。行番号は持たない)。**セルのファイル 1 つにつき、固定のファイルも 1 つ**: `bench/zoo/marks.d/<言語>/<セルのパス>.lock`(例: `marks.d/dart/call/direct.dart.lock`)。セルを足す PR は、そのセルのファイルを足すだけで、ほかの PR と同じファイルを触らない。

- `TestZooMarksLock` が、ソースから作った行とファイルの組(ファイルの過不足を含む)を比べる。マークを足す・変える・外すと失敗する。書き直すのは `ZOO_MARKS_UPDATE=1 go test -run ZooMarksLock ./cmd/rivus`。
- CI の `zoo-loosened` が、PR 全体の `marks.d` の変更を、**merge-base との差分**で見る(main を取り込んだマージコミットが持ち込む main の行は、差分に出ない)。承認の行(`Zoo-Loosened: <理由>。ユーザーの承認: <日付>`。範囲のどれかのコミットのメッセージ)を求めるのは、**緩め**だけ: (a) merge-base の `marks.d` にすでにあるセル(そのセルのファイルが merge-base にある)に**行を足す**、または、そのセルのマークを**変える**(消して別の行を足す形も同じ)、(b) 新しいセルの行のうち、`@sink(none)`、`@miss`、`@fp` **以外**の種類(`@noisy`、`@na`、`@elsewhere`、`@todo`、`@manual`)。**求めない**のは、新しいセル(そのセルのファイルが merge-base にない)の `@sink(none)`、`@miss`、`@fp` の行(ユーザーが 2026-11-23 に承認した)。ただし、新しい `@miss` と `@fp` の行は、課題の `@ref(#N)`(`docs/issues/N-*.md` がある)か `@ref(model-<パッケージ>-<名前>)`(`docs/issues/model-<パッケージ>-<名前>.md` があり、`docs/issues/README.md` の節がある)が付いていることを、承認の行があっても確認する(`PARITY` のような別の名前は、課題のほかに足してよい)。すでにある行は、再確認しない。行が減る(直ってマークが外れる)のは何も不要。セルのファイルを消して作り直す形(範囲のコミットがファイルを消し、head にまたある)、パスと行のセルが合わないファイル、`marks.d` に `.lock` でないファイルがあること、単一の `marks.lock` が head にあること、列が減ることは失敗する。セルのソースのファイルを移すと、新しいセルとして扱う(分ける前と同じ)。
- **例外(承認の行を求めない)**: 新しいセルを 1 つの言語に足したときに、ほかの言語の側に足す `@todo(...: PARITY: ...)` は、承認の行を求めない(ユーザーの決定、2026-11-23)。セルのファイルの外に書くマーク(Rust の `lib.rs` の先頭の `//! @todo(...)` など)も `marks.d/rust/lib.rs.lock` の行になり、`PARITY` の `@todo`(種類 `todo-parity`)だけが対象。`PARITY` でない `@todo`、`@na`、`@elsewhere`、`@noisy`、`@manual`、既存のセルへのマークの追加と変更は、これまでどおり承認の行を求める。件数は `make daily-stats` で数える。
- **付け替えのルール**(ユーザーが相談役に判断を任せた、2026-11-22): `@miss(silent)` を「テストが確かめた uncertainty の kind」(`@miss(depth_limit)` など)へ付け替えるのは、テストが「a trace has come」と出力し、kind を指定したときに限り、相談役やユーザーに聞かずに行ってよい(`Zoo-Loosened:` の行は、事実のとおりに書く)。逆向き(uncertainty つき → silent)、`@miss` / `@fp` を既存の行に新しく足す、`@sink(tag)` → `none`、`@na` / `@elsewhere` / `@todo` の追加は、これまでどおり、聞く。
- 範囲: zoo だけ。`@sink(tag)` の数が減る向きと、curated / wild / go-scale の正解の件数は、まだ固定していない([ROADMAP.md](../../docs/ROADMAP.md))。
