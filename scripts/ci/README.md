# scripts/ci

## Heavy measurements: measure.yml

`.github/workflows/measure.yml` runs one shape of scripts/scalecmp at a list of sizes, small to large, in one job (`scripts/ci/measure.sh`). It starts by hand only; it never runs on a push or a pull request, runs none of the jobs of CI, and is not needed by `ci-ok`.

- Each size runs rivus with `-timeout` and `-stop-memory`. The ladder stops at the first size that reaches one of them, and the sizes below it are the result. The job then succeeds; the result names the size where it stopped and why.
- `stopped_memory` / `stopped_timeout`: rivus stopped itself (a limit that was asked for). `killed`: a signal (the out-of-memory killer, the runner). `failed`: any other exit code, which fails the job.
- The result is the job summary (a table, with how the work grows: flat, linear, quadratic, cubic or worse) and the artifact `measure-<run id>` (`measure.json`, `measure.md`).
- When the runner itself dies, there is no summary and no artifact: only the log of the step is left. It says `... <knob>=<n> (i of m): starting` before each size (the last one is where it died) and has the row of the table of every size that ended.

### Starting a run

Only the operator starts it (the App of a developer cannot run a workflow). A task that needs a measurement pushes its branch (a draft pull request, or none) and ends with `status: "wait"`; the wait reason carries the command, ready to type:

```
gh workflow run measure.yml --ref <branch> -f lang=go -f shape=<shape> -f sizes=x1,x2,x4,x8 -f timeout=10m -f mem=12GiB
```

The operator starts it, and when it ends adds the run id to the body of the pull request and wakes the developer, who reads the artifact (`gh run download <run id> -n measure-<run id>`).

- `lang`: `go` or `dart`. `shape`: a name in one of `scripts/scalecmp/shapes*.json` (go: `shapes.json`, `shapes-heavy.json`, ...) or `shapes*-dart.json` (dart); a name that is in more than one file is refused.
- `sizes`: comma separated and growing; a number is the value of the knob of the shape, `xK` is K times its base.
- `timeout`: `-timeout` for each size (`10m`, `1h30m`). `mem`: `-stop-memory` for each size (default `12GiB`, the memory goal, which a standard 16GiB runner can check); pass a lower value to stop earlier.

### One run at a time

The workflow has the concurrency group `measure` with `cancel-in-progress: false`, so a second run waits for the first. GitHub keeps only ONE waiting run in a group: a third run cancels the waiting second one. Before starting, check that at most one run is going or waiting:

```
gh run list --workflow measure.yml --status in_progress --status queued --status waiting
```

### By hand

`scripts/ci/measure.sh <go|dart> <shape> <sizes> <timeout> <mem> <output directory>` is what the job runs; it checks every argument before it uses it.
