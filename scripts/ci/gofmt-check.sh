#!/bin/sh
# gofmt over the directories that hold Go code of the repository, and the check of the comments (comment-leak.sh): the one place that says which (`gmake check` and CI both call it).
set -eu
bad="$(gofmt -l cmd internal testdata scripts)"
if [ -n "$bad" ]; then echo "gofmt: not formatted:"; echo "$bad"; exit 1; fi
# the comments of the code say why, not which goal, task or decision (the same place CI and `make check` both run)
sh scripts/ci/comment-leak.sh
