# stats: what the run did

`stats` of the output says how the analysis ran (not the content of the findings, but the cost and the convergence). It is not needed to read findings, so read it when a run is heavy, does not finish or stopped.

```sh example
rivus analyze -rules rules.yaml -rules rules.rules.yaml -pass-stats -detail summary ./cases/hello
```

`-pass-stats` (for development) adds `pass_changes` (the summaries that changed in each pass), `unmodeled_top` (the top of the functions with no model that the taint reached), `packages_top`, `slowest_funcs`, `largest_scc_packages` and `summary_sizes`. The findings are the same.

| Field | What it says |
|---|---|
| `functions`, `passes`, `reanalyses` | the number of functions analysed, the number of times the whole was repeated, the number of times a function was solved again |
| `converged` | whether it converged. If `false`, see `unstable` (the functions that still changed in the last pass; up to 10), `unstable_count` and `not_converged` |
| `duration_ms`, `own_spent_ms`, `dep_spent_ms` | time (the whole, the own code, the dependencies; the last two are the sum of all workers) |
| `levels`, `largest_scc`, `largest_scc_deps`, `widest_level` | the shape of the call graph. The size of the largest recursive lump is the main factor of time |
| `budget_exhausted`, `func_timeouts`, `run_timeouts` | the number of functions stopped by the limit of work, by the time of each function, and by the time of the whole |
| `func_timeout_overshoot_ms`, `timeout_overshoot_ms` | the time by which `-func-timeout` (one analysis) and `-timeout` (the whole) were exceeded before stopping. Not printed when the limit was kept. The clock is looked at in the middle of the work, so the stop is not exact |
| `load_dependent` | if `true`, some function was stopped by the clock, or the run by `-stop-memory`, and the result depends on the load of the machine |
| `timed_out` | stopped by `-timeout` |
| `summary_elems`, `summary_steps`, `largest_summary`, `largest_summary_elems` | the size of the functions' summaries (where time and memory go) |
| `summary_sink_reaches` | the number of ways from a parameter to a sink that the functions' summaries hold, over all functions; `summary_elems` and `adds_total` do not count them |
| `largest_sink_summary`, `largest_summary_sink_reaches` | the function whose summary holds the most of those ways, and their number (a tie: the smaller name) |
| `summary_elem_bytes_est`, `cell_paths_total`, `largest_cell_paths` | a rough split of the memory: `summary_elem_bytes_est` is `summary_elems` times the size of one element record (a lower guide: the shared steps are left out); `cell_paths_total` is the (root, path) cells built by all the function analyses, `largest_cell_paths` the most in one analysis (cells live while a function is analysed, then are freed; a worker can hold several analyses at once, as a callee may be analysed while its caller is). Counts, the same on any machine |
| `spec_value_applies` | in an analysis solved again with a function value passed, the number of times the call of a function value applied a summary (linear in the number of callers; the amount of work) |
| `adds_total`, `adds_max_single_run`, `adds_max_function_total`, `adds_per_function` | the number of elements put in sets (the amount of work; it does not depend on the machine) |
| `value_candidates_examined`, `capture_scan_elems` | the candidates of the calls of function values that were gone over (to make the list of a call, and each time a summary is solved at the call) and the elements of summaries gone over to see which captured variables a summary uses (the amount of work; it does not depend on the machine) |
| `findings_built`, `path_steps_total` | the number of findings built (before narrowing by `-categories`), and the total of the steps of the paths that the findings kept (they do not depend on the machine) |
| `ir_bytes`, `extractor_ms`, `read_ms` | Dart and Rust only. The bytes of the IR the extractor wrote, the time of the extractor, the time rivus took to decode the IR (not including the time waiting for the extractor to finish writing. A clock. With the IR on disk the two may overlap) |
| `extract` | what each extraction cost, one entry for each language read (but see the end of this row): `language`; `stage_ms`, the time of each stage (Go: `load`, `lower`; Dart: `list`, `resolve`, `deps`, `index`, `lower`, `finish`; Rust: `cargo_check`, `merge`); `packages`, `files`, `functions`, the totals (`files`: Dart, the files read; Go and Rust, the files that hold a function, so do not compare it across languages); `top_packages`, the 20 packages (crates for Rust) with the most bytes of IR (Go: the most functions), each `{package, dep, files, functions, ir_bytes}` (`dep` is absent for the project's own; `ir_bytes` is the bytes of the functions' records, absent for Go, which has no stream, so the sum is less than `ir_bytes` above). The times are clocks of this machine. With `-v` the same is printed on stderr, and `rivus index` prints the first line of it. An extractor that writes no such line (one of your own) has no entry |
| `scc_coarsened`, `out_widened_funcs`, `out_widened_outputs` | the number of big lumps solved coarsely, the number of outputs widened (a pair with the record of `depth_limit`) |
| `dropped_globals` | the variables not followed because of a rule with `holds: nothing`, and the number of functions that wrote them |
| `tests_skipped` | what was not read without `-tests` |
| `dispatch_candidates`, `dispatch_not_narrowed` | the distribution of the candidates of dynamic calls, and the calls whose candidates were not narrowed (Rust) |

When `converged` is `false`, `budget_exhausted` or `func_timeouts` is not 0 (of the last analysis: functions of dependencies stopped in an earlier one were left out and analysed again, `summary.reanalysis`), or `load_dependent` is `true`, the list of findings is not complete. Say so together with `summary.incomplete`.
