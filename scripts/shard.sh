#!/usr/bin/env bash
# Usage: shard.sh <index> <total>
# Prints the names of the tests (and examples) of cmd/rivus that shard <index> of <total> runs, one on each line.
# Every name goes to exactly one shard (the awk below gives each one a single value of s in 0..total-1), and a test that is added later
# is in some shard whatever its name: nothing is chosen by what a test needs (a test that needs Dart or Rust is in a shard like any other:
# every shard has the extractors when the change can affect them). `make shard-check` runs it for every index and compares the union with
# `go test -list`.
# The heavy tests are placed by hand (PIN, "<name>:<shard>", the shard taken modulo <total>), the rest by their places in the sorted list,
# over all the shards but the last (the last one takes only what is pinned to it; in PIN that is TestSelfAnalysisConverges alone, which runs rivus over
# rivus once, so it is by far the longest test). The pins of PIN were chosen from the times of the shards of a push to main, which runs every
# test (some, such as TestGCPRows, a run with -short skips). Shard 2 also runs the checks of the Dart and Rust extractors (ci.yml), so it has less
# test time here.
# The tests that compare against the same analysis in memory (acceptMemory in cmd/rivus/accept_test.go: the Accept tests of go-curated, and the two of the zoo)
# are pinned to one shard each, since the analysis is shared only inside one process.
# A pull request runs 4 shards and uses PIN4 (below) in place of PIN; change that one for it.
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
# TestSelfAnalysisConverges is skipped by -short unless RIVUS_SELF_ANALYSIS is set (a pull request that touches what moves the summary: filter `self` of ci.yml); then it is the longest test, pinned to shard 1 in PIN4.
# PIN4 is the same for 4 shards, which is what a pull request runs. It pins the tests that took about 5 s or more in a run with -short when the pins were chosen,
# each to the shard whose job would be the shortest with it (longest test first). The job of a shard is its setup (shard 2 also runs the extractor checks, about 2 minutes), then the tests
# without t.Parallel one after the other, then the parallel ones together: only the first ones add up to the time of the shard, and TestSelfAnalysisConverges is one
# of them, so no other test runs beside it. A test that is not pinned goes over the shards 0 to 2. Another count uses PIN.
PIN4=${PIN4:-"
  TestAcceptCurated:2 TestAcceptSpillCurated:2 TestAcceptSpillLoadOrder:2 TestAcceptSpillZoo:3 TestAcceptZoo:3
  TestAnalyzeCategoryFilter:0
  TestBodyReplacedCallbacksAreTakenToBeCalled:2 TestBodyReplacedInTheExtractorIsTheSameAsTheFilter:3
  TestBodyReplacedIsDeterministic:0 TestBodyReplacedNamesThePackageAndNoOtherUnlessSaid:3 TestBodyReplacedOfADartPackage:0
  TestBodyReplacedTypesAndPackagesOfTheProject:3 TestBuiltinRowsAreHitByTheZoo:2 TestCharTaint:3 TestDartClosedWorldIsSaid:2
  TestDartExeSameIR:0 TestDartTestsAreNotReadUnlessAsked:2 TestDepthBoundaryGo:2 TestDepthSummaryValues:0
  TestDeterministicCuratedDart:0 TestDeterministicCuratedRust:3 TestDeterministicGlobalWriters:3 TestDeterministicWideLevel:3
  TestDriftGoHandlerFunc:2 TestDriftRatchetDart:3 TestDriftRatchetGo:3 TestFindingFlow:2
  TestFindingsInGraphConditionalNodes:0 TestFindingsInGraphDart:3 TestFindingsInGraphGuardedBy:0 TestFindingsInGraphRust:0
  TestGoGraphKeepsFindingPaths:3 TestGoKeyEmbeddedHiddenFiles:0 TestGraphFlowLayer:3 TestGraphFromTheIROfOtherLanguages:3
  TestGraphIndexIsFreshUntilSomethingChanges:0 TestGraphSitesAreTheSitesOfTheSitesCommand:3
  TestIRSpillReadFailureStopsTheRun:3 TestIRSpillRoundTripPrograms:2 TestIndexAndAnalyzeDoNotDriftWithRowsForBodies:0
  TestLastGuardEndsAStuckExtractor:3 TestLongPathSaysWhatItOmitted:0 TestMemoryLimitExceededKeepsResult:3
  TestMemoryLimitExceededReport:3 TestNarrowedRunIsTheSameEveryTime:3 TestNoBuiltinSourcesSinks:3
  TestNoBuiltinSourcesSinksSites:2 TestNoReanalysisWhenTheRunsTimeIsUsedUp:2 TestOtelCoreNumericRows:2 TestOtelCoreRows:0
  TestOtelHTTPSinks:0 TestOtelReplacementPacks:2 TestOtelTraceRows:3 TestPackagesOfTheSameModuleAreTheProject:3
  TestReadUnmodeled:3 TestReadUnmodeledDart:2 TestReadUnmodeledDartSignaturesAndReadAnyway:0
  TestReanalysisAfterADependencyFunctionIsStoppedByTheWorkLimit:0 TestReanalysisStopsAtTheLastRound:2 TestReplacementPack:3
  TestResolveAFirstCallThatWasRemovedIsNotGivenTheOtherCall:3 TestResolveLinesAddedAndCallsSwappedAndAnArgumentChanged:0
  TestRowsStandForTheBodiesOfTheProject:2 TestRustAliasHeldOutputIsStable:3 TestScaleHeavyCtxsccDart:3
  TestScaleHeavyTreewalkDart:0 TestScaleHeavyTreewalkGo:2 TestScaleSynth:3 TestSentryReplacementPack:0
  TestSiteIDsAreTheSameInEveryCommandAndTheQueryAddsNoSite:0 TestSitesCommandAgreesWithAnalyze:3 TestSkillExamples:0
  TestStatsHaveTheAddsAndTheyDoNotDependOnWorkers:3 TestStatsSayWhatTheExtractionOfGoCost:3 TestStopMemory:3
  TestStopMemoryBeforeTheAnswer:3 TestStopMemoryDoesNotWaitForAStalledStep:3 TestStopMemoryStages:3
  TestStopMemoryWritesNoDatabase:0 TestStoppedDartRunWritesWhatWasFinished:0 TestStoppedRunWritesWhatWasFinished:3
  TestStoppedWhileBuildingFindings:3 TestStoppedWhileWritingTheGraphFile:0 TestStoppedWhileWritingTheReport:0
  TestSummaryHasMemoryPhasesAndCellCounts:2 TestValidatorPackRegisterTranslation:0
  TestValidatorPackValidateMapErrorsHoldTheData:3 TestValidatorV9PackRegisterTranslation:3 TestWidenedOutputStepNoteOrder:0
  TestWorkspaceAndReplacedModulesAreTheProject:2 TestZooCharReadsRust:2 TestZooExecDart:3 TestZooPkgGo:0 TestZooPkgRust:3
  TestSelfAnalysisConverges:1
  TestRustExtractorSaysItsSourceHash:0"}
if [ "$n" = 4 ]; then PIN=$PIN4; fi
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
