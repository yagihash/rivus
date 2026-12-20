#!/usr/bin/env bash
# Checks scripts/ci/pages-artifacts.sh and that pages.yml takes the list from the checkout of the CI run's commit. Usage: scripts/ci/pages-artifacts_test.sh
source "$(dirname "$0")/lib.sh"
out=$(scripts/ci/pages-artifacts.sh dart go)
for n in bench-flow-dart bench-combos-go-xmod bench-combos-go-async bench-combos-dart-arg bench-combos-dart-async bench-programs-go bench-axes-go bench-axes-dart bench-codegen-go bench-codegen-dart bench-scale-dart bench-flow-default-go-rows bench-flow-default-go-nest bench-flow-default-dart-async bench-std-go bench-std-dart; do
  grep -qx "$n" <<<"$out" || die "pages-artifacts.sh lacks $n"
done
source "$(dirname "$0")/combo-dirs.sh"
# The matrix of the job bench is made by scripts/ci/bench-langs.sh from combo_dirs (a pull request: for the languages that changed), so what a push to main runs (--all) is
# checked here: every language with every direction combo_dirs gives it, and the job takes that matrix as it is.
all_langs=$(scripts/ci/bench-langs.sh --all | sed -n 's/^bench_langs=//p' | tr -d '[]"' | tr ',' ' ')
[ "$all_langs" = "go dart rust" ] || die "scripts/ci/bench-langs.sh --all gives [$all_langs]"
ci_pairs=$(scripts/ci/bench-langs.sh --all | sed -n 's/^bench_groups=//p' | grep -o '"lang":"[a-z]*","flow":[a-z]*,"small":[a-z]*,"std":[a-z]*,"dirs":"[a-z ]*"' | sed -E 's/"lang":"([a-z]*)","flow":[a-z]*,"small":[a-z]*,"std":[a-z]*,"dirs":"([a-z ]*)"/\1 \2/' | while read -r l ds; do for d in $ds; do echo "$l $d"; done; done | sort)
cd_pairs=$(for l in $all_langs; do for d in $(combo_dirs "$l"); do echo "$l $d"; done; done | sort)
awk '/^  bench:/ { j = 1; next } j && /^  [a-z-]+:/ { j = 0 } j && /include: \$\{\{ fromJSON\(needs\.changes\.outputs\.bench_groups\) \}\}/ { f = 1 } END { exit !f }' .github/workflows/ci.yml || die "the matrix of the job bench is not the bench_groups of the job changes"
[ -n "$ci_pairs" ] || die "no lang and dir pair of the job bench was found in ci.yml"
[ "$ci_pairs" = "$cd_pairs" ] || die "the matrix of the job bench in ci.yml and combo_dirs differ:
ci.yml:
$ci_pairs
combo_dirs:
$cd_pairs"
# the matrix of bench-flow-default is made by bench-langs.sh from default_groups (what a push to main runs: --all); with `rows`, ret and nest that the job bench-small keeps (the upload steps
# named bench-flow-default-${{ matrix.lang }}-<part>) the parts are `rows` and every direction there is, per language: the third list of the directions
awk '/^  bench-flow-default:/ { j = 1; next } j && /^  [a-z-]+:/ { j = 0 } j && /include: \$\{\{ fromJSON\(needs\.changes\.outputs\.bench_default_groups\) \}\}/ { f = 1 } END { exit !f }' .github/workflows/ci.yml || die "the matrix of bench-flow-default is not the bench_default_groups of the job changes"
fd_pairs=$(scripts/ci/bench-langs.sh --all | sed -n 's/^bench_default_groups=//p' | grep -o '"lang":"[a-z]*","parts":"[a-z ]*"' | sed -E 's/"lang":"([a-z]*)","parts":"([a-z ]*)"/\1 \2/' | while read -r l ds; do for d in $ds; do echo "$l $d"; done; done | sort -u)
# the job keeps an artifact of each of those directions
for d in arg xmod async dyn; do grep -qF "          name: bench-flow-default-\${{ matrix.lang }}-$d" .github/workflows/ci.yml || die "the job bench-flow-default does not keep the artifact of $d"; done
small=$(awk '/^  bench:/ { j = 1; next } j && /^  [a-z-]+:/ { j = 0 } j' .github/workflows/ci.yml)
for l in $all_langs; do for part in $(sed -n 's/^ *name: bench-flow-default-\${{ matrix.lang }}-\([a-z]*\)$/\1/p' <<<"$small"); do fd_pairs="$fd_pairs
$l $part"; done; done
fd_pairs=$(sort -u <<<"$fd_pairs" | sed '/^$/d')
for n in 'bench-programs-${{ matrix.lang }}' 'bench-axes-${{ matrix.lang }}'; do grep -qxF "          name: $n" <<<"$small" || die "the job bench does not keep $n"; done
fd_want=$(for l in $all_langs; do echo "$l rows"; for d in $(combo_dirs "$l"); do echo "$l $d"; done; done | sort -u)
[ -n "$fd_pairs" ] || die "no lang and part pair of bench-flow-default was found in ci.yml"
[ "$fd_pairs" = "$fd_want" ] || die "the matrix of bench-flow-default in ci.yml and combo_dirs differ:
ci.yml:
$fd_pairs
combo_dirs (and rows):
$fd_want"
# default_groups holds every direction of combo_dirs but ret, nest and try (those are in the small cells of the job bench), each once
for l in $all_langs; do
  got=$(default_groups "$l" | tr ' ' '\n' | sort | tr '\n' ' ')
  want=$(combo_dirs "$l" | grep -vx -e ret -e nest -e try | sort | tr '\n' ' ')
  [ "$got" = "$want" ] || die "default_groups of $l is [$got], want [$want]"
