#!/bin/sh
# 手元の測定だけ(CI には入れない): scale watch の形(shapes.json の N・2N・4N、giant は 8000・16000 も)で、
# 1 つの関数の 1 回の解析の最大の時間(stats.slowest_funcs、-pass-stats)を測る。
# 使い方: scripts/scalecmp/functime.sh <rivus> <goscalegen> [workers...]   (workers の既定: 1 と 0(既定))
# 欄の区切りは \037(空白類でない)にする: タブだと read が続く区切りを 1 つにまとめ、空の欄(fixed など)で後ろの欄がずれる。
# SHAPES_JSON で shapes.json の代わりを渡せる(テスト用)。
# 時間は時計なので、走らせるごとに違う。func_timeouts が 1 以上の測定は使えない(印を付ける)。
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
			(cd "$d" && "$rivus" analyze -workers "$w" -no-deps -lang go -detail summary -pass-stats -rules rules.yaml ./... >out.json 2>/dev/null || true)
			jq -r --arg s "$name" --argjson n "$n" --argjson w "$w" '.stats as $t | "\($s)\t\($n)\tworkers=\($w)\tduration_ms=\($t.duration_ms)\tfunc_timeouts=\($t.func_timeouts)\tmax_ms=\(($t.slowest_funcs // [{max_ms:0}])[0].max_ms)\ttop=" + ([($t.slowest_funcs // [])[] | "\(.func)|\(.max_ms)ms|adds=\(.adds)"] | join(" ; "))' "$d/out.json"
			rm -rf "$d"
		done
	done
done
