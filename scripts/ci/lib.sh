#!/usr/bin/env bash
# Shared by scripts/ci/*.sh (sourced, not run). The scripts are what the jobs of .github/workflows/ci.yml run; the workflow keeps the triggers,
# the permissions, the actions, the caches and the conditions, and nothing else. No script is given a secret.
#
# Rule: a script that passes has run something. The helpers below count what ran (packages that ran a test, tests that passed, directories
# that were prepared) and fail when the count is 0, so that a wrong filter or a renamed test cannot turn a job green by running nothing.
set -euo pipefail

# Every script runs from the root of the repository, whatever the directory it was called from.
# CDPATH= : a CDPATH from outside must neither print its target nor pick another directory.
ROOT=$(CDPATH= cd -- "$(dirname "${BASH_SOURCE[0]}")/../.." >/dev/null && pwd)
cd "$ROOT"

# The temporary directory of the runner (RUNNER_TEMP), or one that this machine gives.
TMP_DIR=${RUNNER_TEMP:-${TMPDIR:-/tmp}}

log() { echo "== $*" >&2; }
die() { echo "error: $*" >&2; exit 1; }

# need_nonzero <what> <count>: fail unless <count> is a number greater than 0.
need_nonzero() {
  local what=$1 n=${2:-0}
  case "$n" in
    '' | *[!0-9]*) die "$what: the count '$n' is not a number" ;;
  esac
  [ "$n" -gt 0 ] || die "$what: 0 — nothing ran, so this is not a pass"
  echo "$what: $n" >&2
}

# go_test_pkgs <go test args...>: run `go test` (without -v) and require at least one package that ran a test
# ("ok" lines that are not "[no tests to run]").
go_test_pkgs() {
  local out n
  out=$(mktemp "$TMP_DIR/gotest.XXXXXX")
  go test "$@" 2>&1 | tee "$out"   # pipefail: a failed go test fails the script
  n=$(grep -E '^ok[[:space:]]' "$out" | grep -vc 'no tests to run' || true)
  rm -f "$out"
  need_nonzero "packages that ran tests" "$n"
}

# go_test_timed <go test args...>: like go_test_pkgs, but with `go test -json`, so that the log says how long each test took. The log keeps what a
# plain `go test` prints (the lines of a package, and the whole output of a test that failed or never ended), then the 30 slowest tests and the time of each package
# (the order a change that makes tests shorter starts from).
go_test_timed() {
  local json rc=0 n
  json=$(mktemp "$TMP_DIR/gotest.XXXXXX")
  go test -json "$@" >"$json" 2>&1 || rc=$?
  # a line that is not JSON (the build failing before a test runs) is shown as it is
  jq -Rrj 'fromjson? // (. + "\n") | if type == "string" then . else
      select((.Action == "output" and .Test == null) or .Action == "build-output") | .Output end' "$json"
  # A test that started and has no result failed too: the process ended under it (the memory guard of the tests, os.Exit), and what it wrote is its output.
  jq -Rrn '[inputs | fromjson? | select(.Test != null)] | group_by([.Package, .Test])[]
      | select(any(.[]; .Action == "fail") or (any(.[]; .Action == "pass" or .Action == "skip") | not)) | .[0] | .Package + " " + .Test' "$json" |
    while read -r pkg t; do
      echo "--- output of the failed test $pkg $t"
      jq -Rrj --arg p "$pkg" --arg t "$t" 'fromjson? | select(.Action == "output" and .Package == $p and .Test == $t) | .Output' "$json"
    done
  echo "== the 30 slowest tests (seconds, package, test)"
  jq -Rr 'fromjson? | select((.Action == "pass" or .Action == "fail") and .Test != null and (.Test | contains("/") | not)) |
      "\(.Elapsed) \(.Package) \(.Test)"' "$json" | sort -rn | head -30 || true
  echo "== the time of each package (seconds)"
  jq -Rr 'fromjson? | select((.Action == "pass" or .Action == "fail") and .Test == null) | "\(.Elapsed) \(.Package)"' "$json" | sort -rn || true
  # the packages that ran a test (a package of "[no tests to run]" passes as a package, but has no test that passed: go_test_pkgs does not count it either)
  n=$(jq -Rr 'fromjson? | select(.Action == "pass" and .Test != null) | .Package' "$json" | sort -u | wc -l | tr -d ' ')
  rm -f "$json"
  [ "$rc" -eq 0 ] || return "$rc"
  need_nonzero "packages that ran tests" "$n"
}

