#!/usr/bin/env bash
# Checks that the pins of scripts/dev-setup.sh agree (no network): for Go and for Dart, the version is a plain X.Y.Z, each
# architecture has a checksum of 64 hex digits, the checksums of a version differ from each other, and against the file at the merge base
# with origin/main (DEV_SETUP_BASE names another ref) a version changed means its checksums changed, and the other way
# round (a version raised alone, or a checksum edited alone, fails). Without such a base (a shallow clone) only the shape is
# checked. It also runs the same checks on copies of the file in a scratch repository, to see that a changed checksum is caught.
# Usage: scripts/ci/dev-setup-pins_test.sh
source "$(dirname "$0")/lib.sh"
n=0
# pins_ok <repo> <file> [base]: prints the reason and returns 1 when the pins of the file in the repo do not agree
pins_ok() {
  local repo=$1 file=$2 base=${3:-} lang archs a v line sums bv bs
  for lang in GO:amd64,arm64 DART:x64,arm64; do
    local p=${lang%%:*}
    archs=${lang#*:}
    line=$(grep -E "^${p}_VERSION=" "$repo/$file") || { echo "no ${p}_VERSION"; return 1; }
    v=${line#*=}
    n=$((n + 1))
    [[ $v =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "${p}_VERSION=$v is not X.Y.Z"; return 1; }
    sums=""
    for a in ${archs//,/ }; do
      n=$((n + 1))
      line=$(grep -E "^${p}_SHA256_${a}=" "$repo/$file") || { echo "no ${p}_SHA256_${a}"; return 1; }
      [[ ${line#*=} =~ ^[0-9a-f]{64}$ ]] || { echo "${p}_SHA256_${a} is not 64 hex digits"; return 1; }
      sums="$sums ${line#*=}"
    done
    n=$((n + 1))
    [ "$(printf '%s\n' $sums | sort -u | wc -l | tr -d ' ')" = "$(printf '%s\n' $sums | wc -l | tr -d ' ')" ] || { echo "${p}: two architectures have the same checksum"; return 1; }
    grep -qE "^${p}_SHA256_" <(grep -vE "^${p}_SHA256_(${archs//,/|})=" "$repo/$file") && { echo "${p}: an unexpected architecture"; return 1; }
    n=$((n + 1))
    [ -n "$base" ] || continue
    bv=$(git -C "$repo" show "$base:$file" | grep -E "^${p}_VERSION=")
    bs=$(git -C "$repo" show "$base:$file" | grep -E "^${p}_SHA256_")
    [ "$([ "$bv" = "$(grep -E "^${p}_VERSION=" "$repo/$file")" ] && echo same || echo changed)" = \
      "$([ "$bs" = "$(grep -E "^${p}_SHA256_" "$repo/$file")" ] && echo same || echo changed)" ] || { echo "${p}: the version and the checksums changed differently since $base"; return 1; }
  done
}
f=scripts/dev-setup.sh
base=${DEV_SETUP_BASE:-origin/main}
base=$(git merge-base HEAD "$base" 2>/dev/null) || { base=""; echo "dev-setup-pins_test: no base: only the shape is checked" >&2; }
# not in $(...): the count n must stay in this shell
pins_ok . "$f" "$base" >"$TMP_DIR/pins-out.$$" 2>&1 || die "dev-setup.sh: $(cat "$TMP_DIR/pins-out.$$")"
rm -f "$TMP_DIR/pins-out.$$"

# the same file in a scratch repository: as it is (passes), then with one character of a checksum changed, with the version
# changed alone, and with both changed (passes)
t=$(mktemp -d "$TMP_DIR/dev-setup-pins-test.XXXXXX")
trap 'rm -rf "$t"' EXIT
g() { git -C "$t" -c user.name=t -c user.email=t@example.com "$@"; }
git init -q "$t"
mkdir -p "$t/scripts"
cp "$f" "$t/$f"
g add -A && g commit -qm base
b=$(g rev-parse HEAD)
# a character that is never the first one of the checksum, so that the change is always a change
c1=$(sed -nE 's/^GO_SHA256_amd64=(.).*/\1/p' "$f")
if [ "$c1" = 0 ]; then c1=1; else c1=0; fi
pins_ok "$t" "$f" "$b" >/dev/null || die "the copy of dev-setup.sh failed"
sed -E 's/^(GO_SHA256_amd64=)./\1'"$c1"'/' "$f" > "$t/$f"
g commit -qam "one character"
out=$(pins_ok "$t" "$f" "$b") && die "a checksum changed alone passed"
case "$out" in *changed\ differently*) ;; *) die "wrong reason: $out" ;; esac
g reset -q --hard "$b"
sed -E 's/^GO_VERSION=.*/GO_VERSION=9.9.9/' "$f" > "$t/$f"
g commit -qam "version alone"
out=$(pins_ok "$t" "$f" "$b") && die "a version changed alone passed"
sed -E 's/^(GO_SHA256_amd64=)./\1'"$c1"'/; s/^GO_VERSION=.*/GO_VERSION=9.9.9/' "$f" > "$t/$f"
g commit -qam "both"
out=$(pins_ok "$t" "$f" "$b") || die "a version and checksums changed together failed: $out"
sed -E 's/^(GO_SHA256_arm64=).*/\1abc/' "$f" > "$t/$f"
g commit -qam "short"
out=$(pins_ok "$t" "$f" "$b") && die "a short checksum passed"
need_nonzero "dev-setup pin checks" "$n"
echo "dev-setup-pins_test: ok ($n checks)" >&2
