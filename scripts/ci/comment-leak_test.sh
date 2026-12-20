#!/usr/bin/env bash
# Tests scripts/ci/comment-leak.sh in a temporary repository: what it finds in a comment, and what it leaves alone (strings, type
# parameters, files it does not read). Usage: scripts/ci/comment-leak_test.sh
set -euo pipefail
src=$(cd "$(dirname "$0")/../.." && pwd)
t=$(mktemp -d "${TMPDIR:-/tmp}/comment-leak-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
die() { echo "comment-leak_test: $*" >&2; exit 1; }
# the patterns are built here so that this file is not found by the check it tests
g=G; task=00; dash=-
mkdir -p "$t/testdata" "$t/make" "$t/.github"
cd "$t"
git init -q .
add() { printf '%s\n' "$2" >"$1"; git add "$1"; }
run() { sh "$src/scripts/ci/comment-leak.sh" "$t" 2>&1; }

# no hit: why-comments, a type parameter, text in strings, a hash that is not a comment, files that are not read
add ok.go "package p
// a generic function
func f[${g}1 any](x ${g}1) string { return \"// ${g}12 in a string\" + \`
// ${g}13 in a raw string
\` }"
add ok.sh "x=\${#y}; echo '# ${g}12'  # why the value is cut"
add ok.rs "fn f<'a>(x: &'a str) { let _ = \"// ${g}12\"; } // why"
add ok.dart "var s = '// ${g}12'; // why"
add testdata/skip.go "// ${g}12"
add CHANGELOG.md "${g}12"
add .github/skip.sh "# ${g}12"
add notread.txt "# ${g}12"
out=$(run) || die "a clean tree failed: $out"

hit() { # hit <file> <content> <what the line must say>
  add "$1" "$2"
  if out=$(run); then die "$1 was not found: $2"; fi
  case $out in *"$1:"*"$3"*) ;; *) die "$1: the line did not say '$3': $out" ;; esac
  git rm -q -f "$1"
}
hit a.go "// ${g}12: a goal" "a goal number"
hit a.go "x := 1 // ${g}${dash}9 trailing" "a goal number"
hit a.dart "// (${g}17) a goal" "a goal number"
hit a.rs "// ${g}3 a goal" "a goal number"
hit a.sh "echo hi # ${g}7 trailing" "a goal number"
hit Makefile "# ${g}16 a goal" "a goal number"
hit make/x.mk "# ${g}16 a goal" "a goal number"
hit a.go "// the task ${task}988 made it" "a task number"
hit a.go "// the user decided, 2026-12-08" "who decided"
hit a.sh "# (user, 2026-12-20: it was heavy)" "who decided"
hit a.rs "// on 2026-12-20 the operator said so" "who decided"

# a date alone is a fact of the code, not a decision
add date.go "// measured on 2026-12-07
// the user's own repeats are decided by the last"
out=$(run) || die "a date alone was found: $out"
echo "comment-leak_test: ok" >&2