# test_benchcmp <destination>: puts a built scripts/benchcmp at <destination> for a script test. scripts/ci/script-tests.sh builds it once and shares it
# ($BENCHCMP_BIN), so that the tests that need it do not each build the same binary; run alone, a test builds its own.
test_benchcmp() {
  if [ -n "${BENCHCMP_BIN:-}" ] && [ -x "$BENCHCMP_BIN" ]; then cp "$BENCHCMP_BIN" "$1"; else go build -o "$1" ./scripts/benchcmp; fi
}

# go_test_verbose <go test args...>: run `go test -v` (for a -run filter) and require at least one top-level test that passed.
go_test_verbose() {
  local out n
  out=$(mktemp "$TMP_DIR/gotest.XXXXXX")
  go test -v "$@" 2>&1 | tee "$out"
  n=$(grep -cE '^--- PASS' "$out" || true)
  rm -f "$out"
  need_nonzero "tests that passed" "$n"
}

# The log lines of bench-programs-measure.sh. They take the first rows inside awk (n++ < N), not with `| head`: under pipefail a head that closes the pipe early
# ends the producer with SIGPIPE (141) and fails the pipe. scripts/ci/pipefail-head_test.sh runs these functions themselves.
first_calls_rows() { # first_calls_rows <class> <calls.tsv>: the first 60 rows of the class (6th column)
  awk -F'\t' -v c="$1" '$6 == c && n++ < 60' "$2"
}
first_missed_flow_rows() { # first_missed_flow_rows <rows.tsv>: the first 80 rows that flow and were not found
  awk -F'\t' -v OFS='\t' '$11 == "true" && ($13 == "silent_miss" || $13 == "uncertain_miss") && n++ < 80 { print $1, $4, $9, $10, $13, $17 }' "$1"
}

# bench_base_sha: the commit that a pull request is compared with. The checkout of a pull request is the merge commit (refs/pull/N/merge) of the head and
# the main of that moment, while $BASE_SHA is the base the pull request was made on: main may have moved since. Compared with the old $BASE_SHA, the files
# and the baseline that main took in meanwhile look like this change's. So when HEAD is a merge commit, its first parent (that main) is the base for both the
# changed files and the baseline of the base; otherwise $BASE_SHA. (`cat-file -p` shows the parent lines of the commit object itself: in a shallow checkout
# `rev-list --parents` hides them.)
bench_base_sha() {
  local parents
  parents=$(git cat-file -p HEAD | sed -n 's/^parent //p')
  if [ "$(printf '%s\n' "$parents" | grep -c .)" -eq 2 ]; then printf '%s\n' "$parents" | sed -n 1p; else printf '%s\n' "$BASE_SHA"; fi
}

# bench_changed_files <base sha from bench_base_sha>: the files this change touches, one per line (empty when they cannot be known).
bench_changed_files() {
  local sha=$1 changed
  if [ "$sha" != "$BASE_SHA" ]; then
    # merge commit: the diff against its first parent is the change itself (both trees are at hand after the fetch of the base)
    git diff --name-only "$sha" HEAD 2>/dev/null || true
  else
    # not a merge commit: the merge base with $BASE_SHA; deepen HEAD itself (not `origin HEAD`, which is the default branch)
    changed=$(git diff --name-only "$BASE_SHA...HEAD" 2>/dev/null) || {
      git fetch --quiet --deepen=500 origin "$(git rev-parse HEAD)" "$BASE_SHA" 2>/dev/null || true
      changed=$(git diff --name-only "$BASE_SHA...HEAD" 2>/dev/null) || changed=""
    }
    printf '%s' "$changed"
  fi
}

# bench_extract_baseline <sha> <baseline path> <dest>: the baseline of <sha> (a directory of scripts/bench/baselines/<measure>, or a file) into <dest>; returns 2 when <sha>
# has none and 1 when it cannot be extracted (a half-read baseline must not be compared with).
bench_extract_baseline() {
  local sha=$1 path=$2 dest=$3
  case "$(git cat-file -t "$sha:$path" 2>/dev/null)" in
    tree)
      mkdir -p "$dest" || return 1
      git archive "$sha:$path" | tar -x -C "$dest"
      # a failure of git archive is in PIPESTATUS, not in the status of the pipe
      local st=("${PIPESTATUS[@]}")
      [ "${st[0]}" -eq 0 ] && [ "${st[1]}" -eq 0 ] ;;
    blob)
      git show "$sha:$path" >"$dest" || return 1 ;;
    *) return 2 ;;
  esac
}

