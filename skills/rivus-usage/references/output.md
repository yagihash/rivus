# Reading the output

The output of `rivus analyze` is one JSON (`schema_version` is `rivus.result/N`). Its top-level fields:

| Field | What it holds |
|---|---|
| `findings` | the paths from sources to sinks, one finding each |
| `uncertainties` | the list of all uncertainties (a note for each call inside the project's functions, and the records kept as one). Far more than the findings |
| `summary` | the counts and their breakdown. Read it first |
| `stats` | what the run did (`references/stats.md`) |
| `sites` | only with `-sites`: the places of sources and sinks |
| `rules`, `target`, `packages`, `expansions` | the rules used, the revision analysed, the packages, the expansion of rules (the number of `match:` expansions and their limit) |

## finding

The main fields:

- `source`, `sink`: `symbol`, `func` (the function it sits in), `position` (`file`, `line`, `column`), `snippet`. `id` is the ID of the place, the same as the `id` of `rivus sites` and `query -site`.
- `paths[].steps[]`: one step of the path at a time. `func`, `position`, `snippet`, `desc` ("source: ...", "propagated by ...", "sink: ..."), then `notes` for what could not be solved at that step, and `reference_notes`, which do not count in the judgment (see "Reference notes" below).
- `path_steps`: the number of steps of the path shown (not the shortest; the one that is good to look at first). The longer it is, the likelier that one of its steps is a guess. It is a fact, not a judgment.
- `labels`: the labels of the source (`user_input` and so on). The sink's `accepts` narrows the labels that reach it.
- `category`: the kind of the sink (the rule gives it).
- `other_sources`, `other_sources_count`: sources of the same kind that reach the same sink with the same label (another function that takes the request type, for example). The finding is made one.
- `reachability`: `from_entry` (reached from the entry of the program), `from_framework_callback` (reached from a method that the framework calls), `not_from_entry` (not reached from an entry). `not_from_entry` does not mean the code is dead: a function given to a framework as a value (a handler registered with a router) is not counted as an entry. `reachability_note` says why.
- `confidence`: `no_uncertainty_on_path` (nothing on the path could not be solved) or `requires_review` (something could not). It is decided by `uncertainties` alone, and `reference_notes` are not counted. **It is not a judgment of safety**: it says only that no note sits on the path, and nothing about what was missed off the path.
- `uncertainties`: what could not be solved on that path. Read here first.
- `reference_notes`: reference information (see "Reference notes" below). It does not affect `confidence`.
- `dispatch_widened`, `dispatch_candidates`: for calls through an interface or a function value, how many calls went on as if they reach all of several candidates, and the largest number of candidates. A finding with 0 here is a good one to start reading with.
- `shared_state`: the ground of a flow through a package variable (the number of functions that write to the variable).
- `models`: the models that decided something on the path (source, sink, sanitizer, propagator) and their `origin` (`human`, `llm` and so on). `llm_influenced` is true when even one rule that an LLM decided is in.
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

The cause is that of the first step, on the way back to the argument, that is not a plain copy. A flat step takes over the cause of the step it read.

```sh example
rivus analyze -rules rules.yaml -pass-stats ./cases/callbacks
```

An extract of the output (`flat_causes` of the finding, and `flat` of the steps):

```json
"stats": { "flat_outputs": { "model": 1, "operation": 2, "other_step": 1 } }
"flat_causes": ["operation"]
{ "desc": "call example.com/cases/cases/callbacks.Through$1", "flat": "operation" }
```

## uncertainty

Each has `kind`, `attributable_to`, `detail` and a place (`func`, `position`, `symbol`). `attributable_to` says whose reason it is that it could not be solved:

- `target`: a property of the code under analysis (reflection, a value read from configuration, a call out of the code). Reading the code decides it.
- `rivus`: a limit of rivus (no model, a limit, an approximation, a construct the extractor could not read).
- `mixed`: both (the callee is decided at run time, and so on).

The list of kinds (in the order of the table `internal/taint/kinds.go` in the code):

| kind | attributable_to | What it says |
|---|---|---|
| `config_read` | target | the value is read from configuration, and its origin is outside the code read (a note that appears only when tracing where a value used for a branch comes from; it does not appear for where a sink's argument comes from) |
| `exported_api_param` | target | an argument of a public function of a library; the origin of the value is on the calling side |
| `global_var` | target | the value comes from a package variable, and the places that write it are listed |
| `reflection` | target | reflection: what happens is decided at run time |
| `ffi_boundary` | target | the call leaves the language |
| `stored_data_boundary` | target | a trip to and from a data store; the origin of the value read back is not followed |
| `missing_source` | target | a part of the code under analysis is missing (generated code not yet generated, a package that cannot be loaded) |
| `closed_world_assumed` | target | a call of a class member was made a direct call, but there is evidence that code that could not be read may inherit it (Dart) |
| `dynamic_dispatch` | mixed | the callee is decided at run time (rivus's, when there are 0 candidates). One decided by a single candidate is not shown in findings and paths |
| `assumed_call` | mixed | a closure whose call site is not visible was treated as called where it was made |
| `unresolved_callee` | mixed | the callee of a function value is decided at run time, and the candidates could not be narrowed |
| `concurrency` | mixed | a place that depends on the order of execution (goroutine, channel, callback); the order is not handled. In the steps of a path it appears in `reference_notes`. In the overall `uncertainties` it appears for a read where "a sink reads the cell of an object that this function made, nothing is in it yet, and the summary cannot carry the sink to what a later caller puts in" (`holds nothing yet` in `detail`) |
| `unmodeled_library_call` | rivus | a library call has no model, and rivus does not know how the taint passes |
| `dependency_body_unread` | rivus | among the candidates of an interface that has a model, there is a function of a dependency whose body was not read |
| `project_body_unread` | rivus | the extractor could not read the body of a function of the project |
| `context_dependent_sanitizer` | target | a value that went through an escaping function (`json.Marshal`, `html.EscapeString` and so on). Whether it is harmless depends on the context of the output: harmless in an HTML body, it may be dangerous in an attribute value, a URL (`javascript:`) or a script. `detail` says in which context it is not enough. It appears in a finding's `uncertainties` only for findings of category xss (for the other categories it stays only in the `notes` of the path's step) |
| `model_approximation` | rivus | a flow model declares itself an approximation |
| `numeric_stop` | rivus | the source's data became a number or a bool, and is not followed beyond (the default) |
| `unsupported_construct` | rivus | a construct the extractor could not lower |
| `depth_limit` | rivus | cut off by a limit or by time (`detail` says why) |
| `recursion_approximation` | rivus | a group of recursive functions did not reach a fixed point and stopped with an approximation |
| `container_element_imprecision` | rivus | the elements of a container are not told apart |
| `access_path_truncated` | rivus | the path went through an access path cut at the depth limit |
| `pointer_alias` | rivus | it passes a place where a write or a read through a pointer was approximated with an alias |
| `char_transform` | rivus | one character read from a text went into the place of a number or a bool (`-char-taint`; on by default when Go alone is read) |
| `func_value_into_dependency` | rivus | a function value of the project's code was passed to a function of a dependency that has no model |
| `field_imprecision`, `field_unresolved`, `named_unresolved` | rivus | how a sink pointed at by a field or a named argument was pointed at did not match |
| `global_holds_nothing` | rivus | a function wrote taint to a variable that a rule declared as holding nothing |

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
- When `summary.incomplete` is `true` (exit code 4), the list of findings is partial. Pass on `incomplete_reasons`. It is also `true` when there is a package that could not be read (a type error and the like) or a Dart project where `dart pub get` was not run (no `.dart_tool/package_config.json`), and the reason is `unread_package:<package>:<type_error|dependency_error|not_read|package_config_missing>` (the 11th and later are `unread_package:<N>-more`).

## summary

| Field | What it holds |
|---|---|
| `findings` | the number of findings |
| `incomplete`, `incomplete_reasons` | whether the analysis did not finish, and why |
| `program` | the number of all uncertainties (`total`, `by_kind`, `by_attribution`) |
| `on_findings` | the number per kind of the uncertainties on the paths of findings |
| `rivus_share`, `depth_limit_share` | of all uncertainties, the share that is rivus's and the share that is `depth_limit` |
| `functions_cut` | Functions that a limit stopped (the work limit `budget`, `-func-timeout`, `-timeout`): their summaries may miss flows (also `incomplete_reasons`). `{functions, project, dependencies, top}`; `top` is up to ten `{func, package, dependency, limit, avoid_with, has_model, treated_as}`, the project's first. When only functions of dependencies were stopped (by `budget` or `-func-timeout`), rivus leaves those functions out, as a package declared with `-body-replaced` is, and analyses everything again (at most three analyses in all; the first result and the partial summaries are not used): a call of one is the model's row, or an `unmodeled_library_call` note. Such an entry has `treated_as: "unread_dependency"`, `has_model` says whether a model has a row for it (a row is what would say what it does), and `summary.reanalysis` `{rounds, removed: [{round, functions, top}], body_replaced}` says how many analyses were made and what each left out (`body_replaced` are the packages to give `-body-replaced` so that one analysis is enough: it leaves the whole package out, more than the functions). A function left out by `budget` makes no `incomplete`; one left out by `-func-timeout` does (`func_timeout`: the clock depends on the machine); a function of the project that is stopped, a stop of the whole run, and a third analysis that still stops new functions do (exit 4). Findings may be lost by leaving a function out: say so. A function of the project has no `avoid_with` (its body is always read). Also one note on stderr. Absent when no function was stopped |
| `numeric_stops` | the number stopped at a number or a bool (`char_reads` is for the functions that read one character at a time) |
| `model_stops` | where models took a label off data that reached them, one row for each model: `{symbol, role, origin, sites, labels, origins}` (`sites` is the number of calls, `origins` the source sites the data came from). A sanitizer of any origin (a built-in one too) is counted; a pure model or a flow that leaves an operand out only when it is not a built-in one. It does not say whether the data would have reached a sink: a finding that a model removed leaves no other trace, so before saying "no finding", read this and check the rows of the models that stopped data from a source you care about (`origin` says who decided them). Without the field, no model removed anything. The findings are not changed by it |
| `unread` | what was not read (languages, packages and so on). `skipped_languages` carries the reason |
| `categories_excluded` | the number of findings removed by `-categories` and the like |
| `dispatch_candidates`, `value_candidates`, `dispatch_candidates_applied` | the distribution of the number of candidates of calls through an interface or a function value |
| `go_version`, `dart_version` | the version of the language under analysis, and the version that rivus checked (`match`) |
| `sinks_suppressed_by_condition` | the number of calls taken off the sinks by a condition of a rule (`unless_header_set`, `unless_arg_value`, `unless_arg_entry`). A list of `{lang, category, reason, count}`, where `reason` is `header_set` (a constant header Set earlier in the same function), `arg_value` (a constant argument) or `arg_entry` (an entry of a constant map). A call taken off stays in neither findings nor uncertainties, so before saying "there is no xss finding", see whether this number is not 0, and pass on the premise that was taken off (`references/rules.md`). The list of calls (file and line) is not printed. It is not printed when no call was taken off |
| `unmatched_rules` | of the rules given with `-rules` and the project's rules, the rows of source, sink and sanitizer that matched nothing in the code analysed. A list of `{role, kind, symbol, type, file}` (`kind` for a source only, `type` for a source of `param_type` only). Not matched = no function, call, argument or variable type of that name in the code. It is a sign that the rule has no effect, so look at it before saying "no finding". A rule written with a name that a library exposes (Rust's `pub use`, Dart's `export`) is read as the name at the place of definition and matches only when the extractor gives the alias (if it does not, write it with the name at the place of definition). Built-in rules, rows with no name (field, marker, `extends` and the like) and rows of `match: implementations` are not counted (`/v*` is read as any major: `/v2` or more, and it does not match a module with no major). One line (up to the first 10) is also printed on stderr. The exit code and the findings do not change. It is not printed when no rule is unmatched |
| `packs` | of the packs that rivus bundles (the model of one library; they come in only when the program read uses them), the ones that came in this run. `loaded` is a list of `{pack, how, used_in, example_caller, dependencies, verified_versions, outside_verified_versions}` (`pack` is `language/name`; `how` is `auto` (the program uses it and it came in) or `explicit` (put in with `-rules builtin:name`); `used_in` is `project` when the project's code uses it, and `dependency` when only the code of the dependencies read does (not printed when it was put in with `-rules builtin:` and nothing uses it); `example_caller` is one unit of those who use it; `dependencies` has the name, the version and the `range` of the dependency (`in_range`, `outside_range`, `unknown_version`)). When `outside_verified_versions` is `true`, the version in use is outside the range the pack was checked for: it was put in, and whether its rows fit has not been checked. `excluded` is the packs taken off with `-rules-exclude`, `deps_unread` the lock files that could not be read (`{lang, file, reason}`; the versions of that language's libraries are not known) and the modules of a loaded Go pack that go.work replaces (`{lang, module, reason}`; the version of the build may not be the code that is read. The note "no lock file" appears only when a pack of that language came in). `not_loaded` is a pack of a library that the project names but that did not come in (by the manifest's way of choosing before choosing by use, it would have come in; not all packs are listed), `{pack, library, reason, candidate}`. `reason` is `no_use_in_program` (no use in what was read), `beyond_read_depth` (it may be beyond the bodies that were not read; only with `-no-deps`, `-dep-depth` or a declaration of replacement. For Go it is what is in the import graph; for Dart and Rust it is only a name in the manifest or the lock, and `candidate` is `true`), `excluded` (`-rules-exclude`). Except for `excluded`, one line is also printed on stderr. `reading` is how it was read when the uses were counted (`no_deps`, `dep_depth`, `body_replaced_declarations`), and is the premise for reading `beyond_read_depth`. The libraries in use are decided from the program read (the manifest is not looked at), and only the versions are taken from the go build and the lock files. It does not go to the network. It is not printed when there is nothing to say |
| `memory_*`, `gc_cpu_fraction` | how memory was used. When `memory_limit_exceeded` is `true`, the limit was exceeded |

Fields not here (`closed_world`, `extractor`, `body_replaced_ignored` and so on) are printed only when there is something to say. Fields increase with versions (`schema_version` changes), so for all of them look at the output itself. `unread`, `categories_excluded` and `dart_version` are also not printed when there is nothing to say.
