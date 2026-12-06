#!/usr/bin/env bash
# Checks scripts/scalecmp/functime.sh: a row with an empty field (an empty gen_shapes, an empty fixed) keeps every field in its place.
# It uses a fake generator and a fake rivus, so it takes no time. scripts/ci/script-tests.sh runs it in CI. Usage: scripts/scalecmp/functime_test.sh
source "$(dirname "$0")/../ci/lib.sh"
t=$(mktemp -d "$TMP_DIR/functime-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
cat >"$t/shapes.json" <<'J'
{"defaults": {"fixed": {}}, "shapes": [{"name": "empty", "gen_shapes": "", "param": "wide", "base": 5}]}
J
cat >"$t/gen" <<'G'
#!/bin/sh
# Writes the arguments it got to args.txt of the -out directory, one per line.
out=$2
mkdir -p "$out"
printf '%s\n' "$@" >"$out/args.txt"
cp "$out/args.txt" "$ARGS_COPY"
G
cat >"$t/rivus" <<'R'
#!/bin/sh
echo '{"stats":{"duration_ms":1,"func_timeouts":0}}'
R
chmod +x "$t/gen" "$t/rivus"
ARGS_COPY=$t/args.txt SHAPES_JSON=$t/shapes.json TMPDIR=$t scripts/scalecmp/functime.sh "$t/rivus" "$t/gen" 1 >"$t/out.txt" || die "functime.sh failed"
[ "$(sed -n 1p "$t/args.txt")" = "-out" ] || die "first arg is not -out"
[ "$(sed -n 3p "$t/args.txt")" = "-shapes" ] || die "-shapes missing"
[ -z "$(sed -n 4p "$t/args.txt")" ] || [ "$(sed -n 4p "$t/args.txt")" = "-wide" ] || die "param shifted into the empty shapes field: $(sed -n 4p "$t/args.txt")"
tail -n 3 "$t/args.txt" | grep -qx -- "-wide" || die "-wide missing"
[ "$(sed -n 6p "$t/args.txt")" = 20 ] || die "n (the last call, 5 * 4) is not in its place"
grep -q '^empty'"$(printf '\t')"'5'"$(printf '\t')"'workers=1' "$t/out.txt" || die "output row is shifted: $(cat "$t/out.txt")"
echo "functime_test: OK"
