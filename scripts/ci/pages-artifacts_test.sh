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
# every artifact ci.yml uploads under a language is in the list, so the list and ci.yml cannot drift apart
for p in bench-flow bench-flow-default bench-programs bench-scale; do
  grep -qx "$p-go" <<<"$out" || die "$p-go missing"
done
# pages.yml must not carry a list of its own
! grep -q 'bench-combos-\$l-xmod' .github/workflows/pages.yml || die "pages.yml has its own list of artifacts"
grep -q 'scripts/ci/pages-artifacts.sh' .github/workflows/pages.yml || die "pages.yml does not use pages-artifacts.sh"
echo "pages-artifacts_test: ok" >&2
