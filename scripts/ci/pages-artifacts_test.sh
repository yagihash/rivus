#!/usr/bin/env bash
# Checks scripts/ci/pages-artifacts.sh and that pages.yml takes the list from the checkout of the CI run's commit. Usage: scripts/ci/pages-artifacts_test.sh
source "$(dirname "$0")/lib.sh"
out=$(scripts/ci/pages-artifacts.sh dart go)
for n in bench-flow-dart bench-combos-go-xmod bench-combos-go-async bench-combos-dart-arg bench-combos-dart-async bench-programs-go bench-axes-go bench-axes-dart bench-scale-dart bench-flow-default-go-rows bench-flow-default-go-nest bench-flow-default-dart-async bench-std; do
  grep -qx "$n" <<<"$out" || die "pages-artifacts.sh lacks $n"
done
source "$(dirname "$0")/combo-dirs.sh"
# bench-langs.sh --all is every language; the job bench-groups takes its matrix `lang` from bench_langs and its `group` from bench_groups of bench-groups.sh
all_langs=$(scripts/ci/bench-langs.sh --all | sed -n 's/^bench_langs=//p' | tr -d '[]"' | tr ',' ' ')
[ "$all_langs" = "go dart rust" ] || die "scripts/ci/bench-langs.sh --all gives [$all_langs]"
source "$(dirname "$0")/bench-groups.sh"
job=$(awk '/^  bench-groups:/ { j = 1; print; next } j && /^  [a-z-]+:/ { j = 0 } j' .github/workflows/ci.yml)
[ -n "$job" ] || die "no job bench-groups in ci.yml"
grep -q 'lang: \${{ fromJSON(needs\.changes\.outputs\.bench_langs) }}' <<<"$job" || die "the matrix lang of bench-groups is not the bench_langs of the job changes"
ci_groups=$(sed -n 's/^ *group: \[\(.*\)\]$/\1/p' <<<"$job" | tr -d ',' )
[ "$ci_groups" = "$(bench_groups | tr '\n' ' ' | sed 's/ $//')" ] || die "the matrix group of bench-groups in ci.yml [$ci_groups] and bench_groups of bench-groups.sh differ"
# every item (combos:<dir> for every direction there is, default:rows and default:<dir>) is in exactly one group, and a group has nothing else
want=$( { for d in $(combo_dirs_all); do echo "combos:$d"; echo "default:$d"; done; echo default:rows; } | sort)
have=$(for g in $(bench_groups); do bench_group_items "$g"; done | sort)
[ "$have" = "$want" ] || die "the items of the groups of bench-groups.sh and the directions of combo_dirs_all differ:
groups:
$have
want:
$want"
# every item of a language that the job runs is kept as an artifact that pages-artifacts.sh lists (the step of each item is in the job)
for l in $all_langs; do
  for d in $(combo_dirs "$l"); do
    for n in "bench-combos-$l-$d" "bench-flow-default-$l-$d"; do grep -qx "$n" <<<"$(scripts/ci/pages-artifacts.sh "$l")" || die "no artifact $n in the list of pages-artifacts.sh"; done
  done
  grep -qx "bench-flow-default-$l-rows" <<<"$(scripts/ci/pages-artifacts.sh "$l")" || die "no artifact bench-flow-default-$l-rows in the list"
done
for d in $(combo_dirs_all); do
  for n in "bench-combos-\${{ matrix.lang }}-$d" "bench-flow-default-\${{ matrix.lang }}-$d"; do grep -qxF "          name: $n" <<<"$job" || die "the job bench-groups does not keep the artifact $n"; done
done
grep -qxF '          name: bench-flow-default-${{ matrix.lang }}-rows' <<<"$job" || die "the job bench-groups does not keep the artifact of the rows"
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
