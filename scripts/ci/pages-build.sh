#!/usr/bin/env bash
# The job pages. Usage: scripts/ci/pages-build.sh <artifact directory of bench-flow> <site directory>
# Puts the result of this run into the site directory (the work tree of the gh-pages branch, which may already hold the earlier files: nothing
# of it is deleted here) and writes the page. It gets no token: the push to the gh-pages branch is a step of the workflow.
source "$(dirname "$0")/lib.sh"
art=${1:?usage: pages-build.sh <artifact directory> <site directory>}
site=${2:?usage: pages-build.sh <artifact directory> <site directory>}
[ -d "$art" ] || die "the artifact directory '$art' does not exist"
mkdir -p "$site/latest"
cp -R "$art"/. "$site/latest"/
cat > "$site/index.html" <<'HTML'
<!doctype html>
<meta charset="utf-8">
<title>rivus</title>
<h1>rivus</h1>
<p>The results of the benchmark will be here.</p>
HTML
touch "$site/.nojekyll"
need_nonzero "files in latest/" "$(find "$site/latest" -type f | wc -l | tr -d ' ')"
