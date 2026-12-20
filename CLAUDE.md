# rivus

## Versions

rivus is before 1.0, so a minor raise stands for a major one. The skills of `skills/` are released with rivus under the same tag, and `rivus skill check` lets a skill and a rivus work together only when their major and minor versions are the same (patch may differ).

- Change the flags of a command, the shape of an output (the JSON schemas, `rivus.result/N` and the like) or an exit code with no backwards compatibility: raise minor (the release pull request of tagpr gets the label `tagpr:minor`), and fix `skills/` in the same release. Never raise major for now.
- A change that only adds (a flag, an output field or row, a feature) is a patch: a minor raise makes `rivus skill check` answer 10 for every installed skill of the earlier minor.
- A change of a default behaviour that changes the number of findings is made known even as a patch: say it in the title and the body of the pull request, which tagpr turns into the CHANGELOG and the release notes.

`rivus skill check <SKILL.md>` answers 0 (major and minor are the same), 10 (they differ), 11 (it cannot tell: a skill not installed from a Release, or a rivus that is not a Release build) and 1 (the file cannot be read). 10 and 11 are not used for other errors, so that an old rivus without `skill check` is not read as "cannot tell".

## Documents

The repository keeps only what its users use (`skills/`, the README files), short explanations for whoever fixes the tools as code comments (a package's `doc.go`, a function's comment), and these rules. A plan, a check at the end of a goal, an investigation or a table of numbers at a point in time goes in the body of a pull request, not in the repository. A comment says why, not which goal.

## Self-analysis (CI)

A change under `internal/taint/`, `internal/valuecalls/`, `internal/sg/`, `internal/packs/` or `internal/model/builtin/` (not its `_test.go` and `testdata/`) can change the amount of summary, so the pull request's CI runs `TestSelfAnalysisConverges` too (the filter `self` of the job `changes`; it runs in the shard it is pinned to, not in a job of its own). A push to main runs it always and keeps the numbers as the artifact `self-analysis`; `scripts/ci/self-check.sh` reads the base commit's artifact, so the base is not run again (no artifact: "base なし", only the limit is judged). It writes `summary_elems`, the number of functions, `summary_elems` per function and their ratio to the base in the job's summary; write them in `## CI の測り`.
- More than +5% `summary_elems` against the base: a warning. The body says which function's summary grew and why.
- More than +15%: CI fails, unless `summary_elems` per function did not grow (rivus's own code grew, not the work for each function) or the user approved it by the file `scripts/bench/self-approved/<PR>.json` (`{"pr": N, "max_elems": M, "reason": "..."}`, `N` the same as in the file name; one file for each pull request; only the user writes it, as `loosen.json`). Without one, do not mark the pull request ready: stop and ask.
- 193000 `summary_elems` is the last stop before the 300 s clock of the test (the reference of 2026-12-20: 81 s, 154500, 4074 functions): over it CI fails; the user raises it (`SELF_MAX_ELEMS` of `scripts/ci/self-check.sh`).
- The time is recorded and never judged.

## Measuring: CI, not this machine

Measure in CI (user, 2026-12-20: precheck made the Mac so heavy that other tasks stopped). A change under `cmd/`, `internal/` or `extractor/` (not a `_test.go`, `doc.go`, a README, `testdata/`) runs the combos' ratchet in the pull request's CI too, for the languages `scripts/ci/bench-langs.sh` picks (one language's files: that language; files tied to none: all), in the jobs `bench` as they are.
- Check locally only: the unit tests, the fixtures the change touches, and the programs (`benchcmp programs` for the languages of the change). Do not run the full ratchets (flow, combos, self) locally; `scripts/bench/precheck.sh` is no required step.
- When you must run a bench locally (CI cannot run it, or you look for a cause): only the part you need, with `scripts/bench/precheck.sh -only go:async,self` (the cells of `-only` are the same measurements as in a full run), one at a time on the whole machine and never in the background beside another measurement. `precheck.sh` enforces it: it takes a lock shared by every worktree (`PRECHECK_LOCK_DIR`, default `/private/tmp/claude/rivus-precheck.lock` on macOS, `/tmp/claude/...` elsewhere: the one place every agent's sandbox and the user can write) and waits, saying so, while another run holds it; and it limits the cores to `PRECHECK_CORES` (default 4: `GOMAXPROCS`, `CARGO_BUILD_JOBS`, `RAYON_NUM_THREADS`). Not stopping the other tasks comes first.
- The first failure of CI on a draft is a measurement, not a mistake. When a ratchet fails only because the numbers are better than, or differ from, the baseline, take that run's numbers with `scripts/bench/from-ci.sh <run-id>`, commit them to the same pull request and let CI run once more. When a number moved to the worse side, stop and ask (with the rows and why); `control_ok` does not go down.
- A pull request is ready when its CI is green. Its body has `## CI の測り` (in place of `## precheck`): the link to the CI run on the head, precision and recall (the programs), the drift (`hop_is_edge`, `same_calls`, `traced_in_calls`), and for the self-analysis its `summary_elems`, ratio to the base and `summary_elems` per function (above).