done
# Every direction of combo_dirs_all has an upload step in the job bench of ci.yml (the `contains(matrix.dirs, '<dir>')` condition and the name bench-combos-${{ matrix.lang }}-<dir>
# in one step), so a direction added to the list without its step fails here, not only in pages-merge.sh on main. The condition is a substring match of the space-separated dirs, so no
# direction may be a substring of another (a "ar" would upload for "arg"). Both take the ci.yml and the list as arguments, so the checks below can be run against copies.
combo_uploads_check() { # <ci.yml> <direction>...
  local yml=$1 d
  shift
  for d in "$@"; do
    awk -v cond="contains(matrix.dirs, '$d')" -v name="          name: bench-combos-\${{ matrix.lang }}-$d" '
      function flush() { if (c && n) f = 1; c = n = 0 }
      /^  bench:/ { j = 1; next }
      j && /^  [a-z-]+:/ { flush(); j = 0 }
      j && /^      - / { flush() }
      j && index($0, cond) { c = 1 }
      j && $0 == name { n = 1 }
      END { flush(); exit !f }' "$yml" ||
      { echo "the job bench of $yml has no upload step for the direction $d (contains(matrix.dirs, '$d') with the name bench-combos-\${{ matrix.lang }}-$d)" >&2; return 1; }
  done
}
combo_dirs_unambiguous() { # <direction>...
  local a b
  for a in "$@"; do for b in "$@"; do
    [ "$a" = "$b" ] || [[ $b != *"$a"* ]] || { echo "the direction $a is a substring of $b, so contains(matrix.dirs, '$a') also matches $b" >&2; return 1; }
  done; done
}
combo_uploads_check .github/workflows/ci.yml $(combo_dirs_all) || die "an upload step of the job bench is missing"
combo_dirs_unambiguous $(combo_dirs_all) || die "combo_dirs_all has a direction that is a substring of another"
# the checks themselves fail for what they are for: a direction without its upload step, an upload step with a wrong name, and directions that match as substrings
tmp=$(mktemp -d "${TMPDIR:-/tmp}/pages-artifacts.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
! combo_uploads_check .github/workflows/ci.yml $(combo_dirs_all) newdir 2>/dev/null || die "a direction without an upload step in ci.yml was accepted"
sed "s/bench-combos-\${{ matrix.lang }}-dyn\$/bench-combos-\${{ matrix.lang }}-dynx/" .github/workflows/ci.yml >"$tmp/name.yml"
! cmp -s "$tmp/name.yml" .github/workflows/ci.yml || die "the test copy of ci.yml was not changed"
! combo_uploads_check "$tmp/name.yml" $(combo_dirs_all) 2>/dev/null || die "an upload step with a wrong name was accepted"
sed "s/contains(matrix.dirs, 'nest')/contains(matrix.dirs, 'nestx')/" .github/workflows/ci.yml >"$tmp/cond.yml"
! combo_uploads_check "$tmp/cond.yml" $(combo_dirs_all) 2>/dev/null || die "an upload step with a wrong condition was accepted"
! combo_dirs_unambiguous arg ret argx 2>/dev/null || die "directions that are substrings of each other were accepted"
combo_dirs_unambiguous $(combo_dirs_all) || die "combo_dirs_all was not accepted"
# every direction of combo_dirs_all is measured for some language, and combo_dirs gives nothing outside it
for d in $(combo_dirs_all); do grep -q " $d$" <<<"$ci_pairs" || die "no job of bench measures the direction $d"; done
for l in go dart rust; do for d in $(combo_dirs "$l"); do [[ " $(combo_dirs_all | tr '\n' ' ') " == *" $d "* ]] || die "combo_dirs gives $d, which combo_dirs_all does not have"; done; done
[ "$(grep -c '^bench-std-' <<<"$out")" -eq 2 ] || die "bench-std-<lang> is not listed once for each of the two languages"
! grep -qx bench-std <<<"$out" || die "the artifact bench-std of every language in one is still listed"
! scripts/ci/pages-artifacts.sh 2>/dev/null || die "no language was accepted"
# every artifact ci.yml uploads is in the list, so the list and ci.yml cannot drift apart: the `name:` under each upload-artifact of ci.yml, with the language
# (and for the combos the direction) filled in
names=$(awk '/uses: actions\/upload-artifact@/ { u = 1; next } u && /^ +name: / { sub(/^ +name: /, ""); print; u = 0 }' .github/workflows/ci.yml | sort -u)
[ -n "$names" ] || die "no upload-artifact name was found in ci.yml"
while read -r n; do
  case $n in
    *'${{ matrix.lang }}'*)
      for l in dart go; do
        want=${n//'${{ matrix.lang }}'/$l}
        if [[ $want == *'${{ matrix.part }}'* ]]; then
          for part in rows $(combo_dirs "$l"); do
            grep -qx "${want//'${{ matrix.part }}'/$part}" <<<"$out" || die "no artifact ${want//'${{ matrix.part }}'/$part} in the list of pages-artifacts.sh"
          done
        elif [[ $want == *'${{ matrix.dir }}'* ]]; then
          for d in $(combo_dirs "$l"); do
            grep -qx "${want//'${{ matrix.dir }}'/$d}" <<<"$out" || die "no artifact ${want//'${{ matrix.dir }}'/$d} in the list of pages-artifacts.sh"
          done
        else
          grep -qx "$want" <<<"$out" || die "$want (uploaded by ci.yml) is not in the list of pages-artifacts.sh"
        fi
      done ;;
    # not an input of the site: the pull requests read it as the base of their self-analysis (scripts/ci/test.sh self-check)
    self-analysis) ;;
    *'${{'*) die "pages-artifacts_test.sh does not know the name $n of ci.yml" ;;
    *) grep -qx "$n" <<<"$out" || die "$n (uploaded by ci.yml) is not in the list of pages-artifacts.sh" ;;
  esac
done <<<"$names"
# pages.yml must not carry a list of its own
! grep -q 'bench-combos-\$l-xmod' .github/workflows/pages.yml || die "pages.yml has its own list of artifacts"
grep -q 'scripts/ci/pages-artifacts.sh' .github/workflows/pages.yml || die "pages.yml does not use pages-artifacts.sh"
echo "pages-artifacts_test: ok" >&2
