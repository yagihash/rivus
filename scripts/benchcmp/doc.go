/*
benchcmp compares the output of `rivus analyze` and `rivus graph calls` with the ground truth of rivus-bench (the flows, the calls and the combos per context) and classifies every row of the ground truth. The ground truth is not made from the output of rivus. It is the gauge of the bench: CI (the jobs bench-flow, bench-flow-default and bench-combos) and the site of Pages (scripts/ci/pages*) show what it measures, and the ratchets keep it from getting worse. The numbers are in the logs of CI and on Pages, not here.

# Commands

	benchcmp -bench <rivus-bench> [-rivus rivus] [-lang go,dart,rust] [-tsv rows.tsv] [-summary summary.md]   run rivus on the fixtures (RIVUS_BENCH is the default of -bench)
	benchcmp -truth <rivus-bench>/truth/go -results <dir> -bench <rivus-bench> [-tsv ...]                   compare outputs of rivus that were saved
	benchcmp calls -bench <rivus-bench> [-rivus rivus] [-lang go,dart,rust] [-tsv FILE] [-summary FILE] [-json FILE]   the calls
	benchcmp combos -bench <rivus-bench> [-rivus rivus] [-lang go,dart] [-dir arg|ret|both] [-calls=false] [-default-flags] [-tsv FILE] [-calls-tsv FILE] [-json FILE] [-summary FILE]
	benchcmp programs -bench <rivus-bench> [-rivus rivus] [-lang go,dart,rust] [-calls=false] [-default-flags] [-tsv FILE] [-calls-tsv FILE] [-json FILE] [-summary FILE]
	benchcmp std -bench <rivus-bench> [-rivus rivus] [-lang go,dart,rust] [-tsv FILE] [-json FILE] [-summary FILE]
	benchcmp ratchet -rows rows.tsv [-baseline scripts/bench/baseline.json] [-langs L] [-update]
	benchcmp ratchet -base <baseline.json of the base> [-baseline ...] [-warn [-rows rows.tsv]]
	benchcmp calls-ratchet -counts calls.json [-baseline scripts/bench/calls-baseline.json] [-langs L] [-update]
	benchcmp calls-ratchet -base <calls-baseline.json of the base> [-baseline ...] [-warn]
	benchcmp combos-ratchet -counts combos.json [-baseline scripts/bench/combos-baseline.json] [-langs L] [-dir arg|ret|xmod] [-default-flags] [-update]
	benchcmp combos-ratchet -base <combos-baseline.json of the base> [-baseline ...] [-warn]
	benchcmp programs-ratchet -counts programs.json [-baseline scripts/bench/programs-baseline.json] [-langs L] [-default-flags] [-update]
	benchcmp programs-ratchet -base <programs-baseline.json of the base> [-baseline ...] [-warn]
	benchcmp std-ratchet -counts std.json [-baseline scripts/bench/std-baseline.json] [-langs L] [-update]
	benchcmp std-ratchet -base <std-baseline.json of the base> [-baseline ...] [-warn]

The truth directory holds <fixture>.flow.jsonl; the results directory holds <fixture>.json, the output of `rivus analyze` on that fixture. -results needs -bench (or $RIVUS_BENCH), because the correction of the places (below) needs the source of the fixtures. -tsv writes a line per row (columns lang, fixture, kind, id, func, source, sink, flow, implicit, class, line_only, approx, uncertainty_kinds, type, sink_type, ordered by lang, fixture, id; scripts/ci/pages-build.sh reads the first columns by position, so a new column goes last). -summary writes the Markdown counts per language, kind and class (the standard output by default, "-" is the standard output too, empty writes none).

A measurement that a clock limit changed (-func-timeout and the like) is a failure: when `stats` of the output has load_dependent true, func_timeouts or run_timeouts of 1 or more, or timed_out true (an old rivus without load_dependent is judged by the counts), the language exits non-zero, prints no counts, and `ratchet -update` writes no baseline. The result would depend on the load of the machine and would not be deterministic. The message names the fixtures and the counts of `stats`.

The files that start the measurement: `make bench-flow` and `make bench-calls` (scripts/bench/flow.sh and calls.sh) run it in the commit of rivus-bench named by scripts/bench/rivus-bench.version, and scripts/ci/bench-flow.sh, bench-flow-default.sh, bench-combos-measure.sh and bench-combos.sh run it in CI. Every measurement here passes the flags of rivusFlags, which include -numeric-taint; only -default-flags leaves it out.

# The std functions

`benchcmp std` measures the model of the standard library: the fixtures of rivus-bench's `stdlib/<lang>/<kind>/` (kind: strings, format, encoding, errors) call one std function and nothing else, and the ground truth (`stdlib/<lang>/truth/<kind>.flow.jsonl`) says what the real function does with the value, decided by running it. A fixture is a package main of the module of rivus-bench (Go), a Dart package or a Rust crate named after its kind, so the rules and the places are those of the flows. The std functions have no ground truth of their calls (a std call cannot be observed by the probe; the callee is named by `std_func` of a flow row), so only the flow rows are read. Each row says its function (`std_func`, `std_pkg`) and its `carry`: `whole` (the sink holds the source string), `part` (a piece of it), `derived` (an int that the value decides: a length, an index; a flow, counted by itself so that its misses can be read) and `none` (the result does not depend on the source: a control, `flow: false`). The classes are those of the flows, counted per language, kind and carry (std.json, rows.tsv with the function of every row). A language that has no `stdlib/` tree in the checkout is reported as having no ground truth and is not measured. It is measured with the flags of `bench-flow` (with -numeric-taint: a derived row is an int); the default flags are not measured.

The ratchet (`scripts/bench/std-baseline.json`, `benchcmp std-ratchet`, `scripts/ci/bench-std.sh`) keeps silent_miss, false_positive, match and match_caveat of every language, kind and carry as the ratchet of the flows does, and a carry is its own entry so that a gain in one cannot hide a loss in another. The job bench-std (scripts/ci/bench-std-measure.sh) runs it for every language in one job; Dart and Rust need their extractors, built in the job as bench-programs does.

# Types of the values

Every row of the ground truth has "type", "int" or "string" (the type of the value). "sink_type" is there only when the type of the sink differs from that of the source. A row without "type" (a ground truth older than the one that has it) is a failure: counting it as int would mix the string rows into the int rows. summary.md has a section per type. The ratchet does not split by type: it counts every row of a language.

A measurement is made in two ways: with -numeric-taint (every row) and with the default flags of a user (the string rows only; see "Default flags"). The source and the sink of a string row are sourceString() and sinkString(v) (a function of the package of the fixture in Go, package:rivus_bench_rt/rt.dart#sourceString and #sinkString in Dart, <crate>::rt::source_string and sink_string in Rust), added to the rules of the measurement (rules.go.yaml.tmpl, rules.dart.yaml, rules.rust.yaml.tmpl, and the combo rules rules.combo.*). Without them rivus knows no string source and every string row would be a silent miss, a hole of the measurement and not a miss of rivus.

# Classes of a flow row

"With uncertainty" is counted differently for a row that was detected and for one that was not.

  - A detected row (flows or not): the `uncertainties` of the finding that matches the source and the sink of the row (the notes of the path, such as container_element_imprecision, included) are not empty. Of several matching findings, one with an uncertainty is enough. The uncertainties of the whole result are not read: the confidence of a finding is already requires_review because of its own, and a note of a path means something only where it changed the result, so it is not in the list of the whole.
  - A row that was not detected: an uncertainty of the whole result that has a place in a file of the fixture, in the `func` of the row or in a function of the fixture that it calls (directly or not). Places outside the fixture (harness/rt), an uncertainty on a call of a harness function (a symbol that starts with package:rivus_bench_rt/ or <module>/harness/; the call is in the fixture, but it is not about the function of the row), and one with no place are not counted.

The same definition is used for rows that flow and rows that do not.

	class (TSV)               the row         rivus              uncertainty
	match                     flows           detected           none
	match_caveat              flows           detected           some
	silent_miss               flows           not detected       none
	uncertain_miss            flows           not detected       some
	false_positive            does not flow   detected           none
	uncertain_false_positive  does not flow   detected           some
	control_ok                does not flow   not detected       (any)
	implicit_reported         flows, implicit detected           (any)
	implicit_not_reported     flows, implicit not detected       (any)

An implicit flow (`implicit: true`; rivus is designed not to model implicit flows) is in the last two classes and is not mixed into silent_miss. A row that does not flow is classified normally even when it is implicit.

# Callees of a row that was not detected

The JSON of `rivus analyze` has no call graph. The source of the fixture (fixtures/go/<fixture>/*.go) is read with go/parser: the functions that the body of a function names (a call, or a function passed as a value) and the methods named m in `x.m` (the type of x is not resolved, so every method of that name) are collected and closed transitively. It is deterministic whatever the order of the files. Because types are not resolved, a local variable that hides a function name counts as a callee, and a call through an interface or through a function outside the fixture (a callback) is not followed. This is used only for a row that was not detected, and errs toward more uncertainty: a silent miss comes out fewer, and the row moves to uncertain_miss. The column `approx` is true for a row whose uncertainty would go away with the callees that identifiers name (without the guess of `x.m`): "it may go away when resolved exactly"; the class does not change. summary.md has the counts of it per class ("approx"). Dart does not resolve callees (it reads only the uncertainties that have a place in a file of the fixture inside the `func` of the row), and the `approx` of a detected row is always false. The column `line_only` marks a row whose line matches and whose column does not (a LineOnly row); it stays in its class and summary.md gives it as a separate count.

# Places

A finding matches when the file (name), the line and the column of its source and sink are those of `source` and `sink` of the row.

  - The ground truth is the start of the expression (the column of `s` in `source()`, of `a` in `a.b()`); columns start at 1 and count bytes.
  - rivus points at the opening parenthesis of a call. So the source of the fixture gives a table from the position of the parenthesis to the start of the call expression (Source.startOf), and the place of rivus is corrected with it before the comparison. A row with several sources or sinks on a line (`sink(source() + source())`) is not mixed up. A place that is not a call is compared as it is. A row of the ground truth without a column (only file:line) is compared by line.
  - A row found by line and not by column (a suspect of a misreading of places) is counted on the standard error.
  - Dart and Rust have no such correction and no callees; they compare by line.

# Default flags

`benchcmp -default-flags` runs `rivus analyze` with rivusFlags less -numeric-taint (-no-builtin-sources-sinks -no-project-rules) and outputs only the rows of type string. `make bench-flow BENCH_FLOW_FLAGS=default` measures this way. In CI the job bench-flow-default (scripts/ci/bench-flow-default.sh) does it, apart from bench-flow (together they ran long), writes bench-out/default/ (rows.tsv, summary.md; the line `- flags:` at the top of summary.md says the flags that were used), and ci-ok waits for both. The site reads it too ("the default flags" table below the table with -numeric-taint; it is not in history.jsonl).

  - The int rows are out of scope: with the default flags rivus does not follow int values (-numeric-taint is that switch), so a miss on an int row is the result of choosing the flags, not a miss of the analysis, and counting them would take the meaning from the number of silent misses. The number of rows left out is on the standard error.
  - A ground truth without string rows is a failure.
  - It is kept by a ratchet too: scripts/bench/baseline-default.json (same shape as baseline.json, counting the string rows only). Updated with `BENCH_FLOW_FLAGS=default gmake bench-flow BENCH_OUT=bench-out/default` and then `gmake bench-baseline-default`. In a pull request bench-flow-default.sh also checks the baseline against the base's (-base; skipped when the base has no baseline-default.json). warn and fail are as for baseline.json.
  - To say whether something works with the default flags, run `rivus analyze` without -numeric-taint; a number from `make bench-flow` is always with -numeric-taint.

# Ratchet of the flows

scripts/bench/baseline.json holds, per language (go, dart, rust), these counts of rows.tsv:

	silent_miss     the main index (an explicit flow lost without a word; implicit flows are another class). Fails when it grows.
	false_positive  kept (a structural false positive). Fails when it grows.
	match           kept (detected, no uncertainty). Fails when it falls.
	match_caveat    kept at the same value. It can improve in two ways (it grows when rows move in from uncertain_miss, it falls when they move to match), so it is not judged by size: a count that differs from the baseline fails.

`ratchet` judges (CI's bench-flow calls it). `-langs go,dart` compares only the measured languages (for the jobs split by language): a language named and not measured, not in the baseline, or with no rows is a failure, and so is a language measured but not named; it cannot be used with -update or -base; the scripts of CI pass BENCH_LANGS as it is (calls-ratchet has it too). `-update` rewrites the baseline from the result. `-base` checks that the baseline of a pull request is not worse than the base's.

  - A worse count fails and says which index of which language went from what to what.
  - A better count fails too while the baseline differs from the value, so that the gain is taken into the baseline and kept.
  - A match_caveat that differs from the baseline, up or down, fails with `(changed)`; the baseline is rewritten in the same pull request, so that it does not stay old and mislead the comparison before and after.
  - A language measured and not in the baseline, or in the baseline and not measured, fails (-update writes the measured languages only and keeps the others).
  - The same input gives the same judgement (no random numbers, no clock).

# Rules for the baseline files

These hold for scripts/bench/baseline.json, baseline-default.json, calls-baseline.json and combos-baseline.json.

  - Every field is a field that the ratchet judges. A number that is not judged is not put there: it cannot be compared with a measured number, so after an update nobody notices that it went old. A number that is only read (uncertain, extra_unprobed, lines of calls.json, ...) goes in the body of the pull request with the run it was measured in (a run of CI, the commits of rivus and rivus-bench). TestRealBaselinesHoldOnlyJudgedFields (real_baselines_test.go) checks the fields of the first three files against the judged fields and that moving any field by 1 makes the ratchet fail; TestRealCombosBaseline does it for combos-baseline.json (the file is the same bytes as -update writes, and every number moved by 1 fails).
  - When a baseline is updated, every field is rewritten: `-update` (`make bench-baseline`, `make bench-baseline-default`, `benchcmp calls-ratchet -counts calls.json -update`, `benchcmp combos-ratchet -counts combos.json -update`) writes it from the measured counts. Do not add and subtract a field by hand: a baseline made by adding the growth to an old number does not match what was measured.
  - A number is the measurement of CI. For a language or a flag that cannot be measured on a machine (Rust, the default flags) the number of the log of the job of CI is written, and when the local number differs, CI's is taken. Rust depends on the CPU: fixtures have code under #[cfg(target_arch = "x86_64")], which is out of the MIR on aarch64, so the baseline is the one of CI (Linux, x86_64).

# Checking the baseline itself (-base)

A change of baseline.json to a worse value would pass the comparison with the measured result. So the CI of a pull request (scripts/ci/bench-flow.sh) compares baseline.json of the base commit with that of the pull request.

  - It fails when silent_miss or false_positive grew in any language, match fell, or a language of the base disappeared; the message says the language, the index and the values. A better or equal value passes. match_caveat has no worse direction, so it does not fail here: the languages that moved from the base and the values are only written in the log (that the baseline of the pull request equals the measured count is checked by the comparison above, with -langs too).
  - ci.yml passes the sha of the base in the env BASE_SHA. When it cannot be had this fails (it is not passed in silence). A push to main has nothing to compare and skips, and says so in the log.

A change of only the definition or the ground truth is a warning. When a pull request changes scripts/benchcmp/** or scripts/bench/rivus-bench.version, and also changes none of the code of the analysis (cmd/**, internal/**, extractor/**) nor what can change the result (go.mod, go.sum, Makefile, scripts/ci/bench-*.sh, ...), the check is a warning and not a failure (scripts/ci/bench-base-mode.sh decides, bench-flow.sh adds `-warn -rows`). The warning writes the worse index and the rows of its classes (language, fixture, id, source -> sink, class; when match fell, the rows of match_caveat, silent_miss and false_positive) in summary.md and the log. The baseline has only counts, so the rows are taken from the rows.tsv of this measurement; the rows that moved are told in the body of the pull request by comparing the classes before and after.

  - Why: so that a change of the definition or the ground truth is not in one pull request with a change of the analysis. A worse analysis cannot be hidden, and is not missed at the approval. rivus-bench.version is in the list because a new rivus-bench with more rows can make the baseline worse. The two paths are paths that a person has to approve at the gate (the user sets that up).
  - Any other change that makes a baseline worse fails as before.
  - The changed files are `git diff --name-only $BASE_SHA...HEAD` (fetched when the checkout is shallow). When they cannot be had, or nothing changed, it falls to the failing side.
  - An unreadable baseline, and a language of the base that is gone from the baseline of the pull request, fail even when the rest is a warning.
  - scripts/ci/bench-base-mode.sh and its test (bench-base-mode_test.sh) treat scripts/benchcmp/* as a definition, doc.go included.

# Loosening a baseline

When a baseline really has to move in the worse direction (the version of rivus-bench was raised and the ground truth has more rows, for example), a developer does not loosen it. The pull request stops with a question that says which index of which language moves, and why. **Only the user loosens a baseline**; the check is the brake for that, and it is not weakened to let a change through.

# Updating a baseline

 1. `make bench-flow` (rivus-bench at the commit of scripts/bench/rivus-bench.version) writes bench-out/rows.tsv.
 2. `make bench-baseline` rewrites scripts/bench/baseline.json.
 3. Say in the body of the pull request why it got better (which change), and commit baseline.json in the same pull request. Take a worse number into the baseline only with its reason in the body and a review. A raise of the commit of rivus-bench that moves the numbers goes the same way, in the same pull request.

# Calls (benchcmp calls)

The gauge of the call graph. Each row of the ground truth truth/<lang>/<fixture>.calls.jsonl (a calling place `site` and a called function `callee`, observed by running) is matched with the call edges of rivus (`rivus graph calls`) and classified. It is apart from the table of the flows and does not touch its classification: a flow reaches by another path when one call is missing, and this counts the missing edges directly.

			class                the row                 rivus
			edge                 explicit call           the edge from the site to the callee exists
			uncertain            explicit call           no edge, but the site has an uncertainty
			silent_miss          explicit call           neither an edge nor an uncertainty (a silent lack of an edge)
			implicit_edge        implicit: true          an edge exists
			implicit_uncertain   implicit: true          no edge, an uncertainty at the site
			implicit_no_edge     implicit: true          neither (the silent_miss of an implicit row, not mixed into silent_miss)
			extra                (not a row)             an edge that the ground truth does not have
			static_edge, static_uncertain, static_silent_miss     rows with "derived": "static" (below)

	  - An implicit call (defer, a getter, the toString of an interpolation: a call that the source does not write) is counted in its own columns, as with the flows.
	  - A site with several callees (a call of an interface or of a function value) is a row per callee in the ground truth. For each row it looks whether the edge to that callee exists; for a row with no edge the uncertainty of the site is the same whatever the callee.
	  - A row is per (site, callee, implicit, stmt). Two rows of the same place and callee that differ only in implicit (a defer and an explicit call) are both edge/implicit_edge when one edge exists (an edge does not say whether it is implicit).
	  - "The uncertainty of the site" is an uncertainty of `rivus analyze` whose place (file, line, column) is the calling place. One with no place, and one on a call of a harness function (isHarnessSymbol), is not counted. A mark of `unresolved` of `rivus graph calls` (a call with no callee, no_candidates) counts as an uncertainty of the site, too: the analysis puts an uncertainty only on a function that a value flowed through, so a call with no candidates in a function that no value flows through (`errors.Unwrap(w).Error()`) has only the mark of the graph as its record.
	  - The column `detail` says the facts of rivus: for edge, implicit_edge and extra the kinds of the edge (static, interface, value; comma-separated), for the others the kinds of uncertainty of the site. The source goes first: analysis:<kind> for an uncertainty of the analysis, graph:<reason> for a mark of the graph.
	  - -tsv has the columns lang, fixture, site, callee, implicit, class, detail (ordered by lang, fixture, site, callee; for extra and extra_unprobed the callee is the place and the name of the declaration of the edge's callee, implicit false). -summary (standard output by default) is a table per language, -json the counts per language (lines, edge, uncertain, silent_miss, implicit_edge, implicit_no_edge, extra, extra_unprobed, static_edge, static_uncertain, static_silent_miss).
	  - Per fixture it runs `rivus analyze -detail summary -graph` (the uncertainties and the graph with edges) and `rivus graph calls` (the edges), with the flags of the flow measurement (rivusFlags, -numeric-taint included) and the same rules. An incomplete analysis, or a clock limit that took effect, is a failure.
	  - A count of rows of the ground truth that differs from the count of classified rows is a failure (a row that cannot be classified is not dropped in silence). A language with no fixtures or that cannot be analysed fails and is not skipped.
	  - The same input gives the same output (rows in a fixed order, no random numbers, no clock).
	  - -analysis-dir DIR (also of the flow measurement) keeps the output of `analyze` of each fixture in DIR/<lang>/<fixture>.analysis.json and the graph in <fixture>.graph.db (`rivus analyze -graph FILE`, which writes the graph of `rivus index -taint -graph` after the analysis, with the candidates found from the cells of function values). `benchcmp calls -analysis-dir DIR` reads these and runs no extraction of its own, so a fixture is extracted once; without the files it runs `analyze -graph` itself. Only scripts/ci/bench-flow.sh decides BENCH_ANALYSIS_DIR (flow.sh and calls.sh pass it as -analysis-dir); `make bench-flow` and `make bench-calls` alone run their own. The second run of BENCH_CALLS_REPEAT=1 drops it and does everything again. cmd/rivus/analyze_graph_test.go keeps `analyze -graph` and `index -taint -graph` the same in `graph calls` (and the resolved rows of `index` in `analyze -graph`).

## Comparing the places of calls

  - Go: `site` of the ground truth is the start of the call expression and that of rivus the opening parenthesis; Source.startOf turns the parenthesis into the start, as with the flows, and file, line and column are compared. The callee is the place of the name of the declaration (fixture.go:5:6), the same on both sides.
  - Dart and Rust: the source is not read, so a site and a callee are compared by line (the site of rivus is the parenthesis, the callee is the start of the declaration, and neither is the column of the ground truth).
  - A file is compared by its name (dep/dep.go is dep.go) here. The combos compare the relative path in the fixture (below).
  - The way places are taken differs between the ground truth and rivus in a few forms, and is corrected before the comparison (every one is a row for which rivus has the edge and only the way of taking the place made it not match):
  - Go defer: `site` of the ground truth is where the call ran (the return or closing brace that ends the function), and `stmt` is the place of the defer statement; rivus puts the edge at the defer statement. For a row of kind defer the edge at `stmt` counts as the edge of the row, too (CallTruth.matches).
  - The implicit rows lazy-init and std-callback (Dart): the ground truth has a row where the call ran and rivus puts the edge elsewhere (`late int l = init();` is at the read for the truth and at the declaration for rivus; in `[5].map(Box.new).toList()` the truth is the `toList` that runs it and rivus the `map`). For these two kinds only, an edge that would be an `extra` (it matches no row and is inside a function that ran), whose callee is the same and that is in the same statement, counts as the edge of the row (implicit_edge) and leaves `extra` (CallTruth.sameStmtConvention). The same statement: for lazy-init the line of the edge is the line of `stmt`; std-callback has no `stmt`, so the line of the edge is the line of `site` or the one before it (a chain of calls goes on to the next line). An edge to another callee, in another statement, or of another kind is not matched.
  - The body of a Go range-over-func: the callee of the ground truth is the place of the `for` (range-body) and the declaration of rivus the place of the `range` keyword; Lang.Decl (Source.normalizeDecl in Go) corrects the place of the declaration to the `for`.
  - Go edges with no place: the edge by which a range-over-func calls the iterator and the edge by which a package calls `init` have no `site` in `rivus graph calls`. Only rows of kind range-func, init-func and import-init (implicit) are matched with an edge with no place (noSiteKinds). The edges of the wrappers and thunks that the compiler adds (no place) are not matched to the rows of calls of the standard library (fmt, sort, errors).
  - Dart annotated methods: rivus puts the declaration of a method at the line of its first annotation (@override) and the ground truth at the line of the name; when the place of the callee starts with `@` it is corrected to the first line that is not an annotation (dartDeclPlace; one line of annotation only).

## The range of extra

The ground truth records only calls from the fixture to a function that is defined in the fixture and has a probe, so not every edge of rivus can be an `extra`. An edge is an `extra` (one per site and callee) only when it matches no row and all of this holds:

 1. the calling place and the declaration of the callee are in a file that the ground truth of the fixture names (the file of the site or of the callee of a row). Edges to and from the standard library, the harness and the driver (main.go, main.dart) are not compared.
 2. the calling place is inside a function that ran: the caller and the callee of an edge that matched a row. The flow variants (flow_*, ctrl_*) are not run by the observation of calls, so a call in them is not in the ground truth and is not an extra.

The limit of this range: a function that ran but has no edge that matched a row is not seen as having run (its extra edges are not counted). An edge of a branch that did not run, and an edge to a candidate that was not called in a call of an interface or of a function value, are counted as `extra` (the ground truth is what ran). `extra` is a fact that rivus has; it does not decide that it is wrong.

## extra_unprobed (edges the ground truth cannot have)

An `extra` whose callee is a constructor with no probe is counted as `extra_unprobed` and not as `extra`. rivus-bench puts probes (`p('fixture.dart:L:C name')`) only in functions with a body, and records only calls to functions with a probe; a constructor without a body gets no row when it is called. An edge of rivus is a fact, and neither right nor wrong here.

The rule (CallResult.unprobed; it does not depend on a type name or a count): the ground truth has truth/dart/_bodiless_ctors.json (the Dart constructors without a body; the elements have fixture, line, col, type, name, kind), and the callee is in it (Lang.Bodiless; Dart only, dartBodiless).

 1. The name of the callee is the `name` of the list (T, T.named, T.new; a name-less one is compared without `.new`). The id of the callee is what is after the `#` of rivus.
 2. It is an element of that fixture and the line of the declaration is the same. Where rivus has no place for the declaration (a default constructor that the compiler makes, 1:1) the line is not compared. The column is not (rivus points at the head of the declaration for an `extension type` and the like).

A checkout without the list fails `benchcmp calls`; it does not count them as `extra` in silence. An edge that fails either condition stays an `extra`. `extra_unprobed` is not a row of the ground truth (it is not in `lines`) and shows in the class of calls.tsv, the fields of calls.json, calls-summary.md and Pages. The rows of the static derivation (below) cover the constructors that a row can match; the mechanism is kept because an edge of a call that no row has (a call through a tear-off) would otherwise be an `extra` and look like a mistake of rivus.

The combos have no _bodiless_ctors.json. They read the probe at the head of the functions of the fixture (Go `rt.P("<file>:<line>:<col> <name>")`, Dart `p('...')`) and make an edge to a function without a probe (the `sink` of the context pkg, a constructor with no body, a constructor of the compiler at 1:1) an extra_unprobed.

## Static rows (derived: static)

A row of truth/dart/*.calls.jsonl with `"derived": "static"` is a call to a constructor with no body. It was read from the source and not taken by running, so a call in code that no run reaches may be there; a call through a tear-off has no row. benchcmp reads `derived` (a value other than static is a failure) and counts these rows apart from the observed ones: classes static_edge, static_uncertain and static_silent_miss, in the class column of calls.tsv, the fields of calls.json and the "static" columns of calls-summary.md. They are not in lines, edge, silent_miss nor the implicit columns. The baseline keeps static_edge and static_silent_miss only when it has them.

They are compared as the observed rows (the line of the calling place, the place of the callee), widened in two ways, for static rows only, because the constructor that the compiler makes (`class Box {}` has `Box()`) has no place and rivus puts it at 1:1:

 1. The callee: when the callee of rivus is at 1:1 and its name (T, T.new) is the name of the row, it matches the callee of the row (the declaration of the class).
 2. The calling place: for a row of kind super-ctor (the implicit constructor of a class calls the constructor of its parent) an edge of rivus whose calling place is 1:1 matches too (the callee is compared). A row has no caller, so one edge matches one row, and an edge only one row (two subclasses of one parent with one edge: one static_edge and one static_silent_miss).

# Ratchet of the calls

scripts/bench/calls-baseline.json is the baseline of the calls. It has, per language (go, dart, rust), these numbers of calls.json, judged by `benchcmp calls-ratchet` the same way as the flows:

			silent_miss, implicit_no_edge        lower is better. Kept (the main indexes; implicit_no_edge is not mixed into silent_miss)
			edge, implicit_edge                  higher is better. Kept
			static_silent_miss, static_edge      lower / higher is better. Kept, only when the baseline has them
			extra                                lower is better. Kept (the extra edges of rivus), only when the baseline has it
			uncertain, implicit_uncertain, extra_unprobed, static_uncertain, lines     only read, not judged (calls-summary.md and Pages)

	  - uncertain is not kept because a silent_miss that moves to uncertain is "fewer silent misses" and an edge that grows makes uncertain fall. extra is kept as the number of extra edges on the side of rivus, once the misses on the side of the ground truth and the edges that only differ in how places are taken were taken out. extra_unprobed is an edge that the ground truth cannot have and does not say whether rivus is good, so it is only read. lines is decided by the ground truth. When a field for the lack of the ground truth (extra_unprobed now) grows, whether it says that rivus is good or not decides whether it is kept or only read.
	  - A larger extra than the baseline fails, a smaller one asks for an update of the baseline. A language whose baseline has no extra is not kept on it (as for static_*; a pull request that adds it is not worse than the base), but a pull request that removes an extra once put in fails. When a new version of the ground truth moves extra (it added edges, say), the -base comparison is a warning, as for the other numbers, in a pull request that changes only scripts/bench/rivus-bench.version or scripts/benchcmp/** (bench-base-mode.sh). The body of the ratchet (the baseline equals the measured numbers) is not a warning, so such a pull request does `-update` and says in its body the numbers that moved and why.
	  - A worse number fails. A better number fails too until the baseline is rewritten (`benchcmp calls-ratchet -counts bench-out/calls.json -update`, committed in the same pull request). A language in only one of the two, and a language of calls.json with no rows of the ground truth, fail. On success it says the languages and the number of rows that it compared.
	  - The CI of a pull request also checks that calls-baseline.json is not worse than the base's (`benchcmp calls-ratchet -base BASE_FILE -baseline PR_FILE`; skipped when the base has no baseline yet; a warning in a change of the definition or the ground truth only, which bench-base-mode.sh says). Only the user loosens it; the way is the one of the flows ("Loosening a baseline").
	  - scripts/ci/bench-calls.sh calls it. The reason of a failure and the languages and rows compared are in the section "ratchet" of calls-summary.md. A failure of the ratchet is reported after the check that runs twice (BENCH_CALLS_REPEAT=1).
	  - A pull request that changes the numbers of calls (mends an edge, raises the ground truth, raises the commit of rivus-bench) rewrites the baseline in the same pull request ("Updating a baseline": `-update`, then the numbers that moved and why in the body). The numbers are those of `make bench-calls`.

Measurement conditions of the calls: `benchcmp calls` runs `analyze` with the flags of rivusFlags (so with -numeric-taint), like the flows. CI reads the extraction that bench-flow saved (-analysis-dir) and is expected to get the same numbers; when it does not, CI fails and `-update` brings the baseline in line.

# CI and Pages

The job bench-flow of CI (and the build of Pages, from the result of CI) runs scripts/ci/bench-calls.sh after the measurement of the flows (from scripts/ci/bench-flow.sh). It writes calls.tsv, calls.json and calls-summary.md in bench-out/, and fails when no row was classified, when a language has no rows, when a row has an unknown class, or when calls.json and calls.tsv disagree in a count; the ratchet fails a worse number. The numbers are on Pages (the section `calls`, `calls` of coverage.json, `calls` of each line of history.jsonl) with the commit of rivus and the commit of rivus-bench that measured them. BENCH_CALLS_REPEAT=1 runs twice and checks that calls.tsv and calls.json are the same bytes.

Where the numbers of the site come from: pages.yml measures nothing. On a push to main the jobs of CI measure (the flows, the default flags, the combos, the scale watch) and keep the results as artifacts (bench-flow-<lang>, bench-combos-<lang>, bench-flow-default-<lang>, bench-programs-<lang>, bench-scale-<lang>; kept 3 days; a pull request keeps nothing). pages.yml runs on workflow_run of the workflow CI when it completed, and builds only when the CI run was a push to main with the conclusion success. It takes the artifacts of that run (the head_sha is checked out), scripts/ci/pages-merge.sh puts the files of the languages into one bench-out (rows.tsv, calls.*, combos.json, combo-*.tsv, default/, programs/: rows.tsv, calls.tsv, programs.json and default/ of the programs) and scripts/ci/pages-build.sh only reads it. The artifacts are read as TSV, JSON and Markdown and never run. pages-merge.sh fails when an artifact is missing, when a file is empty, or when the commits that measured them (`- rivus:` and `- rivus-bench:` of summary.md) are not the same. A run that CI did not finish successfully publishes nothing (the page stays as it was), and a push whose CI skipped the measurement (a change that the measurement does not read) has no artifact, so the build says it does not publish and the deploy does not run. The scale watch is measured by bench-scale.sh in the job bench-flow of each language on a push to main (scalecmp; see its doc.go); a failed gate still makes the step succeed when scale.json says `"ok": false` with the shapes, so that CI is success and Pages shows "gate: failed"; a measurement that could not be made fails. The decision of the user: publish only when the conclusion is success, even if a job that has nothing to do with the measurement failed (the line of that commit is then missing from history.jsonl); a red main must not publish numbers whose page does not show that it was red. pages-paths.sh reads its whole input (no `exit 0` at the first hit, which would end `git diff` by SIGPIPE under pipefail), and the README of an extractor is a regular expression (the pattern of the first level only; deeper READMEs are not excluded, as `!extractor/<name>/README.md` of the filter `code` of ci.yml). The runs of workflow_run come in the order in which CI ended, so a build looks at the last line of the published history.jsonl and does not publish when its commit is ahead of the commit of this run (the `compare` status `ahead`); the lines of commits skipped are not made up later, because their artifacts go in 3 days.

# Combos (benchcmp combos)

rivus-bench has rows of "syntax x context" in combos/<lang>/ (combo-flow and combo-calls; the contexts of Go are call, closure, iface, field, elem, file, pkg, generic, ref; Dart has the same but ref; Rust has its own). A row has `ctx` (the context), `combo` (<lang>-<fixture>@<ctx>) and `hops`. `benchcmp combos` counts them in the classes of the flows (and the two implicit ones) and of the calls, **per context**. It is not mixed with the table, the TSV and the ratchet of the rows of truth/<lang>/. A language with no ground truth of combos is not measured; the summary says "no truth" and it is not a failure. -dir arg|ret|xmod|both picks the direction (arg: a value goes into a function; ret: it comes back; xmod: the function is in another module; the directions `ret` and `xmod` are columns of their own, `<lang>:ret` and `<lang>:xmod`).

  - Per fixture one `rivus analyze -graph` is run and `rivus graph calls` on its graph (the flags are flowFlags(), the same as the flows). The rules of classification are those above.
  - scripts/bench/flow.sh runs it after the flows and writes combo-rows.tsv, combo-calls.tsv and combos.json, and adds a section "combos (per context)" at the end of summary.md. With BENCH_FLOW_FLAGS=default the calls are not measured (-calls=false: the calls are measured with rivusFlags). On Pages it is the field `combos` of coverage.json and the section "combos (per context)" (a table of language x context), and history.jsonl gets the total per language (no context) as the field `combos`.
  - Differences from the rows of truth: a place is compared by its relative path in the fixture (fileKey): the carrier.go of the context file and the carrier/carrier.go of the context pkg would be one place by their base names. Files that rivus writes with an absolute path (harness, libraries) are still compared by base name. In Go the body of the context pkg calls the `sink` of the package below (<fixture>/carrier), so the rules (rules.combo.go.yaml.tmpl) make it a sink too; the source (LoadSourceTree) reads the .go files of the directories below, and a `carrier.CtxPkgE(...)` counts as a callee. In Dart combos/dart/fixtures has no pubspec.yaml, so it is copied into a temporary directory with fixtures/dart/pubspec.yaml (the path of the runtime made absolute) and `dart pub get --offline` is run before the analysis; the checkout of rivus-bench is not written.
  - extra and extra_unprobed have no context (they are not rows of the ground truth), so they are counted in the total of the language only.
  - The direction `xmod` is in combos-baseline.json as `<lang>:xmod` with the contexts `xmod` and `xwork` (Go: both; Dart and Rust: `xmod`), with `flow`, `calls`, `flow_default` and `extra` as the others. -dir both measures all three directions.
  - The direction `xmod` (combos/<lang>/xmod/, contexts `xmod` and `xwork`): a fixture is two modules with a manifest each, app/ (the driver and the rows) and lib/ (the callee), and the truth names the files below the fixture directory (app/fixture.go, lib/carrier/carrier.go). rivus is run from the module app (Go, Dart: -C <fixture>/app; the lib is read as the module that a replace or a path dependency points to) or from the workspace root (Rust), and the paths it prints are relative to that module or absolute for the other, so XmodSpec turns both into the names of the truth before the output is read (normalizeJSON, normalizeEdges). A row of the context xwork is in a directory of its own (<fixture>@xwork: a go.work joins app, lib and the runtime, with no replace), so a fixture is analysed once per context that has rows, and the rows are measured in the run of their context. Go has its own rules (rules.combo.go.xmod.yaml: the app is the module xmodapp, the lib xmodlib/carrier) and reads the sources with LoadSourceXmod. Dart is copied into a temporary directory with the path of the runtime made absolute in both pubspec.yaml, and `dart pub get --offline` is run in every app; the directory of the fixture is allowed as a place of dependencies (xmod_lib is a sibling package). Rust is copied as the combos of the context pkg are (the manifest names the runtime from the place that rivus-bench builds in) and uses the same rules.

## Ratchet of the combos

scripts/bench/combos-baseline.json holds, per language and per context, the numbers of combos.json (`benchcmp combos -json`); `benchcmp combos-ratchet` judges them. The rules are those of the two ratchets above, per context.

	{"go": {"extra": 0, "contexts": {"call": {"flow": {"silent_miss": 0, "false_positive": 0, "match": 0, "match_caveat": 0},
	                                          "calls": {"silent_miss": 0, "implicit_no_edge": 0, "edge": 0, "implicit_edge": 0, "static_silent_miss": 0, "static_edge": 0}}, ...}}}

(the shape only; the values are in the file)

  - flow: per context, the four of "Ratchet of the flows": silent_miss and false_positive fail when they grow, match when it falls, match_caveat when it differs from the baseline.
  - calls: per context, the kept fields of "Ratchet of the calls" except extra (the same directions). extra has no context, so it is one per language (`extra`). Numbers that are only read (uncertain, extra_unprobed, lines, control_ok, ...) are not there.
  - A better number fails too until the baseline is rewritten. A context (or language) measured and not in the baseline, and one in the baseline and not measured, fail. The name of a context is in the failing line as `go/call flow`, `go/call calls`, `go calls` (extra).
  - -langs is for the jobs by language (as in `ratchet`). A language with no combo ground truth (`no_truth` of combos.json) that is not in the baseline passes with "no truth"; one that is in the baseline fails. scripts/ci/bench-langs_test.sh checks that the languages of this file are those of the matrix of the job bench-combos (Go, Dart, Rust).
  - The direction `ret`: the column `go:ret` of a language has `flow` and `calls` per context and `extra` per language, counted apart and with a baseline of its own. A failing line says `go:ret/call flow`, `go:ret calls`. `-langs go` looks at `go:ret` and `go:xmod` too (withRet: when the baseline or the measurement has it). A direction with no ground truth goes in `no_truth` of combos.json as `<lang>:ret` and passes with "no truth". bench-langs_test.sh counts `go:ret` as Go.
  - A combos.json that did not measure the calls (-calls=false, the default flags) cannot be read without -default-flags.
  - The default flags (-default-flags): the combos.json of `benchcmp combos -default-flags -calls=false` (string rows only, no -numeric-taint, no calls) is compared with the field `flow_default` of the context in the same file. It is judged like `flow` (the same four) and a failing line says `go/call flow_default`. `-update` with -default-flags rewrites only flow_default and keeps flow, calls and extra (an -update without it keeps flow_default). A language with no string rows passes with "no string rows" when the baseline has no flow_default. -base reads both fields. In CI the job bench-flow-default runs `BENCH_FLOW_FLAGS=default scripts/ci/bench-combos.sh` on the measured combos.json.
  - -base: as `ratchet -base`. A worse number, and a context of the base that is gone from the baseline of the pull request, fail; a move of match_caveat is only in the log. It is skipped while the base has no file, and a warning (without the list of rows) in a change of the definition or the ground truth only.
  - CI: the job bench-combos (scripts/ci/bench-combos-measure.sh; one per language and direction: arg, ret and xmod of Go, Dart and Rust) measures only the combos with `BENCH_COMBOS=only make bench-flow` and runs scripts/ci/bench-combos.sh on its combos.json; the table of the combos is in the log of the job. The job bench-flow (`BENCH_COMBOS=without`) does not measure them. The result is in the section "ratchet (combos-baseline.json)" at the end of summary.md and in the log; when it fails, the measured numbers are written in the log in the form of `-update`.

# Programs (benchcmp programs)

rivus-bench has synthetic programs in programs/<lang>/<name>/ (reqhandler, cfgreader, eventloop, pipeline; Rust has no pipeline): layers stacked (decode, validate, a service behind an interface, a repository, closures, generics, fakes of the network, the file system and the database) with several sources and several sinks in one program, and the ground truth in programs/<lang>/truth/<name>.{flow,calls}.jsonl (prog-flow and prog-calls). The marks of program.json give the places of the sources and the sinks. `benchcmp programs` counts them per language and per program. It is apart from the table of truth/<lang>, from the combos and from their ratchets.

  - Running. Go: the program is a package main of the module of rivus-bench (its stubs.go defines source, sourceString, sink and sinkString), analysed in place; the rules (rules.prog.go.yaml.tmpl) name the four functions, and the value of a sink is its second argument (the first is the id of the call site). Dart: every file is copied into tmp/dart-programs/<name> with `import 'package:rivus_bench_rt/prog.dart'; ` put in front of its first line (the first line of a file is a comment, so no line moves; the take of rivus-bench does the same), next to the pubspec.yaml of fixtures/dart. Rust: every program is a crate at tmp/rust-programs/fixtures/rust/<name> whose root driver.rs (benchcmp writes it) includes the runtime (rt, progrt), the main file as the module prog and every other file as a module named by its path with "/" written "_" (fakes/db.rs is crate::fakes_db); every file starts with a `use` of the runtime, again in front of its first line. The root is not main.rs so that the files keep the names of the ground truth. Files that rivus prints with an absolute path in these copies are named by their path in the program (progRel; fileKey calls it), because the ground truth names fakes/db.dart and not db.dart.
  - Matching a flow row. A row is (scenario, source id, sink id), id `<scenario>--<source id>--<sink id>`; `func` is the entry function of the scenario. rivus analyses the whole program, and a finding names a source and a sink by their places, so the row is matched with the finding of the places of its source and its sink (Result.found), as every other row, and the classes are those of "Classes of a flow row" (the uncertainty of a row that was not detected is read in `func` and what it calls). A row with `flow: true` is match, match_caveat, silent_miss or uncertain_miss (implicit flows: implicit_reported, implicit_not_reported); a row with `flow: false` is a control and has a `reason` (sanitised, overwritten, other-field, wrong-instance, before-write, dead-branch, other-request), and is false_positive, uncertain_false_positive or control_ok. They are counted per program, and the controls per reason too.
  - control_shared. A control whose source and sink places are also those of a row that flows in another scenario (most of the other-request rows: the value of one request that another does not read) cannot be told from that row by places: rivus gives one finding for the pair of places. It is counted apart as control_shared (ProgRow.Shared, markShared) and is none of false_positive, uncertain_false_positive and control_ok, so a detected flow is never also a false positive. The ratchet does not judge it.
  - The hops. `hops` of a flow row are the layers it crosses (the call site and the callee of each). For a row that flows and was not detected (silent_miss or uncertain_miss), `cut` of the TSV is the first hop whose call row is not an edge (`<n>/<hops> <edge kind> <callee>`): the layer where the call graph breaks. It is empty when every hop has its edge, and the flow was lost inside a layer.
  - Calls rows. A row is counted once per distinct (site, callee, implicit, stmt): the ground truth has the same call once for each scenario that makes it. The classes, the places and the extra edges are those of `benchcmp calls`; an edge is an extra only in a file that the ground truth names and inside a function that ran. The programs have no probes, so there is no extra_unprobed.
  - Flags. As the other measurements: rivusFlags, -numeric-taint included, for every row and the calls; -default-flags leaves -numeric-taint out and measures the rows of type string only and no calls (the rows that are not string are counted in out_of_scope of the JSON).
  - Output. -tsv: a line per flow row (lang, prog, name, id, scenario, source_id, sink_id, func, source, sink, flow, implicit, class, reason, shared, hops, cut, uncertainty_kinds, type). -calls-tsv: lang, name, site, callee, implicit, class, detail. -json: per language `flow` (per program and in total: rows, classes with control_shared among them, reasons -> class -> rows) and `calls` (per program and in total, the fields of calls.json). -summary: the Markdown section. The same input gives the same bytes.

## Ratchet of the programs

scripts/bench/programs-baseline.json holds, per language and per program, `flow` (silent_miss, false_positive, match, match_caveat of the flow rows, judged as the rows of baseline.json, and control_ok: a control that rivus does not report, judged as match is, so that a precision lost to an approximation shows (fewer fails; more fails until the baseline is rewritten)), `calls` (silent_miss, implicit_no_edge, edge, implicit_edge, extra, judged as calls-baseline.json) and `flow_default` (the same five of the flow rows of type string measured with the default flags). `benchcmp programs-ratchet` judges them with the rules of the other ratchets, per program (a failing line says `go/reqhandler flow`, `go/reqhandler calls`, `go/reqhandler flow_default`): a worse count fails, a better one fails until the baseline is rewritten (`-update`; with -default-flags it rewrites flow_default only, and without it flow and calls only), a match_caveat that differs fails, and a program or a language that is on one side only fails. control_shared, uncertain_miss and uncertain_false_positive are only read. -langs is for the jobs by language; -base checks that a pull request does not make the file worse than its base (a warning in a change of the definition or the ground truth only, as for the others). The rules for the baseline files above hold for this one too (TestRealProgramsBaseline). scripts/ci/bench-programs-measure.sh (the job bench-programs of ci.yml, a language each) measures with `benchcmp programs` (with -numeric-taint and the calls, then the default flags) and runs scripts/ci/bench-programs.sh; the files it writes (programs.json, rows.tsv, calls.tsv, summary.md, default/) are kept as the artifact bench-programs-<lang> on a push to main, for Pages.

# Rust

`-lang rust` / `BENCH_LANGS=rust` measures the Rust fixtures. The three baselines baseline.json, baseline-default.json and calls-baseline.json have Rust. The default of BENCH_LANGS is go,dart, so that `make bench-flow` on a machine does not ask for the tools of Rust (a nightly and the extractor); for Rust pass BENCH_LANGS=go,dart,rust. The jobs of CI by language compare only their own language with -langs. Rust is compared by line, as Dart. It needs `rivus-rust` (-rust-extractor or RIVUS_RUST_EXTRACTOR) and its nightly. In CI the fixtures of rivus-bench are trusted code, so the extractor runs them on the host (RIVUS_UNSAFE_HOST_EXEC; see ci.yml).
*/
package main
