#!/usr/bin/env bash
# The job pages. Usage: scripts/ci/pages-build.sh <artifact directory of bench-flow> <site directory>
# Builds the directory of the site. It gets no token: the push to the gh-pages branch is a step of the workflow.
source "$(dirname "$0")/lib.sh"
art=${1:?usage: pages-build.sh <artifact directory> <site directory>}
site=${2:?usage: pages-build.sh <artifact directory> <site directory>}
[ -d "$art" ] || die "the artifact directory '$art' does not exist"
rm -rf "$site"
mkdir -p "$site"
cp -R "$art"/. "$site"/
cat > "$site/index.html" <<'HTML'
<!doctype html>
<meta charset="utf-8">
<title>rivus</title>
<h1>rivus</h1>
<p>The results of the benchmark will be here.</p>
HTML
need_nonzero "files in the site" "$(find "$site" -type f | wc -l | tr -d ' ')"
