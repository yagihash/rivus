#!/usr/bin/env bash
# Usage: shard.sh <index> <total>
# Prints the names of the tests (and examples) of cmd/rivus that shard <index> of <total> runs, one on each line.
# Every name goes to exactly one shard (the awk below gives each one a single value of s in 0..total-1), and a test that is added later
# is in some shard whatever its name: nothing is chosen by what a test needs (a test that needs Dart or Rust is in a shard like any other:
# every shard has the extractors when the change can affect them). `make shard-check` runs it for every index and compares the union with
# `go test -list`.
# The heavy tests are placed by hand (PIN, "<name>:<shard>", the shard taken modulo <total>), the rest by their places in the sorted list,
# over all the shards but the last (the last one takes only what is pinned to it). PIN is for the 5 shards of a push to main and a run by hand (every test
# runs there; some, such as TestGCPRows, a run with -short skips); a pull request runs 4 shards and uses PIN4 (below) in place of PIN, so change that one for it.
# The time of the job of a shard is its setup (shard 2 also runs the checks of the Dart and Rust extractors, ci.yml, about 2 minutes), then the tests
# without t.Parallel one after the other, then the parallel ones together. The parallel ones are not free: most of them use all 4 cores of the runner
# (the analysis runs a worker for each, and many start rivus as a child process), so their phase lasts about as long as the sum of their work over 4 cores,
# and their times add up too. To estimate a shard: the times of its tests without t.Parallel (from a test's `=== RUN` to the next one in the log: one
# whose subtests are parallel reports about 0 s, but holds the others), plus, for each parallel test, its share of the parallel phase (the time it reports,
# times the length of the phase over the sum of the reported times). The runners differ by 20 to 30 % from run to run: take several runs.
# The pinned tests are those that take about 4 s or more in such an estimate, and those that must be together.
# The tests that compare against the same analysis in memory (acceptMemory in cmd/rivus/accept_test.go: the Accept tests of go-curated, and the two of the zoo)
# are pinned to one shard each, since the analysis is shared only inside one process.
# When the times drift, move a name to another shard here: nothing else depends on the place of a test. A name that is no longer a test
# is ignored.
# TestRustExtractorSaysItsSourceHash is never in shard 2: that shard runs `cargo test` of the extractor (ci.yml), which builds the extractor again without the hash.
# TestSelfAnalysisConverges runs rivus over rivus once, and is by far the longest test: PIN puts it on the last shard (4), with only as many tests beside it as even the shards out.
# ALL="<names>" (sorted, one on each line) is used instead of `go test -list` (for the check, which lists once).
set -euo pipefail
i=${1:?index}
n=${2:?total}
PIN=${PIN:-"
  TestAcceptCurated:0 TestAcceptSeesAMissingFinding:0 TestAcceptSpillCurated:0 TestAcceptSpillFunctionValues:0
  TestAcceptSpillLoadOrder:0 TestBuiltinRowsAreHitByTheZoo:0 TestDeterministicWideLevel:0 TestFindingsInGraphDart:0
  TestGCPRows:0 TestGRPCReplacementPack:0 TestMemoryLimitExceededKeepsResult:0 TestStdCallEdgesFollowUserRows:0
  TestUserExtendBesideFlags:0 TestZooExecDart:0 TestZooTruthDart:0 TestDeterministicCuratedDart:1
  TestDriftRatchetDart:1 TestExtractIsTheSameEachTime:1 TestIRSpillReadFailureStopsTheRun:1
  TestModelsCoverageStubsLoseNoFinding:1 TestProtobufReplacementPacks:1 TestReadUnmodeled:1
  TestRustAliasHeldOutputIsStable:1 TestScaleSynth:1 TestSentryReplacementPack:1 TestSkillExamples:1 TestZooPkgGo:1
  TestZooPkgRust:1 TestDeterministicCuratedRust:2 TestDeterministicGlobalWriters:2 TestDriftRatchetGo:2
  TestReadUnmodeledDart:2 TestStopMemory:2 TestStoppedRunWritesWhatWasFinished:2 TestStoppedWhileBuildingFindings:2
  TestStoppedWhileWritingTheReport:2 TestUserFilesLayeredWithBuiltin:2 TestZooMarkIndependentRust:2 TestZooRust:2
  TestAcceptSpillZoo:3 TestAcceptZoo:3 TestDartExeSameIR:3 TestDeterministicCuratedGo:3 TestDeterministicParamshare:3
  TestMemoryLimitExceededReport:3 TestNarrowedRunIsTheSameEveryTime:3 TestReadUnmodeledDartSignaturesAndReadAnyway:3
  TestReplacementPack:3 TestResolveLinesAddedAndCallsSwappedAndAnArgumentChanged:3 TestStopMemoryStages:3
  TestStoppedDartRunWritesWhatWasFinished:3 TestZooMarkIndependent:3 TestZooMarkIndependentDart:3
  TestDartClosedWorldIsSaid:4 TestNoReanalysisWhenTheRunsTimeIsUsedUp:4 TestScaleHeavyTreewalkDart:4
  TestSelfAnalysisConverges:4 TestStatsHaveTheAddsAndTheyDoNotDependOnWorkers:4
  TestStopMemoryDoesNotWaitForAStalledStep:4 TestWidenedOutputStepNoteOrder:4 TestZooCharReadsDart:4
  TestZooCharReadsRust:4 TestZooDart:4
  TestRustExtractorSaysItsSourceHash:0"}
# PIN4 is the same for 4 shards, which is what a pull request runs (with -short). TestSelfAnalysisConverges is skipped by -short unless RIVUS_SELF_ANALYSIS is
# set (a pull request that touches what moves the summary: filter `self` of ci.yml). It is pinned to shard 3 and takes about 5 minutes without t.Parallel.
# PIN4 is balanced for a run without it; when it runs (RIVUS_SELF_ANALYSIS, which is the same in every shard of a run) the tests of PIN4_SELF leave shard 3
# for the others (the later pin of a name wins). Another count than 4 uses PIN.
PIN4=${PIN4:-"
  TestDepthSummaryValues:0 TestDeterministicGlobalWriters:0 TestMemoryLimitExceededKeepsResult:0
  TestMemoryLimitExceededReport:0 TestModelsCoverageStubsLoseNoFinding:0 TestOtelMetricPureRows:0
  TestProtobufReplacementPacks:0 TestReadUnmodeledDartSignaturesAndReadAnyway:0 TestRustAliasHeldOutputIsStable:0
  TestSentryReplacementPack:0 TestSkillExamples:0 TestStdCallEdgesFollowUserRows:0 TestStopMemory:0
  TestStoppedWhileWritingTheReport:0 TestWidenedOutputStepNoteOrder:0 TestZooExecDart:0 TestAcceptSpillZoo:1
  TestAcceptZoo:1 TestBodyReplacedIsDeterministic:1 TestDartClosedWorldIsSaid:1 TestDeterministicCuratedDart:1
  TestDeterministicCuratedRust:1 TestDriftRatchetGo:1 TestGRPCReplacementPack:1
  TestNoReanalysisWhenTheRunsTimeIsUsedUp:1 TestReplacementPack:1
  TestResolveLinesAddedAndCallsSwappedAndAnArgumentChanged:1 TestScaleHeavyTreewalkDart:1
  TestUserFilesLayeredWithBuiltin:1 TestZooCharReadsRust:1 TestZooMarkIndependent:1 TestZooMarkIndependentDart:1
  TestZooTruthDart:1 TestBodyReplacedInTheExtractorIsTheSameAsTheFilter:2 TestIRSpillReadFailureStopsTheRun:2
  TestUserCopyOfAPackIsNotThePack:2 TestAcceptCurated:3 TestAcceptSeesAMissingFinding:3 TestAcceptSpillCurated:3
  TestAcceptSpillFunctionValues:3 TestAcceptSpillLoadOrder:3 TestBodyReplacedTypesAndPackagesOfTheProject:3
  TestBuiltinRowsAreHitByTheZoo:3 TestDartExeSameIR:3 TestDeterministicWideLevel:3 TestDriftRatchetDart:3
  TestFindingsInGraphDart:3 TestNarrowedRunIsTheSameEveryTime:3 TestOldGoIsNamedWhenItLeavesPackagesUnread:3
  TestReadUnmodeled:3 TestReadUnmodeledDart:3 TestScaleSynth:3 TestSelfAnalysisConverges:3
  TestStatsHaveTheAddsAndTheyDoNotDependOnWorkers:3 TestStopMemoryDoesNotWaitForAStalledStep:3 TestStopMemoryStages:3
  TestStoppedDartRunWritesWhatWasFinished:3 TestStoppedRunWritesWhatWasFinished:3 TestStoppedWhileBuildingFindings:3
  TestUserExtendBesideFlags:3 TestZooDart:3 TestZooMarkIndependentRust:3 TestZooPkgGo:3 TestZooPkgRust:3
  TestZooRust:3
  TestRustExtractorSaysItsSourceHash:0"}
PIN4_SELF=${PIN4_SELF:-"
  TestAcceptCurated:0 TestAcceptSeesAMissingFinding:0 TestAcceptSpillCurated:0 TestAcceptSpillFunctionValues:0
  TestAcceptSpillLoadOrder:0 TestReadUnmodeled:0 TestScaleSynth:0 TestDartExeSameIR:1 TestReadUnmodeledDart:1
  TestStoppedRunWritesWhatWasFinished:1 TestZooPkgRust:1 TestDriftRatchetDart:2 TestNarrowedRunIsTheSameEveryTime:2
  TestUserExtendBesideFlags:2 TestZooPkgGo:2"}
if [ "$n" = 4 ]; then
  PIN=$PIN4
  if [ -n "${RIVUS_SELF_ANALYSIS:-}" ]; then PIN="$PIN4 $PIN4_SELF"; fi
fi
if [ -n "${ALL:-}" ]; then
  all=$ALL
else
  all=$(go test -list '.' ./cmd/rivus | grep -E '^(Test|Example)' | LC_ALL=C sort)
fi
pin=$(echo $PIN)
echo "$all" | awk -v i="$i" -v n="$n" -v pin="$pin" '
  BEGIN { m = (n > 1) ? n - 1 : 1; split(pin, p, " "); for (k = 1; k in p; k++) { split(p[k], kv, ":"); pinned[kv[1]] = kv[2] % n } }
  $0 in pinned { if (pinned[$0] == i) print; next }
  { s = r++ % m; if (s == i) print }'
