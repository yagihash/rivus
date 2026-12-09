#!/usr/bin/env bash
# Checks scripts/ci/pages-artifacts.sh and that pages.yml takes the list from the checkout of the CI run's commit. Usage: scripts/ci/pages-artifacts_test.sh
source "$(dirname "$0")/lib.sh"
out=$(scripts/ci/pages-artifacts.sh dart go)
for n in bench-flow-dart bench-combos-go-xmod bench-combos-dart-arg bench-combos-dart-async bench-programs-go bench-scale-dart bench-flow-default-go bench-std; do
  grep -qx "$n" <<<"$out" || die "pages-artifacts.sh lacks $n"
done
! grep -qx bench-combos-go-async <<<"$out" || die "pages-artifacts.sh lists an async artifact of Go, which has none"
# the languages with an async job in ci.yml (`include` of bench-combos: "lang: X" and the next line "dir: async") are the ones combo_dirs gives async to
source "$(dirname "$0")/combo-dirs.sh"
ci_async=$(awk '/^ +- lang: [a-z]+$/ { l = $3 } /^ +dir: async$/ && l != "" { print l; l = "" }' .github/workflows/ci.yml | sort | tr '\n' ' ')
cd_async=""
for l in go dart rust; do [[ " $(combo_dirs "$l" | tr '\n' ' ') " == *" async "* ]] && cd_async="$cd_async$l "; done
[ "$(printf '%s' "$cd_async" | tr ' ' '\n' | sort | tr '\n' ' ')" = "$ci_async" ] || die "combo_dirs gives async to [$cd_async] but the include of bench-combos in ci.yml has [$ci_async]"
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
        if [[ $want == *'${{ matrix.dir }}'* ]]; then
          grep -q "^${want%%'${{ matrix.dir }}'*}" <<<"$out" || die "no artifact like $want in the list of pages-artifacts.sh"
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
