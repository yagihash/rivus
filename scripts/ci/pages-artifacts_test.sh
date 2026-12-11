#!/usr/bin/env bash
# Checks scripts/ci/pages-artifacts.sh and that pages.yml takes the list from the checkout of the CI run's commit. Usage: scripts/ci/pages-artifacts_test.sh
source "$(dirname "$0")/lib.sh"
out=$(scripts/ci/pages-artifacts.sh dart go)
for n in bench-flow-dart bench-combos-go-xmod bench-combos-go-async bench-combos-dart-arg bench-combos-dart-async bench-programs-go bench-axes-go bench-axes-dart bench-scale-dart bench-flow-default-go-rows bench-flow-default-go-nest bench-flow-default-dart-async bench-std; do
  grep -qx "$n" <<<"$out" || die "pages-artifacts.sh lacks $n"
done
# the languages with an async job in ci.yml (`include` of bench-combos: "lang: X" and the next line "dir: async") are the ones combo_dirs gives async to
source "$(dirname "$0")/combo-dirs.sh"
ci_async=$(awk '/^ +- lang: [a-z]+$/ { l = $3 } /^ +dir: async$/ && l != "" { print l; l = "" }' .github/workflows/ci.yml | sort | tr '\n' ' ')
cd_async=""
for l in go dart rust; do [[ " $(combo_dirs "$l" | tr '\n' ' ') " == *" async "* ]] && cd_async="$cd_async$l "; done
[ "$(printf '%s' "$cd_async" | tr ' ' '\n' | sort | tr '\n' ' ')" = "$ci_async" ] || die "combo_dirs gives async to [$cd_async] but the include of bench-combos in ci.yml has [$ci_async]"
# the whole matrix of bench-combos (lang x dir, plus the include) is what combo_dirs gives, for every direction (not only async): the dir list of the matrix and the
# include pairs of ci.yml, expanded, against combo_dirs of each language
ci_pairs=$(awk '
  /^  bench-combos:/ { j = 1; next }
  j && /^  [a-z-]+:/ { j = 0 }
  j && /^ +lang: \[/ { gsub(/^ +lang: \[|\]$/, ""); gsub(/,/, ""); nl = split($0, L, " ") }
  j && /^ +dir: \[/ { gsub(/^ +dir: \[|\]$/, ""); gsub(/,/, ""); nd = split($0, D, " ") }
  j && /^ +- lang: / { il = $3 }
  j && /^ +dir: [a-z]+$/ && il != "" { inc[il " " $2] = 1; il = "" }
  END { for (i = 1; i <= nl; i++) for (k = 1; k <= nd; k++) print L[i] " " D[k]; for (p in inc) print p }
' .github/workflows/ci.yml | sort -u)
cd_pairs=$(for l in $(awk '/^  bench-combos:/ { j = 1 } j && /^ +lang: \[/ { gsub(/^ +lang: \[|\]$/, ""); gsub(/,/, ""); print; exit }' .github/workflows/ci.yml); do for d in $(combo_dirs "$l"); do echo "$l $d"; done; done | sort -u)
[ -n "$ci_pairs" ] || die "no lang and dir pair of bench-combos was found in ci.yml"
[ "$ci_pairs" = "$cd_pairs" ] || die "the matrix of bench-combos in ci.yml and combo_dirs differ:
ci.yml:
$ci_pairs
combo_dirs:
$cd_pairs"
# the `part` of the matrix of bench-flow-default is `rows` and every direction there is (per language, minus its exclude): the third list of the directions
fd_pairs=$(awk '
  /^  bench-flow-default:/ { j = 1; next }
  j && /^  [a-z-]+:/ { j = 0 }
  j && /^ +lang: \[/ { gsub(/^ +lang: \[|\]$/, ""); gsub(/,/, ""); nl = split($0, L, " ") }
  j && /^ +part: \[/ { gsub(/^ +part: \[|\]$/, ""); gsub(/,/, ""); np = split($0, P, " ") }
  j && /^ +- lang: / { xl = $3 }
  j && /^ +part: [a-z]+$/ && xl != "" { ex[xl " " $2] = 1; xl = "" }
  END { for (i = 1; i <= nl; i++) for (k = 1; k <= np; k++) if (!((L[i] " " P[k]) in ex)) print L[i] " " P[k] }
' .github/workflows/ci.yml | sort -u)
fd_want=$(for l in $(awk '/^  bench-flow-default:/ { j = 1 } j && /^ +lang: \[/ { gsub(/^ +lang: \[|\]$/, ""); gsub(/,/, ""); print; exit }' .github/workflows/ci.yml); do echo "$l rows"; for d in $(combo_dirs "$l"); do echo "$l $d"; done; done | sort -u)
[ -n "$fd_pairs" ] || die "no lang and part pair of bench-flow-default was found in ci.yml"
[ "$fd_pairs" = "$fd_want" ] || die "the matrix of bench-flow-default in ci.yml and combo_dirs differ:
ci.yml:
$fd_pairs
combo_dirs (and rows):
$fd_want"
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
