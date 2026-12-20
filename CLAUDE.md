# rivus

## Versions

rivus is before 1.0, so a minor raise stands for a major one. The skills of `skills/` are released with rivus under the same tag, and `rivus skill check` lets a skill and a rivus work together only when their major and minor versions are the same (patch may differ).

- Change the flags of a command, the shape of an output (the JSON schemas, `rivus.result/N` and the like) or an exit code with no backwards compatibility: raise minor (the release pull request of tagpr gets the label `tagpr:minor`), and fix `skills/` in the same release. Never raise major for now.
- A change that only adds (a flag, an output field or row, a feature) is a patch: a minor raise makes `rivus skill check` answer 10 for every installed skill of the earlier minor.
- A change of a default behaviour that changes the number of findings is made known even as a patch: say it in the title and the body of the pull request, which tagpr turns into the CHANGELOG and the release notes.

`rivus skill check <SKILL.md>` answers 0 (major and minor are the same), 10 (they differ), 11 (it cannot tell: a skill not installed from a Release, or a rivus that is not a Release build) and 1 (the file cannot be read). 10 and 11 are not used for other errors, so that an old rivus without `skill check` is not read as "cannot tell".

## Documents

The repository keeps only what its users use (`skills/`, the README files), short explanations for whoever fixes the tools as code comments (a package's `doc.go`, a function's comment), and these rules. A plan, a check at the end of a goal, an investigation or a table of numbers at a point in time goes in the body of a pull request, not in the repository. A comment says why, not which goal.

## precheck

A change under `internal/taint/`, `internal/valuecalls/`, `internal/sg/`, `internal/packs/` (and the models in `internal/packs/files/` and `internal/model/builtin/`) or `cmd/rivus/` can change the amount of summary, and the pull request's CI (`-short`) does not run `TestSelfAnalysisConverges`. `scripts/bench/precheck.sh` therefore runs it once on the base and once on the change, one after the other (the part `self`), and prints the time, `summary_elems`, the number of functions and `summary_elems` per function of both; write them in `## precheck`. The ratio to the base is what is watched: above +5% `summary_elems` the body says which function's summary grew and why (the script warns); above +15% the script fails: do not mark the pull request ready, stop and ask the user. A change that only adds rivus's own code, with no change of what the analysis means, passes when `summary_elems` per function did not grow. The absolute limit is 193000 `summary_elems` (the reference of 2026-12-20: 81 s, 154500, 4074 functions): it is the last stop before the 300 s clock of the test, so when the code nears it, show that the value per function did not grow before the limit is raised (the user raises it). The script also fails when `TestSelfAnalysisConverges` fails (its own 300 s clock): stop and ask. The time moves with the load of the Mac, so it never fails the script: above 187 s the script only warns that the mark to measure memos is passed. No CI job or shard is added for it.
