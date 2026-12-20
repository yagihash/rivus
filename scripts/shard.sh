#!/usr/bin/env bash
# Usage: shard.sh <index> <total>
# Prints the names of the tests (and examples) of cmd/rivus that shard <index> of <total> runs, one on each line.
# Every name goes to exactly one shard (the awk below gives each one a single value of s in 0..total-1), and a test that is added later
# is in some shard whatever its name: nothing is chosen by what a test needs (a test that needs Dart or Rust is in a shard like any other:
# every shard has the extractors when the change can affect them). `make shard-check` runs it for every index and compares the union with
# `go test -list`.
# The heavy tests are placed by hand (PIN, "<name>:<shard>", the shard taken modulo <total>), the rest by their places in the sorted list,
# over all the shards but the last (the last one takes only what is pinned to it: TestSelfAnalysisConverges alone, which runs rivus over
# rivus once, so it is by far the longest test). The pins were chosen from the times of the shards in CI
# (the heavy ones of a pull request, which runs with -short, and the ones that only a push to main runs: TestDeterministic*, TestGCPRows),
# so that both the pull request and main have shards of about the same time. Shard 2 also runs the checks of the Dart and Rust extractors
# (ci.yml), so it has less here.
# The tests that compare against the same analysis in memory (acceptMemory in cmd/rivus/accept_test.go: the Accept tests of go-curated, and the two of the zoo)
# are pinned to one shard each, since the analysis is shared only inside one process.
# A pull request runs 3 shards and uses PIN3 (below) in place of PIN; change that one for it.
# When the times drift, move a name to another shard here: nothing else depends on the place of a test. A name that is no longer a test
# is ignored.
# TestRustExtractorSaysItsSourceHash is never in shard 2: that shard runs `cargo test` of the extractor (ci.yml), which builds the extractor again without the hash.
# ALL="<names>" (sorted, one on each line) is used instead of `go test -list` (for the check, which lists once).
set -euo pipefail
i=${1:?index}
n=${2:?total}
PIN=${PIN:-"
  TestAcceptSpillCurated:1 TestBodyReplacedCallbacksAreTakenToBeCalled:0 TestBodyReplacedFunctionGivenIsASinkAtTheCall:0
  TestBodyReplacedNamesThePackageAndNoOtherUnlessSaid:0 TestBuiltinRowsAreHitByTheZoo:0 TestDartExeSameIR:0
  TestDartTestsAreNotReadUnlessAsked:0 TestDeterministicCuratedRust:0 TestSelfAnalysisConverges:4 TestDeterministicGlobalWriters:0
  TestIRSpillGoBigConstantSameResult:0 TestIRSpillReadFailureRust:0 TestIRSpillReadFailureStopsTheRun:0
  TestIRSpillRoundTripPrograms:0 TestMaxMemoryKeepsResult:0 TestPackagesOfTheSameModuleAreTheProject:0
  TestPassStatsChangeNothing:0 TestPassStatsSummarySizes:3 TestZooCharReadsRust:0 TestAcceptCurated:1
  TestAcceptSpillFunctionValues:1 TestAcceptSpillLoadOrder:1 TestBodyReplacedOfADartPackage:1 TestCharReadInCalleeNote:1
  TestDeterministicParamshare:1 TestGraphFromTheIROfOtherLanguages:1 TestMajorWildcardRowMeetsEveryMajor:1
  TestMemoryLimitExceededKeepsResult:1 TestNarrowedRunIsTheSameEveryTime:1 TestNoBuiltinSourcesSinksSites:1
  TestStatsHaveTheAddsAndTheyDoNotDependOnWorkers:1 TestWidenedOutputStepNoteOrder:1 TestZooCharReadsDart:1 TestZooDart:1
  TestZooExecGo:1 TestZooExecRust:1 TestZooMarkIndependent:1 TestZooMarkIndependentDart:1 TestZooPkgRust:1
  TestAcceptSeesAMissingFinding:2 TestAcceptSpillZoo:3 TestAnalyzeCategoryFilter:2 TestAnalyzeCategoryFilterIsExactSubset:2
  TestBodyReplacedInTheExtractorIsTheSameAsTheFilter:2 TestBodyReplacedIsInTheIndexKey:2 TestDepthSummaryValues:2
  TestDeterministicCuratedDart:2 TestDeterministicLargeSCC:2 TestGCPRows:2 TestGraphIndexIsFreshUntilSomethingChanges:2
  TestIRSpillReadFailureDart:2 TestLongPathSaysWhatItOmitted:2 TestMemoryLimitExceededReport:2 TestSitesCommandAgreesWithAnalyze:2
  TestZooPkgGo:2 TestZooRust:2 TestAcceptZoo:3 TestBodyReplacedCallsAreTheRowOrUnmodeled:3 TestBodyReplacedIsDeterministic:3
  TestBodyReplacedOfAProjectRuleFile:3 TestCharTaint:3 TestDepthBoundaryGo:3 TestDeterministicCuratedGo:3
  TestGraphSitesAreTheSitesOfTheSitesCommand:3 TestIRSpillDartSameResult:3
  TestNoBuiltinSourcesSinks:3 TestNoBuiltinSourcesSinksCategories:3 TestReadDeclaredBodiesIsTheRunWithoutTheDeclaration:3
  TestScaleSynth:3 TestWorkspaceAndReplacedModulesAreTheProject:3 TestZooExecDart:3 TestZooGo:3 TestZooMarkIndependentRust:3
  TestRustExtractorSaysItsSourceHash:0"}
# TestSelfAnalysisConverges is skipped by -short unless RIVUS_SELF_ANALYSIS is set (a pull request that touches what moves the summary: filter `self` of ci.yml); then it is the longest test, pinned to shard 1 in PIN3.
# PIN3 is the same for 3 shards, which is what a pull request runs (a run with -short never gets to the tests that only main runs, so the last shard is
# not kept for them). The first lines (down to TestZooPkgGo) are the slow tests of a run with -short, placed by hand (longest first, to the shard
# with the least time so far, with shard 2 starting behind for the extractor checks); the tests of a package run in parallel (t.Parallel), so the
# times of the tests in a shard do not add up to the time of the shard, and a place that was measured wins over the order. The lines after
# them are tests moved to shard 0 later because the measured times of the shards asked for it, each on a line of its own. Some were moved in place instead
# (they keep their old line): TestNarrowedRunIsTheSameEveryTime and TestScaleSynth from shard 0 to 1, since shard 0 ran 204 s of tests against 72 s on each of
# the other two; then TestMemoryLimitExceededReport and TestStatsHaveTheAddsAndTheyDoNotDependOnWorkers from shard 2 to 0, and
# TestMemoryLimitExceededKeepsResult from shard 2 to 1, because shard 2 also runs the extractor checks. The rest goes over
# shards 0 and 1 as above. Another count uses PIN.
PIN3=${PIN3:-"
  TestAcceptCurated:2 TestAcceptSeesAMissingFinding:1 TestAcceptSpillCurated:2 TestAcceptSpillFunctionValues:0
  TestAcceptSpillLoadOrder:2 TestAcceptSpillZoo:2 TestAcceptZoo:2 TestAnalyzeCategoryFilter:0
  TestBodyReplacedCallbacksAreTakenToBeCalled:0 TestBodyReplacedCallsAreTheRowOrUnmodeled:2
  TestBodyReplacedFunctionGivenIsASinkAtTheCall:2 TestBodyReplacedGenericsInTheExtractor:2
  TestBodyReplacedInTheExtractorIsTheSameAsTheFilter:2 TestBodyReplacedIsDeterministic:0 TestBodyReplacedIsInTheIndexKey:0
  TestBodyReplacedNamesThePackageAndNoOtherUnlessSaid:2 TestBodyReplacedOfAProjectRuleFile:2 TestBuiltinRowsAreHitByTheZoo:2
  TestCharReadHandedToCallInCalleeNote:1 TestCharReadInCalleeNote:2 TestCharTaint:0 TestDepthBoundaryGo:2 TestDepthSummaryValues:0
  TestDeterministicGlobalWriters:0 TestDeterministicLargeSCC:0 TestGoGraphKeepsFindingPaths:2 TestGraphIgnoresWhatWasNotRead:1
  TestGraphIsStaleForAnotherRivus:1 TestGraphSitesAreTheSitesOfTheSitesCommand:0 TestIRInputHasNoTargetUnlessDirIsGiven:1
  TestIRSpillReadFailureStopsTheRun:0 TestIRSpillRoundTripPrograms:0 TestMajorWildcardRowMeetsEveryMajor:0
  TestMaxMemoryKeepsResult:2 TestMemoryLimitExceededKeepsResult:1 TestMemoryLimitExceededReport:0
  TestModelsCoverageStubsLoseNoFinding:0 TestNarrowedRunIsTheSameEveryTime:1 TestNoBuiltinSourcesSinks:2
  TestNoBuiltinSourcesSinksSites:2 TestPassStatsChangeNothing:2 TestPassStatsSummarySizes:1 TestScaleSynth:1
  TestSitesCommandAgreesWithAnalyze:0 TestSkillExamples:0 TestStatsHaveTheAddsAndTheyDoNotDependOnWorkers:0
  TestWidenedOutputStepNoteOrder:0 TestZooExecGo:2 TestZooGo:0 TestZooMarkIndependent:1 TestZooPkgGo:2
  TestSelfAnalysisConverges:1
  TestDeterministicCuratedRust:0
  TestLongPathSaysWhatItOmitted:0
  TestDartClosedWorldIsSaid:0
  TestGraphIndexIsFreshUntilSomethingChanges:0
  TestPassStatsTopAndSort:0
  TestRustExtractorSaysItsSourceHash:0"}
if [ "$n" = 3 ]; then PIN=$PIN3; fi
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
