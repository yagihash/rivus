#!/usr/bin/env bash
# Prints the "debt" of the analysis core in a fixed order, so that a fix can say its numbers before and after.
# Usage: scripts/taint-debt.sh   (TAINT_DEBT_ROOT=<dir> reads another tree instead of the repository; the test uses it)
# It counts, for internal/taint, internal/valuecalls, internal/graphdb and cmd/rivus (files of _test.go are counted apart and left out of the rest):
#   files and lines, functions, functions over 100 and over 200 lines (with their names and lines), limit constants
#   (package-level const whose name starts with "max", with where they are), the number of entries of scripts/bench/loosen.json
#   (debts to pay back: in all, by baseline kind, file and language), and the special parts.
# The first block is the sum of internal/taint and internal/valuecalls only (the original scope, so that a day's report can be compared with
# the day before); then each package alone, then the sum of all four ("all packages").
# A special part is a piece of the analysis that works only for one particular shape (a "special case"), or that is named after a language.
# A branch that works only for a particular shape is the debt; the model of a std function and the way a language's syntax is lowered are
# not. A part is written in the list below as one of:
#   name                         a file of internal/taint (internal/taint/name.go)
#   path/file.go                 a whole file
#   path/file.go#decl            one top-level declaration (func, var, const or type) of a file, found in the Go syntax
# and may have " (why)" after it, which is printed. Rule: when a fix adds such a part, add it to the list; when a fix removes one, take it
# out. A file or declaration in the list that is not there makes the script fail, so the list cannot go stale.
set -euo pipefail

special_parts=(
  keyedelem keyedelem_rust keyindex keyindex_methodwrite
  mapaliascells mapcells mapkeyalias mapkeycells mappairs mapvalues
  seqchan seqdart seqdrop seqmark synclisten
  dartobject rustalias rustcopied gocopied
  "internal/taint/runsite_path.go (moves the hops of a Dart generator's call to the loop that runs it; the shape of a yield* hand-on)"
  "internal/runsite/syncstar.go#SyncStar (follows a Dart Iterable or Stream to the loops that run its body; Dart only)"
  "internal/taint/capreturned.go (of the closures a Go dependency returns, only those of the form of an option carry what they captured)"
)

root=${TAINT_DEBT_ROOT:-$(CDPATH= cd -- "$(dirname "$0")/.." >/dev/null && pwd)}
list=$(printf '%s\n' "${special_parts[@]}")
CDPATH= cd -- "$(dirname "$0")/.." >/dev/null
exec go run ./scripts/taintdebt -root "$root" -special "$list"
