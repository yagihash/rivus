#!/usr/bin/env bash
# Prints the "debt" of the analysis core in a fixed order, so that a fix can say its numbers before and after.
# Usage: scripts/taint-debt.sh   (TAINT_DEBT_ROOT=<dir> reads another tree instead of the repository; the test uses it)
# It counts, for internal/taint and internal/valuecalls (files of _test.go are counted apart and left out of the rest):
#   files and lines, functions, functions over 100 and over 200 lines (with their names and lines), limit constants
#   (package-level const whose name starts with "max", with where they are), the number of entries of scripts/bench/loosen.json
#   (debts to pay back: in all, by baseline kind, file and language), and the special parts.
# A special part is a file of internal/taint that works only for one particular shape (a "special case"), or that is named after a
# language. A branch that works only for a particular shape is the debt; the model of a std function and the way a language's syntax is
# lowered are not. The parts are counted by file name, and the list is below. Rule: when a fix adds such a file, add its name to the list;
# when a fix removes one, take it out. A name in the list with no file makes the script fail, so the list cannot go stale.
set -euo pipefail

special_parts=(
  keyedelem keyedelem_rust keyindex keyindex_methodwrite
  mapaliascells mapcells mapkeyalias mapkeycells mappairs mapvalues
  seqchan seqdart seqdrop seqmark synclisten
  dartobject rustalias rustcopied gocopied
)

root=${TAINT_DEBT_ROOT:-$(CDPATH= cd -- "$(dirname "$0")/.." >/dev/null && pwd)}
list=$(IFS=,; echo "${special_parts[*]}")
CDPATH= cd -- "$(dirname "$0")/.." >/dev/null
exec go run ./scripts/taintdebt -root "$root" -special "$list"
