#!/usr/bin/env bash
# Checks scripts/ci/pages-artifacts.sh and that pages.yml takes the list from the checkout of the CI run's commit. Usage: scripts/ci/pages-artifacts_test.sh
source "$(dirname "$0")/lib.sh"
out=$(scripts/ci/pages-artifacts.sh dart go)
for n in bench-flow-dart bench-combos-go-xmod bench-combos-go-async bench-combos-dart-arg bench-combos-dart-async bench-programs-go bench-axes-go bench-axes-dart bench-scale-dart bench-flow-default-go-rows bench-flow-default-go-nest bench-flow-default-dart-async bench-std; do
  grep -qx "$n" <<<"$out" || die "pages-artifacts.sh lacks $n"
done
source "$(dirname "$0")/combo-dirs.sh"
# The matrix of bench-combos is made by scripts/ci/bench-langs.sh from combo_dirs (a pull request: for the languages that changed), so what a push to main runs (--all) is
# checked here: every language with every direction combo_dirs gives it, and the job takes that matrix as it is.
all_langs=$(scripts/ci/bench-langs.sh --all | sed -n 's/^bench_langs=//p' | tr -d '[]"' | tr ',' ' ')
[ "$all_langs" = "go dart rust" ] || die "scripts/ci/bench-langs.sh --all gives [$all_langs]"
ci_pairs=$(scripts/ci/bench-langs.sh --all | sed -n 's/^bench_combos=//p' | grep -o '"lang":"[a-z]*","dirs":"[a-z ]*"' | sed -E 's/"lang":"([a-z]*)","dirs":"([a-z ]*)"/\1 \2/' | while read -r l ds; do for d in $ds; do echo "$l $d"; done; done | sort)
cd_pairs=$(for l in $all_langs; do for d in $(combo_dirs "$l"); do echo "$l $d"; done; done | sort)
awk '/^  bench-combos:/ { j = 1; next } j && /^  [a-z-]+:/ { j = 0 } j && /include: \$\{\{ fromJSON\(needs\.changes\.outputs\.bench_combos\) \}\}/ { f = 1 } END { exit !f }' .github/workflows/ci.yml || die "the matrix of bench-combos is not the bench_combos of the job changes"
[ -n "$ci_pairs" ] || die "no lang and dir pair of bench-combos was found in ci.yml"
[ "$ci_pairs" = "$cd_pairs" ] || die "the matrix of bench-combos in ci.yml and combo_dirs differ:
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
small=$(awk '/^  bench-small:/ { j = 1; next } j && /^  [a-z-]+:/ { j = 0 } j' .github/workflows/ci.yml)
grep -q 'lang: \${{ fromJSON(needs\.changes\.outputs\.bench_langs) }}' <<<"$small" || die "the matrix lang of bench-small is not the bench_langs of the job changes"
for l in $all_langs; do for part in $(sed -n 's/^ *name: bench-flow-default-\${{ matrix.lang }}-\([a-z]*\)$/\1/p' <<<"$small"); do fd_pairs="$fd_pairs
$l $part"; done; done
fd_pairs=$(sort -u <<<"$fd_pairs" | sed '/^$/d')
for n in 'bench-programs-${{ matrix.lang }}' 'bench-axes-${{ matrix.lang }}'; do grep -qxF "          name: $n" <<<"$small" || die "the job bench-small does not keep $n"; done
fd_want=$(for l in $all_langs; do echo "$l rows"; for d in $(combo_dirs "$l"); do echo "$l $d"; done; done | sort -u)
[ -n "$fd_pairs" ] || die "no lang and part pair of bench-flow-default was found in ci.yml"
[ "$fd_pairs" = "$fd_want" ] || die "the matrix of bench-flow-default in ci.yml and combo_dirs differ:
ci.yml:
$fd_pairs
combo_dirs (and rows):
$fd_want"
# default_groups holds every direction of combo_dirs but ret and nest (those are in bench-small), each once
for l in $all_langs; do
  got=$(default_groups "$l" | tr ' ' '\n' | sort | tr '\n' ' ')
  want=$(combo_dirs "$l" | grep -vx -e ret -e nest | sort | tr '\n' ' ')
  [ "$got" = "$want" ] || die "default_groups of $l is [$got], want [$want]"
done
# every direction of combo_dirs_all is measured for some language, and combo_dirs gives nothing outside it
for d in $(combo_dirs_all); do grep -q " $d$" <<<"$ci_pairs" || die "no job of bench-combos measures the direction $d"; done
for l in go dart rust; do for d in $(combo_dirs "$l"); do [[ " $(combo_dirs_all | tr '\n' ' ') " == *" $d "* ]] || die "combo_dirs gives $d, which combo_dirs_all does not have"; done; done
[ "$(grep -c bench-std <<<"$out")" -eq 1 ] || die "bench-std is not listed once"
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
    *'${{'*) die "pages-artifacts_test.sh does not know the name $n of ci.yml" ;;
    *) grep -qx "$n" <<<"$out" || die "$n (uploaded by ci.yml) is not in the list of pages-artifacts.sh" ;;
  esac
done <<<"$names"
# pages.yml must not carry a list of its own
! grep -q 'bench-combos-\$l-xmod' .github/workflows/pages.yml || die "pages.yml has its own list of artifacts"
grep -q 'scripts/ci/pages-artifacts.sh' .github/workflows/pages.yml || die "pages.yml does not use pages-artifacts.sh"
echo "pages-artifacts_test: ok" >&2
