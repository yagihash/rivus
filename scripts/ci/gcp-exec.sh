#!/usr/bin/env bash
# The job gcp-exec: the cases of testdata/gcp, by running them.
source "$(dirname "$0")/lib.sh"
cd testdata/gcp || exit 1
go_test_pkgs -tags gcpexec -timeout 10m ./...
