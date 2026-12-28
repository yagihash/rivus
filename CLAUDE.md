# rivus

## Versions

rivus is before 1.0, so a minor raise stands for a major one. The skills of `skills/` are released with rivus under the same tag, and `rivus skill check` lets a skill and a rivus work together only when their major and minor versions are the same (patch may differ).

- Change the flags of a command, the shape of an output (the JSON schemas, `rivus.result/N` and the like) or an exit code with no backwards compatibility: raise minor (the release pull request of tagpr gets the label `tagpr:minor`), and fix `skills/` in the same release. Never raise major for now.
- A change that only adds (a flag, an output field or row, a feature) is a patch: a minor raise makes `rivus skill check` answer 10 for every installed skill of the earlier minor.
- A change of a default behaviour that changes the number of findings is made known even as a patch: say it in the title and the body of the pull request, which tagpr turns into the CHANGELOG and the release notes.

`rivus skill check <SKILL.md>` answers 0 (major and minor are the same), 10 (they differ), 11 (it cannot tell: a skill not installed from a Release, or a rivus that is not a Release build) and 1 (the file cannot be read). 10 and 11 are not used for other errors, so that an old rivus without `skill check` is not read as "cannot tell".

## Documents

The repository keeps only what its users use (`skills/`, the README files), short explanations for whoever fixes the tools as code comments (a package's `doc.go`, a function's comment), and these rules. A plan, a check at the end of a goal, an investigation or a table of numbers at a point in time goes in the body of a pull request, not in the repository. A comment or a test's name says why or what it checks, never which goal, task, pull request, review, person or date of decision (`scripts/ci/comment-leak.sh` finds the goal and task numbers and the date of a decision in comments).

## Self-analysis (CI)

A change to a Go file under `cmd/`, `internal/` or `scripts/` (the Go code of the module is the input of the self-analysis), to `go.mod` or `go.sum` (the bodies of the dependencies are read one level deep), or to another file under `internal/taint/`, `internal/valuecalls/`, `internal/sg/`, `internal/packs/` or `internal/model/builtin/` (in both cases not `_test.go` and `testdata/`), can change the amount of summary, so the pull request's CI runs `TestSelfAnalysisConverges` too; so does a change to `scripts/ci/self-check.sh`, to try the judgement on real numbers (the filter `self` of the job `changes`; it runs in the shard it is pinned to). A CI run of a push to main always runs it and keeps the numbers as the artifact `self-analysis` (a push whose run was cancelled while it waited, because a newer push came, has no numbers); `scripts/ci/self-check.sh` reads the artifact of the main run of the base commit (none: the latest successful main run before it, and the warning and the failure then say which commit it is and how many commits main took since, whose changes are in the ratio too; no run at all: only the limit is judged) and writes `summary_elems`, `summary_sink_reaches` (the ways from a parameter to a sink that the summaries hold), the number of functions, both per function and their ratio to the base in the job's summary, with a row for the number of uncertainties and the five largest kinds (recorded, never judged).
- The work, `adds_total`, is what stands for speed: the same tree gives the same number, which the time does not. Over 14,000,000 CI fails (`SELF_MAX_ADDS` of `scripts/ci/self-check.sh`; no approval file raises it, only a change of that number, and the user decides it; over 95% of it: a warning; stats without it fail). More than +5% against the base: a warning; more than +10%: CI fails unless the approval file below has a `max_adds` that covers it.
- More than +5% `summary_elems` against the base: a warning.
- More than +15%: CI fails, unless `summary_elems` per function did not grow (rivus's own code grew, not the work for each function) or the file `scripts/bench/self-approved/<PR>.json` (`{"pr": N, "max_elems": M, "max_sink_reaches": S, "max_adds": A, "reason": "..."}`, `N` the same as in the file name; `max_elems` approves `summary_elems`, `max_adds` approves the growth of `adds_total`, and a value the file does not name is not approved) approves it.
- `summary_elems` per function over 50 fails CI (`SELF_MAX_PER_FUNC` of `scripts/ci/self-check.sh`; only the user raises it; stats without a usable `functions` fail too). The total `summary_elems` has no limit of its own: it is recorded and shown.
- `summary_sink_reaches` is judged as `summary_elems` is in the three rows above, on its own: the same percentages against the base (its approval is `max_sink_reaches`; a base without it: its growth is not judged), and a limit of its own of 150 per function (`SELF_MAX_SINKS_PER_FUNC` of `scripts/ci/self-check.sh`; only the user raises it).
- The time is recorded and never judged. The clock of the test (`-timeout 20m`) only stops a run that does not end. A run where `func_timeouts` is not 0 warns: its numbers depend on the load of the machine.

## Measuring

A change under `cmd/`, `internal/` or `extractor/` (not a `_test.go`, `doc.go`, a README, `testdata/`) runs the combos' ratchet in the pull request's CI too, for the languages `scripts/ci/bench-langs.sh` picks (one language's files: that language; files tied to none: all), in the jobs `bench`. `scripts/bench/from-ci.sh <run-id>` writes the baselines from the numbers of a CI run, and prints on stdout the block for `## CI measurements` (precision and recall of the programs, the three drift counts, the self-analysis numbers): paste that block into the pull request body as it is, also when no number moved.
