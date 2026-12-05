#!/usr/bin/env bash
# The job release-build: build the release archives of HEAD as a check (not a release).
source "$(dirname "$0")/lib.sh"
scripts/build-release-archives.sh 0.0.0-check HEAD