# bench_ratchet_base <label> <baseline path> <rows.tsv> <benchcmp> <work dir> <missing: fail|skip>: the baseline against the baseline of the base
# (`benchcmp ratchet -base`) of the jobs bench-flow and bench-flow-default. It sets $base_out (the text for summary.md) and $base_status (0 or the exit
# status). Skipped on a push (no $BASE_SHA); in a pull request a baseline of the base that cannot be read fails, except that a base without the file is
# skipped when <missing> is skip. The mode (fail or warn) comes from scripts/ci/bench-base-mode.sh; when the changed files cannot be known it is fail.
# [subcommand] (default ratchet) is the subcommand of benchcmp: combos-ratchet for scripts/ci/bench-combos.sh, whose warning lists no rows (<rows.tsv> is not read).
bench_ratchet_base() {
  local label=$1 baseline=$2 rows=$3 benchcmp=$4 work=$5 missing=$6 cmd=${7:-ratchet}
  local base_file mode changed
  base_file=$work/base-$(basename "$baseline")
  local -a warn_args=()
  base_status=0
  if [ -z "${BASE_SHA:-}" ]; then
    base_out="$label: skipped (no BASE_SHA: not a pull request)"
    return 0
  fi
  local sha
  sha=$(bench_base_sha)
  # a public repository: no credentials are needed. The checkout has depth 1, so the base commit is fetched.
  # A fetch that fails is FAIL in both jobs, on purpose (the older bench-flow-default skipped it: that hid a base that could not be read; <missing> is
  # only for a base that has no baseline file). The base commit is not at hand in a depth-1 checkout, so there is nothing to compare with without it.
  if ! git fetch --quiet --depth=1 origin "$sha"; then
    base_out="$label: FAIL (could not get the base commit $sha)"
    base_status=1
    return 0
  fi
  local ext=0 ext_err=$work/base-extract.err
  # a half-written directory of an earlier try is not reused; one retry of an extraction that failed
  rm -rf "$base_file"
  bench_extract_baseline "$sha" "$baseline" "$base_file" 2>"$ext_err" || ext=$?
  if [ "$ext" -eq 1 ]; then
    rm -rf "$base_file"
    ext=0
    bench_extract_baseline "$sha" "$baseline" "$base_file" 2>"$ext_err" || ext=$?
  fi
  if [ "$ext" -ne 0 ]; then
    if [ "$ext" -eq 2 ] && [ "$missing" = skip ]; then
      base_out="$label: skipped (the base commit has no $baseline)"
    else
      # git's own words are kept, so that a failure that shows in one environment only can be told apart
      base_out="$label: FAIL (could not get $baseline of the base commit $sha: $(head -c 400 "$ext_err" | tr -c '[:print:]' ' '))"
      base_status=1
    fi
    return 0
  fi
  # the files this change touches; when they cannot be known the mode is fail (the stricter one)
  mode=fail
  changed=$(bench_changed_files "$sha")
  if [ -n "$changed" ]; then mode=$(printf '%s\n' "$changed" | "$ROOT/scripts/ci/bench-base-mode.sh"); fi
  if [ "$mode" = warn ] && [ "$cmd" = ratchet ]; then warn_args=(-warn -rows "$rows"); elif [ "$mode" = warn ]; then warn_args=(-warn); fi
  base_out=$("$benchcmp" "$cmd" -base "$base_file" -baseline "$baseline" ${warn_args[@]+"${warn_args[@]}"} 2>&1) || base_status=$?
  # an entry of loosen.json that nothing used is only a line among the others: say it at the top of summary.md too (and as an annotation), so that it is removed
  local unused
  unused=$(sed -n 's/^ *WARNING: \(.*scripts\/bench\/loosen\.json.*\)$/\1/p' <<<"$base_out")
  if [ -n "$unused" ]; then
    echo "::warning::$label: $unused" >&2
    base_out="**WARNING: $label: $unused**
$(grep -vF "$unused" <<<"$base_out")"
  fi
}

# Why the bench failed, kept until the end. A check that fails notes its lines here; scripts/ci/bench-step.sh prints all that was noted at the end of a step that
# failed, and scripts/ci/bench-reasons.sh at the end of the job and at the top of its summary. The steps of a job share the file through $RUNNER_TEMP.
bench_reasons_file() { printf '%s\n' "${BENCH_REASONS:-$TMP_DIR/bench-reasons}"; }

