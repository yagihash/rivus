#!/usr/bin/env bash
# Rewrites the `url` and `sha256` lines of the tap's Formula/rivus.rb (standard input) and writes the result to standard output (used by bump-tap of tagpr.yml).
# Usage: scripts/rewrite-formula.sh <url> <sha256> < Formula/rivus.rb > rivus.rb
# Rewrites only `url "..."` and `sha256 "..."` with two leading spaces (the declarations of the formula's body). Fails when either line is missing.
# The version changes, so the `revision <number>` line with two leading spaces is removed too (Homebrew's convention; no failure when there is no such line).
set -euo pipefail

url="${1:?usage: rewrite-formula.sh <url> <sha256>}"
sha="${2:?usage: rewrite-formula.sh <url> <sha256>}"
case "${url}${sha}" in
  *[\|\&\"\\]*)
    echo "the url or the sha256 has a character that the rewrite does not handle" >&2
    exit 1
    ;;
esac

out="$(sed -E "/^  revision [0-9]+[[:space:]]*$/d; s|^  url \".*\"|  url \"${url}\"|; s|^  sha256 \".*\"|  sha256 \"${sha}\"|")"
if ! grep -qxF "  url \"${url}\"" <<<"${out}" || ! grep -qxF "  sha256 \"${sha}\"" <<<"${out}"; then
  echo "the formula has no url or sha256 line to rewrite" >&2
  exit 1
fi
printf '%s\n' "${out}"
