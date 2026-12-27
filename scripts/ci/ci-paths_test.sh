#!/usr/bin/env bash
# Checks that the paths filters of the job `changes` in .github/workflows/ci.yml cover the files they are meant for: every file of internal/sandbox is in
# isolation_common, isolation_darwin or isolation_linux (a *darwin* file in the darwin one, a *linux* file in the linux one), every file of .github/workflows
# and .github/actions is in `workflows`, a change of the Go code, the dependencies or the models of rivus is in `self` (a test file, testdata and documents are not), and every plain path of `release` exists (a renamed file would otherwise drop out silently).
# A file matches a filter when a positive pattern matches it and no `!` pattern does; `*` and `**` match any characters, `/` too. Usage: scripts/ci/ci-paths_test.sh
source "$(dirname "$0")/lib.sh"
wf=.github/workflows/ci.yml

# filter_patterns <name>: the patterns of the filter, one per line (the list under `<name>:` at the indent of the filters)
filter_patterns() {
  awk -v k="$1" '
    $0 ~ "^            " k ":[[:space:]]*$" { on = 1; next }
    on && /^            [a-z_]+:/ { on = 0 }
    on && /^              - / { sub(/^              - /, ""); gsub(/^'\''|'\''$/, ""); print }
  ' "$wf"
}
# in_filter <name> <path>: 0 when the path matches the filter
in_filter() {
  local pat hit=1 p
  set -f
  while IFS= read -r pat; do
    if [ "${pat#!}" != "$pat" ]; then
      p=${pat#!}
      # shellcheck disable=SC2254
      case "$2" in $p) set +f; return 1 ;; esac
    else
      # shellcheck disable=SC2254
      case "$2" in $pat) hit=0 ;; esac
    fi
  done < <(filter_patterns "$1")
  set +f
  return "$hit"
}

for n in isolation_common isolation_darwin isolation_linux release self workflows; do
  [ -n "$(filter_patterns "$n")" ] || die "no patterns read for the filter $n of $wf"
done

# the matcher itself
in_filter isolation_darwin internal/sandbox/probe/x.go || die "the matcher does not see a positive pattern"
! in_filter isolation_common internal/sandbox/x_darwin.go || die "the matcher ignores a negative pattern"

bad=
# the Go code of the module and its dependencies are the input of the self-analysis, whether or not they are the analyzer
for f in cmd/rivus/main.go internal/report/report.go internal/taint/engine.go internal/model/builtin/models/go-pure.yaml scripts/benchcmp/main.go go.mod go.sum; do
  in_filter self "$f" || bad+=" $f(not in self)"
done
for f in cmd/rivus/main_test.go internal/taint/engine_test.go internal/report/testdata/x.go scripts/benchcmp/main_test.go scripts/benchcmp/testdata/x.go scripts/ci/lib.sh docs/index.md README.md; do
  ! in_filter self "$f" || bad+=" $f(in self)"
done
while IFS= read -r f; do
  case "$f" in
    internal/sandbox/*darwin*) in_filter isolation_darwin "$f" || bad+=" $f(not in isolation_darwin)" ;;
    internal/sandbox/*linux*) in_filter isolation_linux "$f" || bad+=" $f(not in isolation_linux)" ;;
    *) if ! in_filter isolation_common "$f" && ! in_filter isolation_darwin "$f" && ! in_filter isolation_linux "$f"; then bad+=" $f(in no isolation filter)"; fi ;;
  esac
done < <(find internal/sandbox -type f)
while IFS= read -r f; do
  in_filter workflows "$f" || bad+=" $f(not in workflows)"
done < <(find .github/workflows .github/actions -type f 2>/dev/null)
while IFS= read -r pat; do
  case "$pat" in '!'* | *'*'*) ;; *) [ -e "$pat" ] || bad+=" $pat(release: no such file)" ;; esac
done < <(filter_patterns release)
[ -z "$bad" ] || die "a path filter of $wf does not cover its inputs:$bad"
echo "ci-paths_test: ok" >&2