# bench_note <check> <lines>: one failed check and its lines.
bench_note() { printf '%s:\n%s\n' "$1" "$(printf '%s\n' "$2" | sed 's/^ */  /')" >>"$(bench_reasons_file)"; }

# The words of benchcmp for a language, program, kind or count that the baseline (or -langs) names and that was not measured or is gone: as bad as a worse count.
BENCH_LOST_LINE='it is in the baseline|gone from the baseline|neither in the baseline nor measured'

# bench_note_failure <check> <output of benchcmp>: the lines of the output that name a count or a language that differs from a baseline. It only says why a check
# that already failed did so: what fails is decided by benchcmp and the caller.
bench_note_failure() {
  local lines
  # the measured counts that a ratchet prints after its lines are not a reason
  lines=$(printf '%s\n' "$2" | sed '/^the measured counts/,$d' |
    grep -E "\((worse|better|changed)\)$|$BENCH_LOST_LINE|measured, but it is not in the baseline|FAIL \(" || true)
  bench_note "$1" "${lines:-no line names a count: read the output of this check above}"
}

# bench_run <name> <command>...: run the command and return its status. A failure that nothing noted (not a ratchet: a crash, a measurement that did not end) is
# noted by name, so that the list at the end holds every step that failed.
bench_run() {
  local name=$1 file before st=0
  shift
  file=$(bench_reasons_file)
  before=$(cat "$file" 2>/dev/null | wc -c)
  "$@" || st=$?
  if [ "$st" -ne 0 ] && [ "$(cat "$file" 2>/dev/null | wc -c)" -eq "$before" ]; then
    bench_note "$name" "failed (exit $st) without a count line: read its log above"
  fi
  return "$st"
}

# bench_reasons: everything noted so far and what to do about it; nothing when nothing was noted.
bench_reasons() {
  local file next
  file=$(bench_reasons_file)
  [ -s "$file" ] || return 0
  if grep -qE "\(worse\)$|$BENCH_LOST_LINE" "$file"; then
    next="a count got worse or is gone: fix the change, or stop and ask the user (only the user loosens a baseline)."
  elif grep -qE '\((better|changed)\)$' "$file"; then
    next="the counts only got better or changed: write the new baseline (scripts/bench/from-ci.sh ${GITHUB_RUN_ID:-<run-id>}) and commit it."
  else
    next="read the log of the checks named above."
  fi
  printf '== why the bench failed\n'
  cat "$file"
  # the advice about counts does not cover a failure that named none
  if [ "$next" != "read the log of the checks named above." ] && grep -qF 'without a count line' "$file"; then next="$next Also read the log of the checks that have no count line."; fi
  printf 'next: %s\n' "$next"
}

# bench_summary_add <file>: append to the summary of the job. In the job bench (BENCH_SUMMARY_LATER=1) the text waits for scripts/ci/bench-reasons.sh, which writes
# why the job failed above it: the summaries of the steps are shown in the order of the steps, so only one step can be at the top.
bench_summary_add() {
  if [ "${BENCH_SUMMARY_LATER:-}" = 1 ]; then
    cat "$1" >>"$TMP_DIR/bench-summary-later"
  elif [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
    cat "$1" >>"$GITHUB_STEP_SUMMARY"
  fi
}

# merge_json <combos.json, programs.json, axes.json or codegen.json>...: the files of the jobs (a language, a direction) as one document. scripts/ci/pages-merge.sh and scripts/bench/from-ci.sh
# share it, so that what the page is built from and what the baselines are written from are merged the same way.
merge_json() {
  jq -s 'def u($k): [.[][$k] // []] | add | unique;
    {rivus_flags: .[0].rivus_flags, languages: u("languages"), no_truth: u("no_truth"),
     flow: (map(.flow // {}) | add), calls: ([.[].calls // empty] | if length > 0 then add else null end), out_of_scope: (map(.out_of_scope // {}) | add)}
    + (if any(.[]; has("axes")) then {axes: (map(.axes // {}) | add), fixtures: (map(.fixtures // {}) | add)} else {} end)
    + (if any(.[]; has("shapes")) then {shapes: (map(.shapes // {}) | add), fixtures: (map(.fixtures // {}) | add)} else {} end)' "$@"
}
