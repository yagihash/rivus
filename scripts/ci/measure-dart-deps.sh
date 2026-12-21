#!/usr/bin/env bash
# Measure only, never merged: the Dart benches and a project with a large dependency, with the dependencies read (all),
# not read (none, as --no-deps) and read for the project's own packages only (project).
source "$(dirname "$0")/lib.sh"
out=$TMP_DIR/measure
mkdir -p "$out"
make build
go build -o "$out/benchcmp" ./scripts/benchcmp
bench=$(scripts/bench/fetch.sh)
RIVUS_DART_EXTRACTOR=$(scripts/bench/dart-extractor.sh)
export RIVUS_DART_EXTRACTOR
for m in all none project; do
  env=$m
  [ "$m" != all ] || env=
  for k in axes combos; do
    log "$k, $m"
    start=$SECONDS
    extra=()
    [ "$k" != combos ] || extra=(-dir both -calls-tsv "$out/$k-calls-$m.tsv")
    if RIVUS_MEASURE_DART_DEPS=$env "$out/benchcmp" "$k" -bench "$bench" -rivus "$ROOT/rivus" -lang dart ${extra[@]+"${extra[@]}"} -tsv "$out/$k-$m.tsv" -json "$out/$k-$m.json" -summary "$out/$k-$m.md" >"$out/$k-$m.log" 2>&1; then
      echo "$k $m: ok, $((SECONDS - start)) s"
    else
      echo "$k $m: FAILED"; tail -30 "$out/$k-$m.log"
    fi
  done
done
python3 -I scripts/ci/measure_dart_deps.py "$out" | tee -a "$GITHUB_STEP_SUMMARY"

# a project with a large dependency: the Dart extractor itself (package:analyzer)
(cd extractor/dart && dart pub get --enforce-lockfile >/dev/null)
for m in all none project; do
  env=$m
  [ "$m" != all ] || env=
  for cmd in index analyze; do
    for run in 1 2; do
      extra=()
      [ "$cmd" != index ] || extra=(-db "$out/$m-$run.db")
      rc=0
      RIVUS_MEASURE_DART_DEPS=$env timeout 600 /usr/bin/time -f 'wall=%es maxrss=%MKB' -o "$out/time" \
        ./rivus "$cmd" -v -lang dart -C extractor/dart ${extra[@]+"${extra[@]}"} >"$out/big-$cmd-$m.out" 2>"$out/big-$cmd-$m.err" || rc=$?
      echo "BIG $cmd $m run$run exit=$rc $(tail -1 "$out/time")"
    done
    grep -iE 'phase|[0-9](ms|s)\b|function|unread|warning' "$out/big-$cmd-$m.err" | head -40 || true
  done
  echo "BIG $m report: $(jq -c '{findings: (.findings|length), uncertainties: ([.uncertainties[].kind]|group_by(.)|map({(.[0]): length})|add), stats: .stats, unread: .summary.unread.packages, incomplete: .summary.incomplete_reasons}' "$out/big-analyze-$m.out")"
done
