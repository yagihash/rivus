# Reading the output

The output of `rivus analyze` is one JSON (`schema_version` is `rivus.result/N`). Its top-level fields:

| Field | What it holds |
|---|---|
| `findings` | the paths from sources to sinks, one finding each |
| `uncertainties` | the list of all uncertainties (a note for each call inside the project's functions, and the records kept as one). Far more than the findings |
| `suppressions` | the places where a model stopped the data of a source, to trace why there is no finding: `{model, func, position, snippet, labels, origins}` (`model` is `{symbol, role, origin, ...}`). A call whose result a model of any origin (a built-in one too) does not let the data through to (a pure model, a flow that leaves an operand out; not a result that is a number or a bool). A sanitizer makes no row. What makes no row is under `model_stops`. Absent when none |
| `summary` | the counts and their breakdown. Read it first |
| `stats` | what the run did (`references/stats.md`) |
| `sites` | only with `-sites`: the places of sources and sinks |
| `rules`, `target`, `packages`, `expansions` | the rules used, the revision analysed, the packages, the expansion of rules (the number of `match:` expansions and their limit) |

## sites

A place (of `rivus sites`, and of `sites` of `analyze -sites`) has `id`, `role`, `kind`, `func`, `symbol`, `category`, `labels`, `position`, `snippet` and `fingerprint`. A sink with `note_only: true` is not a sink for certain: whether an argument has the type that its rule asks for is decided elsewhere (Go: a write to an `io.Writer` that may be an `http.ResponseWriter`). Data that reaches it gives a `dynamic_dispatch` uncertainty, not a finding, unless the writer is a parameter and a caller gives it such a value: that caller has a finding. The field is left out when false.

## finding

The main fields:

- `source`, `sink`: `symbol`, `func` (the function it sits in), `position` (`file`, `line`, `column`), `snippet`. `id` is the ID of the place, the same as the `id` of `rivus sites` and `query -site`.
- `paths[].steps[]`: one step of the path at a time. `func`, `position`, `snippet`, `desc` ("source: ...", "propagated by ...", "sink: ..."), then `notes` for what could not be solved at that step, and `reference_notes`, which do not count in the judgment (see "Reference notes" below).
- `path_steps`: the number of steps of the path shown (not the shortest; the one that is good to look at first). The longer it is, the likelier that one of its steps is a guess. It is a fact, not a judgment.
- `labels`: the labels of the source (`user_input` and so on). Which labels reach a sink is said by the `value_from` of the rule's pairs (`references/rules.md`).
- `category`: the kind of the sink (the rule gives it).
- `flow`: a number made from the places of the source and the sink, without the category. Findings with the same `flow` are one flow reported under several kinds of danger: read the path once. It is the same from run to run, and changes when the source or the sink moves (to follow a finding when code moves, use `fingerprint`).
- `other_sources`, `other_sources_count`: sources of the same kind that reach the same sink with the same label (another function that takes the request type, for example). The finding is made one.
- `reachability`: `from_entry` (reached from the entry of the program), `from_framework_callback` (reached from a method that the framework calls), `not_from_entry` (not reached from an entry). `not_from_entry` does not mean the code is dead: a function given to a framework as a value (a handler registered with a router) is not counted as an entry. `reachability_note` says why.
- `confidence`: `no_uncertainty_on_path` (nothing on the path could not be solved) or `requires_review` (something could not). It is decided by `uncertainties` alone, and `reference_notes` are not counted. **It is not a judgment of safety**: it says only that no note sits on the path, and nothing about what was missed off the path.
- `uncertainties`: what could not be solved on that path. Read here first.
- `guarded_by`: the checks that the path goes through before the sink: each `{position, snippet, check}` is a branch whose condition depends on the tainted value (the value the path carries, or the result of a call given it) and one side of which leaves the function without going on to the sink. `check` is the function whose result the condition tests (absent when it tests none, as a comparison does). A finding that has any has one `guarded_by_check` uncertainty, at the first of them, so it is `requires_review`. Not printed when there is none (see "Checks before the sink" below).
- `reference_notes`: reference information (see "Reference notes" below). It does not affect `confidence`.
- `dispatch_widened`, `dispatch_candidates`: for calls through an interface or a function value, how many calls went on as if they reach all of several candidates, and the largest number of candidates. A finding with 0 here is a good one to start reading with.
- `shared_state`: the ground of a flow through a package variable (the number of functions that write to the variable).
- `models`: the models that decided something on the path (source, sink, sanitizer, propagator) and their `origin` (`builtin` for a row that rivus carries, else `human`).
- `fingerprint`, `id`: to follow the same finding when the code moves (`rivus resolve`, `references/graph.md`).

## Summaries that did not keep their shape (only with `-pass-stats`)

When a function's summary is applied at a call site, the summary's output may not keep the shape of what was read (which field). What was found then goes into the whole of the caller's cell, with no division into fields (a flat step). An output that keeps its shape goes into the same field. This is a diagnosis, and does not affect what is found. Only with `-pass-stats`, these three are printed (without it they are not):

- `stats.flat_outputs`: a table, by cause, of the number of results and argument outputs of summaries that did not keep their shape (cause → number).
- `flat_causes` of a finding: the causes of the steps of the path that applied a summary that did not keep its shape. Duplicates are made one, and sorted.
- `flat` of a step (`paths[].steps[]`): when the step applied a summary that did not keep its shape, the cause.

The values of the cause (in the order of the table `internal/taint/flatcause.go` in the code):

| Value | What it says |
|---|---|
| `not_param` | the element is not a part of an argument (made by a source, or a global). The caller has no shape to keep |
| `no_why` | the element has no record of its reason |
| `model` | it went through a step that a model decided |
| `unmodeled_call` | it went through a call with no model |
| `dynamic_call` | it went through a dynamic call |
| `pointer_alias` | it went through the approximation of a pointer alias |
| `closure` | it went through a closure |
| `go_only_condition` | a condition that holds in Go alone (a type conversion, a note on a container element) did not hold in this language |
| `other_note` | a note other than the above made the step not a plain copy |
| `operation` | an operation on a value (concatenation, arithmetic, comparison) made the element. There is no field to keep |
| `other_step` | a step other than the above made it not a plain copy |
| `path_long` | the path is long |
| `widened` | the output had too many elements, and parts of an argument were merged into one that does not say which part it is (the `out_limit` record of `depth_limit`) |

The cause is that of the first step, on the way back to the argument, that is not a plain copy. A flat step takes over the cause of the step it read. `widened` is the exception: it is set where the elements of an output are merged, whatever its steps are.

```sh example
rivus analyze -rules rules.yaml -rules rules.rules.yaml -pass-stats ./cases/callbacks
```

An extract of the output (`flat_causes` of the finding, and `flat` of the steps):

```json
"stats": { "flat_outputs": { "model": 1, "operation": 2, "other_step": 1 } }
"flat_causes": ["operation"]
{ "desc": "call example.com/cases/cases/callbacks.Through$1", "flat": "operation" }
```

## Checks before the sink (`guarded_by`)

`guarded_by` says where to read, not that the path is safe: rivus does not judge whether a check is enough (a regular expression that lets a quote through is a check too), so it neither removes a finding nor takes a label off the value. Read each check: whether it covers this value, all of its parts and the way the sink uses it, and whether the side that returns really is the one taken for bad input.

What is read: a branch in a function on the path, before the sink (or before the call that leads to it), where the condition depends on the tainted value and one side returns, throws or panics without reaching the sink. Not read, so no `guarded_by` does not mean that nothing checks the value: a check inside a function that is not on the path unless the caller branches on its result (a function that panics itself), a check after the sink, a branch that both sides of go on to the sink, a check in a loop that skips to the next turn (`continue`) when the sink is in the same loop, and Rust's `?` and `match` on a `Result`.

## uncertainty

Each has `kind`, `attributable_to`, `detail` and a place (`func`, `position`, `symbol`). `attributable_to` says whose reason it is that it could not be solved:

- `target`: a property of the code under analysis (reflection, a value read from configuration, a call out of the code). Reading the code decides it.
- `rivus`: a limit of rivus (no model, a limit, an approximation, a construct the extractor could not read).
- `mixed`: both (the callee is decided at run time, and so on).

The list of kinds (in the order of the table `internal/taint/kinds.go` in the code):

| kind | attributable_to | description |
|---|---|---|
| `config_read` | target | The value is read from configuration, and its origin is outside the code that was read. |
| `exported_api_param` | target | An argument of an exported function of a library: the origin of the value is the caller (outside the code that was read). |
| `global_var` | target | The value comes from a package variable, and the places that write to it are listed. |
| `reflection` | target | Reflection: what happens is decided at run time. |
| `ffi_boundary` | target | The call leaves the language (cgo or a function of another language). |
| `stored_data_boundary` | target | A write to or a read from a data store: the origin of a value read back is not followed. |
| `missing_source` | target | Part of the target code is missing (generated code that was not generated, a package that cannot be loaded, and so on). |
| `dynamic_dispatch` | mixed | The callee is decided at run time (with no candidate it is a limit of rivus, so rivus is the attribution; a call with one candidate that decides it is not shown in a finding or a path). Also where the type of an operand is decided at run time and decides whether the call is a sink (Go: a write to an `io.Writer` that is not made in the function, may be an `http.ResponseWriter`, and is not decided by the callers; the detail ends with `was not taken as a sink`). On a finding: the writer may be a value made elsewhere, so the `Content-Type` set on the responses that are seen does not say what it is. |
| `assumed_call` | mixed | A closure whose caller is not visible was treated as called where it was made. |
| `pointer_alias` | rivus | A path goes through a write or a read through a pointer that was approximated by an alias. |
| `func_value_into_dependency` | rivus | A function value of the code under analysis is passed to a function of a dependency that has no row that calls it (no model; or a body that is not read), and a flow in which the dependency calls it may not be followed. |
| `unresolved_callee` | mixed | The callee of a function value is decided at run time and the candidates could not be narrowed down. |
| `concurrency` | mixed | A place that depends on the order of execution (goroutine, channel, callback): the order is not modelled (it is shown as reference information that does not affect the verdict, in `reference_notes` of the step of a path; a read whose sink the summary cannot carry to a later caller, because the cell that the sink reads is still empty and the caller fills it, is also in the top-level `uncertainties`). |
| `unmodeled_library_call` | rivus | A library call has no model, so how taint passes through it is not known. |
| `dependency_body_unread` | rivus | Among the candidates of a call of an interface that has a model there was a dependency function whose body was not read. |
| `project_body_unread` | rivus | The extractor could not read the body of a function of the project. |
| `model_approximation` | rivus | The flow model declares itself an approximation. |
| `context_dependent_sanitizer` | target | The value passed an escaping function, and whether it is harmless depends on the output context (body, attribute value, URL, script). It may be dangerous in this context. |
| `numeric_stop` | rivus | The data of the source became a number or a bool, and it is not followed from there (the default). |
| `unsupported_construct` | rivus | A construct that the extractor could not lower, or a write that is not followed (to an object a closure captured, Dart; to a writer held in a field of a parameter, Go), or a write through a reference whose objects rivus cannot all tell (Go and Dart: taken from a package variable, a type assertion or what a function returns, and in Dart also from a field typed by a type parameter or a kept sink or controller), so another name of the object may not see it: what happens there is not in the analysis, or only in part. |
| `container_element_imprecision` | rivus | The elements of a container are not told apart (recorded only where it affected a conclusion). |
| `depth_limit` | rivus | The analysis was cut by a limit or by time (the reason is in detail). |
| `access_path_truncated` | rivus | A path goes through an access path that was cut at the depth limit, and everything below the cut was treated as tainted. |
| `char_transform` | rivus | A value read as one character from a string (or derived from it) went into a place of a number or a bool (with `-char-taint`). |
| `recursion_approximation` | rivus | A group of recursive functions did not reach a fixed point and stopped at an approximation. |
| `field_imprecision` | rivus | Taint that cannot be said to be in the field reached a sink that names a field. |
| `field_unresolved` | rivus | The field that the sink names is not in the program (a misspelling, for example), so the sink was treated as a whole. |
| `named_unresolved` | rivus | The argument name that the sink gave with `named:` is in no call of the program, so the call was treated as a whole. |
| `global_holds_nothing` | rivus | A function wrote taint into a variable that a rule declared to hold nothing (one per variable). |
| `guarded_by_check` | target | Before the sink, the path has a branch that tests the tainted value and does not go on to the sink on one side (`guarded_by` of the finding names them). Whether the check is enough is for the reader: it is not a sanitizer. |
| `closed_world_assumed` | target | A call of a member of a class that has one candidate was made a direct call, but there is evidence in what was read that code that could not be read may inherit the class (a part that is missing, a package_config.json that is missing or old, a dependency that was refused, a file that was not read because a conditional import did not choose it). |

`access_path_truncated`, `container_element_imprecision`, `pointer_alias`, `global_var` and `char_transform` are put only on the steps of a path and do not appear in the overall `uncertainties`. `concurrency` appears in `reference_notes` on a step of a path, and in the overall `uncertainties` only for the unfilled read (see the table above).

## Reference notes (`reference_notes`)

Apart from the notes that count in the judgment (`uncertainties`, the `notes` of a step), a finding and the steps of a path may have `reference_notes`. They are notes that do not decide whether there is a flow, and are not counted in `confidence`. Only `concurrency` (the result may change with the order of execution) is in them now. They do not change whether there is a flow, but the information that it may change with the order can help in reading. A finding with only `reference_notes` is `no_uncertainty_on_path`, and its `uncertainties` is empty. It does not go in the numbers of `summary` (`on_findings` and so on) either.

A `dynamic_dispatch` with one candidate (the callee is decided as one) is not shown in a finding or a path. One whose candidates were narrowed (`narrowed_from`) and `closed_world_assumed` (code that could not be read may have another candidate) are shown as before.

## Findings with uncertainties, and how to treat no finding

Failures have an order of weight. From the heaviest:

1. **A silent miss**: there is a flow, and there is no finding and no uncertainty. It cannot be found from the output. So never say "safe" for "no finding".
2. **A miss with an uncertainty**: there is a flow, no finding, and an uncertainty nearby. It can be found.
3. **A false positive with no uncertainty**, and **a false positive with an uncertainty**.

From this, the way to read is:

- When there is no finding, before saying "none", read `summary.incomplete`, `summary.unread`, `summary.program` and `by_kind`, and the `uncertainties` around the source and the sink. If a kind that loses flows (`unmodeled_library_call`, `unresolved_callee`, `dynamic_dispatch` with 0 candidates, `depth_limit`, `project_body_unread`, `dependency_body_unread`, `unsupported_construct`, `numeric_stop`, `missing_source`) lies between the source and the sink, say "not found; this is not solved here".
- A finding of `requires_review` is not thrown away, and is passed on without being confirmed. Read its `uncertainties` and the `notes` of the steps of the path, and treat them by kind. A kind that **adds too many** flows (`pointer_alias`, `container_element_imprecision`, `access_path_truncated`, `char_transform`, `dispatch_widened` of 1 or more) may be a flow that is not really there. A kind that **loses** flows can mean other misses apart from that finding.
- Even a finding of `no_uncertainty_on_path` is not judged by rivus on whether it passed a sanitizer or whether the value is really dangerous. Read the path and say it.
- When `summary.incomplete` is `true` (exit code 4), the list of findings is partial. Pass on `incomplete_reasons`. It is also `true` when there is a package that could not be read (a type error and the like) or a Dart project where `dart pub get` was not run (no `.dart_tool/package_config.json`), and the reason is `unread_package:<package>:<type_error|dependency_error|not_read|package_config_missing>` (the 11th and later are `unread_package:<N>-more`). Exit code 4 with no JSON at all is a run that did not stop at `-timeout` or `-stop-memory` and was ended by force (`stopped by the last guard` on standard error): there is no list to read.

## summary

| Field | What it holds |
|---|---|
| `findings` | the number of findings |
| `flows` | the number of different `flow`s among them: less than `findings` when several findings are over the same source and sink |
| `incomplete`, `incomplete_reasons` | whether the analysis did not finish, and why |
| `program` | the number of all uncertainties (`total`, `by_kind`, `by_attribution`) |
| `on_findings` | the number per kind of the uncertainties on the paths of findings |
| `rivus_share`, `depth_limit_share` | of all uncertainties, the share that is rivus's and the share that is `depth_limit` |
| `functions_cut` | Functions that a limit stopped (the work limit `budget`, `-func-timeout`, `-timeout` as `run_timeout`, `-stop-memory` as `memory_stop`): their summaries may miss flows (also `incomplete_reasons`). `{functions, project, dependencies, top}`; `top` is up to ten `{func, package, dependency, limit, avoid_with, has_model, treated_as}`, the project's first. When only functions of dependencies were stopped (by `budget` or `-func-timeout`), rivus leaves those functions out, as a package declared with `-body-replaced` is, and analyses everything again (at most three analyses in all; the first result and the partial summaries are not used): a call of one is the model's row, or an `unmodeled_library_call` note. Such an entry has `treated_as: "unread_dependency"`, `has_model` says whether a model has a row for it (a row is what would say what it does), and `summary.reanalysis` `{rounds, removed: [{round, functions, top}], body_replaced}` says how many analyses were made and what each left out (`body_replaced` are the packages to give `-body-replaced` so that one analysis is enough: it leaves the whole package out, more than the functions). A function left out by `budget` makes no `incomplete`; one left out by `-func-timeout` does (`func_timeout`: the clock depends on the machine); a function of the project that is stopped, a stop of the whole run, and a third analysis that still stops new functions do (exit 4). Nothing is analysed again when the result is incomplete for another reason too (an `unread_package:…`, `not_converged`, the stop of the whole run): it is exit 4 either way, a stopped function of a dependency then keeps its partial summary, and its entry has no `treated_as`. Findings may be lost by leaving a function out: say so. A function of the project has no `avoid_with` (its body is always read). Also one note on stderr. Absent when no function was stopped |
| `functions_unfinished` | Functions that were still to be analysed when `-timeout` or `-stop-memory` stopped the analysis. `{functions, project, dependencies, not_analyzed, top}`; `top` is up to ten `{func, package, dependency, analyzed}`, the project's first, then the never analysed, then by name. `not_analyzed` of them were never analysed (nothing in their bodies is in the result); the rest (`analyzed: true`) were to be analysed again, so their flows may be incomplete. A function being analysed when `-timeout` or `-stop-memory` stopped the run is in `functions_cut` (`run_timeout`, `memory_stop`) instead. The findings of a stopped run are those of the functions analysed so far; one of them can be a flow that the complete run does not report (in a recursion, a function analysed before its partner had shown that it overwrites a value), or be reported by another path. Also one note on stderr. Absent when the analysis was not stopped, or was stopped before it began (extraction or loading: no findings). `-timeout` counts the analysis (and the building and writing of its findings), not extraction or loading. Findings that a limit left out while they were built or written are not listed here: a `depth_limit` uncertainty gives their number |
| `numeric_stops` | the number stopped at a number or a bool (`char_reads` is for the functions that read one character at a time) |
| `model_stops` | where models took a label off data that reached them, one row for each model: `{symbol, role, origin, sites, labels, origins}` (`sites` is the number of calls, where a call in a generic Go function counts once for the function and once for each instance; `origins` the source sites the data came from). A model of any origin (a built-in one too) is counted: a sanitizer, a pure model, a flow that leaves an operand out of a result. It does not say whether the data would have reached a sink: a finding that a model removed leaves no other trace, so before saying "no finding", read this and check the rows of the models that stopped data from a source you care about (`origin` says who decided them). Without the field, no model removed anything. The findings are not changed by it. The record is made where the data of a source is at the call: a model that stops it inside a function that got it as a parameter makes no row, so no row does not mean that no model stopped the data. A row does not say either that the data went no further (another argument or a callback of the call may carry it). A function of the project is analysed from its body as well as its row (`references/rules.md`), so a row listed for one does not say that nothing of the label came out of it |
| `unread` | what was not read (languages, packages and so on). `skipped_languages` carries the reason |
| `categories_excluded` | the number of findings removed by `-categories` and the like |
| `dispatch_candidates`, `value_candidates`, `dispatch_candidates_applied` | the distribution of the number of candidates of calls through an interface or a function value |
| `go_version`, `dart_version` | the version of the language under analysis, and the version that rivus checked (`match`) |
| `sinks_suppressed_by_condition` | the number of calls taken off the sinks by a condition of a rule (`not_when` of a use: a header set earlier, a constant argument, a constant map entry) or by a URL whose host is a constant. A list of `{lang, category, reason, count}`, where `reason` is `header_set` (a constant header Set earlier in the same function), `arg_value` (a constant argument), `arg_entry` (an entry of a constant map) or `fixed_url_host` (ssrf and open_redirect, Go and Dart; `references/rules.md`). A call taken off stays in neither findings nor uncertainties, so before saying "there is no xss finding", see whether this number is not 0, and pass on the premise that was taken off (`references/rules.md`). The list of calls (file and line) is not printed. It is not printed when no call was taken off |
| `unmatched_rules` | of the rules given with `-rules` and the project's rules, the rows of source, sink, sanitizer and propagator (a row that says only how values pass: `moves`, `numeric_moves`, `calls`; a row that is listed in another role is not listed again as this) that matched nothing in the code analysed, including what an `extend` adds as one (to a bundled row too; `file` is the file of the `extend`, and when it extends a row of another of your files, that file may list it as well). A list of `{role, kind, symbol, type, file}` (`kind` for a source only, `type` for a source of `param_type` only; a `field:` row has `kind` `field` and the field in `symbol`). Not matched = no function, call, function passed as a value, argument or variable type of that name in the code; for a `field:` row, no type of the code declares, reads or writes a field of that name (one that is only declared or written counts as matched; Rust gives no declarations, so there only reads and writes count). It is a sign that the rule has no effect, so look at it before saying "no finding". A rule written with a name that a library exposes (Rust's `pub use`, Dart's `export`) is read as the name at the place of definition and matches only when the extractor gives the alias (if it does not, write it with the name at the place of definition). Built-in rules, rows with no function, type or field name (marker, `extends` and the like) and rows of `match: implementations` are not counted (`/v*` is read as any major: `/v2` or more, and it does not match a module with no major). A row with `only_in_replaced_bodies: true` did have something to meet, but only in the bodies of the project that were left out (`bodies` of a model file, or a declaration with `own_code`): it is not mistyped, and it is not applied there. One line (up to the first 10) is also printed on stderr for the rows that met nothing, one for the `field:` rows that met no field, and one for those met only in left out bodies. The exit code and the findings do not change. It is not printed when no rule is unmatched. A row with `at` (a list such as `["arg5", "named.cmdd"]`) met the function, but no declaration and no call of it has those arguments, so the number or name is not the one that was meant (a number of `used_as`, of `value_from` with `as: parameter`, or of a rule's `used_as` at a function; a name of a Dart named parameter). A number that a variadic argument of Go can reach and an optional argument that a call leaves out are not listed; `recv`, `varargs` and `moves` are not asked. A place that a rule file names at a function that another of your files has a row of may be listed under both. A row with `body_read: true` (`role` `propagator`) says `moves: none` (with no `calls` or `numeric_moves`) of a function of the project whose body is read: in a direct call the flows of the body remain, and what else the row says (`used_as`, `value_from`) is in effect. To have the rows be all there is, list the function in `bodies.replaced_by_rows`. A row that moves or calls something adds it to the body and is not listed, and neither is a row for a dependency (it stands for the body). A body that moves more than a list of `moves` says is not listed either. It has its own line on stderr |
| `replaced_bodies` | what the project's own code lost to the `bodies` of your model files (`references/rules.md`): `functions` is the number of functions whose bodies were left out for being named in `bodies.replaced_by_rows` (the closures made in them and the wrappers that the Go compiler makes are counted; what the declarations left out is counted in `body_replaced_packages` / `body_replaced_types`), `project` how many functions of the source of the project's own code were left out either way (the instances of a generic function and the wrappers of a method count once; a function whose body the extractor did not read, `functions_declared`, is not counted), `with_model` / `without_model` how many of those have a model row or none (a closure taken away with the function it is made in), `sinks` how many sink sites (as `rivus sites` counts them) their bodies had, which are no longer checked (a sink reached only through a call of a function value is not counted), `top` the ten of them with the most sinks (`{func, package, has_model, sinks}`, then by name) and `all` every one of them in the same order (not printed with `-detail summary`), `reached_only_from_replaced` the named functions of the project that only those reach and that are still analysed, `unmatched_rows` (`{symbol, file}`) the rows that met no function (also warned on stderr). Sinks and sources in a body that was left out are not in the result: say so before "no finding", with `sinks` and the functions of `all` that have one. It is not printed when no model file names a function in `bodies.replaced_by_rows` and no declaration with `own_code` took anything of the project |
| `body_replaced_packages`, `body_replaced_types` | what the packages and types that are declared replaced (by the `bodies` of a model file, a pack's too: `references/rules.md`), `-body-replaced` and `-dep-depth` left out: `{package or type, declared_in, reason, own_code, functions}` (`own_code` only when the declaration takes the code of the project too; a package may also have `functions_declared`, for one the extractor did not read). A call of what was left out is the model's row or `unmodeled_library_call`; sinks and sources inside are not in the result. `body_replaced_unmatched` (`{package or type, declared_in}`) lists the declarations of the user's model files and `-body-replaced` that named no function. Absent when there is none |
| `calls_on_unresolved` | the calls of a method of an operand that a model row names, where the method was not found in the code analysed, so that nothing was called: `{count, sites}`, each site with `func`, `position` and `symbol` (the function the row names). Each is also an `unresolved_callee` uncertainty. It is not printed when there is none |
| `packs` | of the packs that rivus bundles (the model of one library; they come in only when the program read uses them), the ones that came in this run. `loaded` is a list of `{pack, how, used_in, example_caller, dependencies, verified_versions, outside_verified_versions}` (`pack` is `language/name`; `bodies_replaced`, only when it is not 0, is the number of functions whose bodies the pack's declarations left out, also counted in `body_replaced_packages` / `body_replaced_types`, where `declared_in` names the pack; `how` is `auto` (the program uses it and it came in) or `explicit` (put in with `-rules builtin:name`); `used_in` is `project` when the project's code uses it, and `dependency` when only the code of the dependencies read does (not printed when it was put in with `-rules builtin:` and nothing uses it); `example_caller` is one unit of those who use it; `dependencies` has the name, the version and the `range` of the dependency (`in_range`, `outside_range`, `unknown_version`)). When `outside_verified_versions` is `true`, the version in use is outside the range the pack was checked for: it was put in, and whether its rows fit has not been checked. `excluded` is the packs taken off with `-rules-exclude`, `deps_unread` the lock files that could not be read (`{lang, file, reason}`; the versions of that language's libraries are not known) and the modules of a loaded Go pack that go.work replaces (`{lang, module, reason}`; the version of the build may not be the code that is read. The note "no lock file" appears only when a pack of that language came in). `not_loaded` is a pack of a library that the project names but that did not come in (by the manifest's way of choosing before choosing by use, it would have come in; not all packs are listed), `{pack, library, reason, candidate}`. `reason` is `no_use_in_program` (no use in what was read), `beyond_read_depth` (it may be beyond the bodies that were not read; only with `-no-deps`, `-dep-depth`, a declaration of replacement, or `-own-packages-only` when a dependency was left out. For Go it is what is in the import graph; for Dart and Rust it is only a name in the manifest or the lock, and `candidate` is `true`), `excluded` (`-rules-exclude`), `version_outside_verified` / `version_unknown` (a replacement pack, one that stands for the code of the library, was not put in because the version in use, in `version` when it is known, is not in the `versions` of its `checked`: the bodies are read; `references/rules.md`). Except for `excluded`, one line is also printed on stderr. `reading` is how it was read when the uses were counted (`no_deps`, `dep_depth`, `body_replaced_declarations`, `dependencies_not_read`: the number of dependencies that `-own-packages-only` left out), and is the premise for reading `beyond_read_depth`. The libraries in use are decided from the program read (the manifest is not looked at), and only the versions are taken from the go build and the lock files. It does not go to the network. It is not printed when there is nothing to say |
| `memory_phases` | the peak memory in use in each phase of the run (`[{phase, peak_bytes}]`, in order; with `-verbose` also on the phase lines of stderr as `phase peak`). Sampled every 250 ms, so a short phase is seen at its ends only |
| `memory_*`, `gc_cpu_fraction` | how memory was used. When `memory_limit_exceeded` is `true`, the limit was exceeded |

`heavy` (only `rivus models heavy`) is the list of what cost the most, the most work (`adds`) first; `-top` cuts it and `summary.coarse.heavy_total` is its length before. `kind` is `function` (`symbol`), `package` (a dependency, the sum of its functions) or `cycle` (8 or more functions that call each other, the sum of them; no `symbol`): a cycle has the number of its `functions`, its `packages` `[{package, functions}]` with the most functions first (up to ten of `packages_count`; `package` is the first), and `top`, the rows of its ten functions with the most work, which are the ones to write model rows for (`has_model`).

`summary.dependencies_not_read` (only with `-own-packages-only`) is the names of the dependencies whose bodies were not read (Go: import paths; Dart: `package:<name>`; Rust: crate names); `-read-dep` takes these names.

Fields not here (`closed_world`, `extractor`, `body_replaced_ignored` and so on) are printed only when there is something to say. Fields increase with versions (`schema_version` changes), so for all of them look at the output itself. `unread`, `categories_excluded` and `dart_version` are also not printed when there is nothing to say.
