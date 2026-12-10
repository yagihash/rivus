#!/bin/sh
# gofmt over the directories that hold Go code of the repository: the one place that says which (`gmake check` and CI both call it).
set -eu
bad="$(gofmt -l cmd internal testdata scripts)"
if [ -n "$bad" ]; then echo "gofmt: not formatted:"; echo "$bad"; exit 1; fi
