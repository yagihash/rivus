#!/bin/sh
# A local measurement only (not in CI): in the shapes of scale watch (N, 2N and 4N of shapes.json; for giant, 8000 and 16000 too),
# measures the longest time of one analysis of one function (stats.slowest_funcs, -pass-stats).
# Usage: scripts/scalecmp/functime.sh <rivus> <goscalegen> [workers...]   (default workers: 1 and 0 (the default))
# The fields are separated by \037 (not whitespace): with a tab, read merges the separators that follow each other, and an empty field (fixed and the like) shifts the fields after it.
# SHAPES_JSON gives a replacement for shapes.json (for tests).
# A time is a clock reading, so it differs on every run. A measurement with func_timeouts of 1 or more cannot be used (it is marked).
set -eu
rivus=$1 gen=$2
shift 2
[ $# -gt 0 ] || set -- 1 0
cfg=${SHAPES_JSON:-$(dirname "$0")/shapes.json}
work=$(mktemp -d "${TMPDIR:-/tmp}/functime.XXXXXX")
trap 'rm -rf "$work"' EXIT
jq -r '.defaults as $d | .shapes[] | [.name, .gen_shapes, .param, .base, ((.fixed // $d.fixed) | to_entries | map("-\(.key)=\(.value)") | join(" ")), (.fixed // {} | to_entries | map("-\(.key)=\(.value)") | join(" "))] | join("\u001f")' "$cfg" |
while IFS="$(printf '\037')" read -r name shapes param base fixed own; do
	mult="1 2 4"
	[ "$name" = giant ] && mult="1 2 4 8 16"
	for m in $mult; do
		n=$((base * m))
		[ "$name" = giant ] && [ "$m" -ge 8 ] && n=$((m * 1000))
		for w in "$@"; do
			d=$work/$name-$n-$w
			# shellcheck disable=SC2086
			"$gen" -out "$d" -shapes "$shapes" -"$param" "$n" $fixed $own >/dev/null
			(cd "$d" && "$rivus" analyze -workers "$w" -no-deps -lang go -detail summary -pass-stats -rules rules.yaml -rules rules.rules.yaml ./... >out.json 2>/dev/null || true)
			jq -r --arg s "$name" --argjson n "$n" --argjson w "$w" '.stats as $t | "\($s)\t\($n)\tworkers=\($w)\tduration_ms=\($t.duration_ms)\tfunc_timeouts=\($t.func_timeouts)\tmax_ms=\(($t.slowest_funcs // [{max_ms:0}])[0].max_ms)\ttop=" + ([($t.slowest_funcs // [])[] | "\(.func)|\(.max_ms)ms|adds=\(.adds)"] | join(" ; "))' "$d/out.json"
			rm -rf "$d"
		done
	done
done
