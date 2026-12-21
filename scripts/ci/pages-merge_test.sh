#!/usr/bin/env bash
# Checks scripts/ci/pages-merge.sh on made-up per-language artifacts (what ci.yml keeps on a push to main): the merge, and the refusals (a missing artifact, a
# commit that differs, an empty file). Usage: scripts/ci/pages-merge_test.sh
source "$(dirname "$0")/lib.sh"
source "$(dirname "$0")/combo-dirs.sh"
t=$(mktemp -d "$TMP_DIR/pages-merge-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
check() { [ "$2" = "$3" ] || die "$1: got '$2', want '$3'"; }
mkart() { # <artifacts dir> <lang> <rivus sha>
  local a=$1 l=$2 sha=$3 d
  d=$a/bench-flow-$l; mkdir -p "$d"
  printf 'lang\tx\n%s\t1\n%s\t2\n' "$l" "$l" > "$d/rows.tsv"
  printf '# rivus: the flow of values\n\n- rivus: %s\n- rivus-bench: bbbb\n- languages: %s\n- flags: f\n\n## body %s\n' "$sha" "$l" "$l" > "$d/summary.md"
  printf 'lang\tc\n%s\ta\n' "$l" > "$d/calls.tsv"
  printf '{"%s": {"lines": 3, "edge": 3}}\n' "$l" > "$d/calls.json"
  printf '# rivus: the calls\n\n- rivus: %s\n- rivus-bench: bbbb\n- languages: %s\n\n## calls %s\n' "$sha" "$l" "$l" > "$d/calls-summary.md"
  # the combos: a job of each direction of the language (combo_dirs), the others count "<lang>:ret", "<lang>:xmod" and "<lang>:async", "<lang>:dyn" and "<lang>:nest" and "<lang>:try"
  for dir in $(combo_dirs "$l"); do
    k=$l; [ "$dir" = arg ] || k=$l:$dir
    d=$a/bench-combos-$l-$dir; mkdir -p "$d"
    printf 'lang\tc\n%s\ta\n' "$k" > "$d/combo-rows.tsv"; printf 'lang\tc\n%s\tb\n' "$k" > "$d/combo-calls.tsv"
    printf '{"rivus_flags":["-numeric-taint"],"languages":["%s"],"no_truth":[],"flow":{"%s":{"rows":1}},"calls":{"%s":{"total":{}}},"out_of_scope":{"%s":0}}\n' "$k" "$k" "$k" "$k" > "$d/combos.json"
    printf '# rivus: the flow of values\n\n- rivus: %s\n- rivus-bench: bbbb\n- languages: %s\n\n## Combos (per context)\n\ntext\n\n- flags: f\n- %s: note\n\n### Value flow (per context)\n\n| language | direction |\n| --- | --- |\n| %s | %s |\n\n### Calls (per context)\n\n| language | direction |\n| --- | --- |\n| %s | %s c |\n\n- The calls columns note\n\n## Ratchet (baselines/combos)\n\n- ratchet-bullet\n\n```\nratchet %s ok\n```\n' "$sha" "$l" "$k" "$l" "$dir" "$l" "$dir" "$k" > "$d/summary.md"
  done
  d=$a/bench-scale-$l; mkdir -p "$d"
  printf '{"schema":1,"time":"t","go_version":"g","workers":1,"ok":true,"failures":[],"elapsed_seconds":10,"shapes":[{"name":"%s-chain","runs":[],"ratios":[]}]}\n' "$l" > "$d/scale.json"
  printf '## scale: ok %s\n' "$l" > "$d/scale.md"
  d=$a/bench-programs-$l; mkdir -p "$d/default"
  printf 'lang\tx\n%s\t1\n' "$l" > "$d/rows.tsv"; printf 'lang\tc\n%s\ta\n%s\tb\n' "$l" "$l" > "$d/calls.tsv"; printf 'lang\tx\n%s\t2\n' "$l" > "$d/default/rows.tsv"
  printf '{"rivus_flags":["-numeric-taint"],"languages":["%s"],"no_truth":[],"flow":{"%s":{"programs":{"p":{"rows":1}},"total":{"rows":1}}},"calls":{"%s":{"programs":{},"total":{"lines":2}}},"out_of_scope":{"%s":0}}\n' "$l" "$l" "$l" "$l" > "$d/programs.json"
  printf '{"rivus_flags":[],"languages":["%s"],"no_truth":[],"flow":{"%s":{"programs":{"p":{"rows":1}},"total":{"rows":1}}},"calls":null,"out_of_scope":{"%s":3}}\n' "$l" "$l" "$l" > "$d/default/programs.json"
  printf '# rivus: the programs\n\n- rivus: %s\n- rivus-bench: bbbb\n- languages: %s\n\n## programs %s\n' "$sha" "$l" "$l" > "$d/summary.md"
  printf '# rivus: the programs\n\n- rivus: %s\n- rivus-bench: bbbb\n- languages: %s\n\n## programs default %s\n' "$sha" "$l" "$l" > "$d/default/summary.md"
  d=$a/bench-axes-$l; mkdir -p "$d"
  printf 'lang\tx\n%s\t1\n%s\t2\n' "$l" "$l" > "$d/rows.tsv"
  printf '{"rivus_flags":["-numeric-taint"],"languages":["%s"],"no_truth":[],"flow":{"%s":{"programs":{"a--b":{"rows":1}},"total":{"rows":1}}},"axes":{"%s":{"a":{"pairs":1}}},"fixtures":{"%s":{"a--b":{"pairs":1}}}}\n' "$l" "$l" "$l" "$l" > "$d/axes.json"
  printf '# rivus: the axes\n\n- rivus: %s\n- rivus-bench: bbbb\n- languages: %s\n\n## axes %s\n' "$sha" "$l" "$l" > "$d/summary.md"
  d=$a/bench-codegen-$l; mkdir -p "$d"
  printf 'lang\tx\n%s\t1\n' "$l" > "$d/rows.tsv"; printf 'lang\tc\n%s\ta\n%s\tb\n' "$l" "$l" > "$d/calls.tsv"
  printf '{"rivus_flags":["-numeric-taint"],"languages":["%s"],"no_truth":[],"flow":{"%s":{"programs":{},"total":{"rows":1}}},"calls":{"%s":{"programs":{},"total":{"lines":2}}},"shapes":{"%s":{"a":{"pairs":1}}},"fixtures":{"%s":{"a--b":{"pairs":1}}}}\n' "$l" "$l" "$l" "$l" "$l" > "$d/codegen.json"
  printf '# rivus: the codegen set\n\n- rivus: %s\n- rivus-bench: bbbb\n- languages: %s\n\n## codegen %s\n' "$sha" "$l" "$l" > "$d/summary.md"
  d=$a/bench-flow-default-$l-rows; mkdir -p "$d"
  printf 'lang\tx\n%s\t9\n' "$l" > "$d/rows.tsv"
  printf '# rivus: the flow of values\n\n- rivus: %s\n- rivus-bench: bbbb\n- languages: %s\n\n## default %s\n' "$sha" "$l" "$l" > "$d/summary.md"
  for dir in $(combo_dirs "$l"); do
    d=$a/bench-flow-default-$l-$dir; mkdir -p "$d"
    printf 'lang\tc\n%s\ta\n' "$l" > "$d/combo-rows.tsv"
    printf '{"rivus_flags":[],"languages":["%s"],"flow":{"%s":{"rows":1}},"out_of_scope":{"%s":2}}\n' "$l" "$l" "$l" > "$d/combos.json"
    printf '# rivus: the flow of values\n\n- rivus: %s\n- rivus-bench: bbbb\n- languages: %s\n\n## default %s %s\n' "$sha" "$l" "$l" "$dir" > "$d/summary.md"
  done
}
for l in go dart rust; do mkart "$t/in" "$l" aaaa; done
for l in go dart rust; do
  mkdir -p "$t/in/bench-std-$l"
  printf 'lang\tkind\n%s\tstrings\n' "$l" > "$t/in/bench-std-$l/rows.tsv"
  printf '{"rivus_flags":["-numeric-taint"],"languages":["%s"],"no_truth":[],"flow":{"%s":{"kinds":{},"total":{"total":{"rows":1,"classes":{}},"carries":{}}}}}\n' "$l" "$l" > "$t/in/bench-std-$l/std.json"
  printf '# rivus: the std functions\n\n- rivus: aaaa\n- rivus-bench: bbbb\n- languages: %s\n\n## std %s\n' "$l" "$l" > "$t/in/bench-std-$l/summary.md"
done
scripts/ci/pages-merge.sh "$t/in" "$t/out" rust go dart >/dev/null 2>&1 || die "the merge failed"
check "rows.tsv" "$(tr '\n' ' ' < "$t/out/rows.tsv")" 'lang	x dart	1 dart	2 go	1 go	2 rust	1 rust	2 '
check "calls.json languages" "$(jq -c 'keys' "$t/out/calls.json")" '["dart","go","rust"]'
check "combos.json" "$(jq -c '[.languages, (.flow | keys), (.calls | keys), .rivus_flags]' "$t/out/combos.json")" '[["dart","dart:async","dart:dyn","dart:nest","dart:ret","dart:try","dart:xmod","go","go:async","go:dyn","go:nest","go:ret","go:try","go:xmod","rust","rust:async","rust:dyn","rust:nest","rust:ret","rust:try","rust:xmod"],["dart","dart:async","dart:dyn","dart:nest","dart:ret","dart:try","dart:xmod","go","go:async","go:dyn","go:nest","go:ret","go:try","go:xmod","rust","rust:async","rust:dyn","rust:nest","rust:ret","rust:try","rust:xmod"],["dart","dart:async","dart:dyn","dart:nest","dart:ret","dart:try","dart:xmod","go","go:async","go:dyn","go:nest","go:ret","go:try","go:xmod","rust","rust:async","rust:dyn","rust:nest","rust:ret","rust:try","rust:xmod"],["-numeric-taint"]]'
check "default combos.json" "$(jq -c '[.out_of_scope, .calls]' "$t/out/default/combos.json")" '[{"dart":2,"go":2,"rust":2},null]'
check "default rows" "$(wc -l < "$t/out/default/rows.tsv" | tr -d ' ')" 4
check "summary languages" "$(grep -c '^- languages: dart,go,rust$' "$t/out/summary.md")" 1
check "summary bodies" "$(grep -c '^## ' "$t/out/summary.md")" 25
check "ratchet kept per job" "$(grep -c '^ratchet .* ok$' "$t/out/summary.md")" 21
check "a bullet of the ratchet is not a note" "$(grep -c '^- ratchet-bullet$' "$t/out/summary.md")" 21
check "ratchet headings name the job" "$(grep '^## Ratchet' "$t/out/summary.md" | sort | tr '\n' '|')" '## Ratchet (baselines/combos) — dart arg|## Ratchet (baselines/combos) — dart async|## Ratchet (baselines/combos) — dart dyn|## Ratchet (baselines/combos) — dart nest|## Ratchet (baselines/combos) — dart ret|## Ratchet (baselines/combos) — dart try|## Ratchet (baselines/combos) — dart xmod|## Ratchet (baselines/combos) — go arg|## Ratchet (baselines/combos) — go async|## Ratchet (baselines/combos) — go dyn|## Ratchet (baselines/combos) — go nest|## Ratchet (baselines/combos) — go ret|## Ratchet (baselines/combos) — go try|## Ratchet (baselines/combos) — go xmod|## Ratchet (baselines/combos) — rust arg|## Ratchet (baselines/combos) — rust async|## Ratchet (baselines/combos) — rust dyn|## Ratchet (baselines/combos) — rust nest|## Ratchet (baselines/combos) — rust ret|## Ratchet (baselines/combos) — rust try|## Ratchet (baselines/combos) — rust xmod|'
check "one combos section" "$(grep -c '^## Combos' "$t/out/summary.md")" 1
check "combos flow rows" "$(grep -c '^| [a-z]* | \(arg\|ret\|xmod\|async\|dyn\|nest\|try\) |$' "$t/out/summary.md")" 21
check "combos notes" "$(grep -c ': note$' "$t/out/summary.md")" 21
check "combos tables" "$(grep -c '^### ' "$t/out/summary.md")" 2
check "calls-summary bodies" "$(grep -c '^## calls' "$t/out/calls-summary.md")" 3
check "combo-calls rows" "$(wc -l < "$t/out/combo-calls.tsv" | tr -d ' ')" 22
check "axes rows" "$(tr '\n' ' ' < "$t/out/axes/rows.tsv")" 'lang	x dart	1 dart	2 go	1 go	2 rust	1 rust	2 '
check "axes.json" "$(jq -c '[.languages, (.axes | keys), (.fixtures | keys), (.flow | keys), .calls]' "$t/out/axes/axes.json")" '[["dart","go","rust"],["dart","go","rust"],["dart","go","rust"],["dart","go","rust"],null]'
check "axes summary" "$(grep -c '^## axes ' "$t/out/axes/summary.md")" 3
check "codegen rows" "$(tr '\n' ' ' < "$t/out/codegen/rows.tsv")" 'lang	x dart	1 go	1 rust	1 '
check "codegen calls rows" "$(wc -l < "$t/out/codegen/calls.tsv" | tr -d ' ')" 7
check "codegen.json" "$(jq -c '[.languages, (.shapes | keys), (.fixtures | keys), .calls.go.total.lines]' "$t/out/codegen/codegen.json")" '[["dart","go","rust"],["dart","go","rust"],["dart","go","rust"],2]'
check "codegen summary" "$(grep -c '^## codegen ' "$t/out/codegen/summary.md")" 3
check "programs rows" "$(tr '\n' ' ' < "$t/out/programs/rows.tsv")" 'lang	x dart	1 go	1 rust	1 '
check "programs calls rows" "$(wc -l < "$t/out/programs/calls.tsv" | tr -d ' ')" 7
check "programs default rows" "$(wc -l < "$t/out/programs/default/rows.tsv" | tr -d ' ')" 4
check "programs.json" "$(jq -c '[.languages, (.flow | keys), .calls.go.total.lines, .rivus_flags]' "$t/out/programs/programs.json")" '[["dart","go","rust"],["dart","go","rust"],2,["-numeric-taint"]]'
check "default programs.json" "$(jq -c '[.out_of_scope, .calls]' "$t/out/programs/default/programs.json")" '[{"dart":3,"go":3,"rust":3},null]'
check "programs summary" "$(grep -c '^## programs ' "$t/out/programs/summary.md")" 3
check "programs default summary" "$(grep -c '^## programs default' "$t/out/programs/default/summary.md")" 3
check "std rows" "$(tr '\n' ' ' < "$t/out/std/rows.tsv")" 'lang	kind dart	strings go	strings rust	strings '
check "std.json" "$(jq -c '[.languages, .no_truth, (.flow | keys)]' "$t/out/std/std.json")" '[["dart","go","rust"],[],["dart","go","rust"]]'
check "scale shapes" "$(jq -c '[.shapes[].name]' "$t/out/scale/scale.json")" '["dart-chain","go-chain","rust-chain"]'
check "scale ok and seconds" "$(jq -c '[.ok, .elapsed_seconds]' "$t/out/scale/scale.json")" '[true,30]'
check "scale times" "$(jq -c '.times' "$t/out/scale/scale.json")" '{"dart":"t","go":"t","rust":"t"}'
check "scale.md" "$(grep -c '^## scale' "$t/out/scale/scale.md")" 3
rm -rf "$t/in4"; cp -R "$t/in" "$t/in4"; jq '.ok = false | .failures = ["x"]' "$t/in4/bench-scale-rust/scale.json" > "$t/in4/s.json"; mv "$t/in4/s.json" "$t/in4/bench-scale-rust/scale.json"
scripts/ci/pages-merge.sh "$t/in4" "$t/o4" go dart rust >/dev/null 2>&1 || die "a failed gate stopped the merge"
check "a failed gate of one language" "$(jq -c '[.ok, .failures]' "$t/o4/scale/scale.json")" '[false,["x"]]'
rm -rf "$t/in5"; cp -R "$t/in" "$t/in5"; rm -rf "$t/in5/bench-scale-dart"
! scripts/ci/pages-merge.sh "$t/in5" "$t/o5" go dart rust >/dev/null 2>&1 || die "a missing scale artifact passed"
# refusals
rm -rf "$t/in2"; cp -R "$t/in" "$t/in2"; rm -rf "$t/in2/bench-combos-rust-arg"
! scripts/ci/pages-merge.sh "$t/in2" "$t/o2" go dart rust >/dev/null 2>&1 || die "a missing artifact passed"
rm -rf "$t/in9"; cp -R "$t/in" "$t/in9"; rm -rf "$t/in9/bench-axes-dart"
! scripts/ci/pages-merge.sh "$t/in9" "$t/o9" go dart rust >/dev/null 2>&1 || die "a missing artifact of the axes passed"
rm -rf "$t/in9"; cp -R "$t/in" "$t/in9"; rm -rf "$t/in9/bench-codegen-dart"
! scripts/ci/pages-merge.sh "$t/in9" "$t/o9" go dart rust >/dev/null 2>&1 || die "a missing artifact of the codegen set passed"
rm -rf "$t/in7"; cp -R "$t/in" "$t/in7"; rm -rf "$t/in7/bench-programs-dart"
! scripts/ci/pages-merge.sh "$t/in7" "$t/o7" go dart rust >/dev/null 2>&1 || die "a missing artifact of the programs passed"
rm -rf "$t/in9"; cp -R "$t/in" "$t/in9"; rm -rf "$t/in9/bench-std-dart"
! scripts/ci/pages-merge.sh "$t/in9" "$t/o9" go dart rust >/dev/null 2>&1 || die "a missing artifact of the std functions passed"
rm -rf "$t/in8"; cp -R "$t/in" "$t/in8"; sed -i.bak 's/^- rivus: aaaa/- rivus: cccc/' "$t/in8/bench-programs-go/summary.md"
! scripts/ci/pages-merge.sh "$t/in8" "$t/o8" go dart rust >/dev/null 2>&1 || die "the programs of another commit passed"
rm -rf "$t/in6"; cp -R "$t/in" "$t/in6"; rm -rf "$t/in6/bench-combos-go-ret"
! scripts/ci/pages-merge.sh "$t/in6" "$t/o6" go dart rust >/dev/null 2>&1 || die "a missing artifact of the return direction passed"
rm -rf "$t/in6"; cp -R "$t/in" "$t/in6"; rm -rf "$t/in6/bench-combos-rust-xmod"
! scripts/ci/pages-merge.sh "$t/in6" "$t/o6" go dart rust >/dev/null 2>&1 || die "a missing artifact of the other-module direction passed"
rm -rf "$t/in6"; cp -R "$t/in" "$t/in6"; rm -rf "$t/in6/bench-combos-dart-async"
! scripts/ci/pages-merge.sh "$t/in6" "$t/o6" go dart rust >/dev/null 2>&1 || die "a missing artifact of the async direction passed"
for part in rows xmod ret; do
  rm -rf "$t/in7"; cp -R "$t/in" "$t/in7"; rm -rf "$t/in7/bench-flow-default-go-$part"
  ! scripts/ci/pages-merge.sh "$t/in7" "$t/o7" go dart rust >/dev/null 2>&1 || die "a missing default-flag artifact of the part $part passed"
done
rm -rf "$t/in3"; cp -R "$t/in" "$t/in3"; sed -i.bak 's/^- rivus: aaaa/- rivus: cccc/' "$t/in3/bench-flow-default-dart-ret/summary.md"
! scripts/ci/pages-merge.sh "$t/in3" "$t/o3" go dart rust >/dev/null 2>&1 || die "another commit passed"
rm -rf "$t/in4"; cp -R "$t/in" "$t/in4"; : > "$t/in4/bench-flow-go/calls.json"
! scripts/ci/pages-merge.sh "$t/in4" "$t/o4" go dart rust >/dev/null 2>&1 || die "an empty file passed"
echo "pages-merge_test: ok" >&2
