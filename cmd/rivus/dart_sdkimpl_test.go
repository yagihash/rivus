package main

import (
	"strings"
	"testing"
)

// A class of the project that implements a member of an SDK type (Iterator.current, Set.lookup) does not take away what the
// SDK's own values give through that member (testdata/dart/cases/sdkimpl, and
// sdkimplown for an iterator of the project that does give the value, sdkimpldep for an implementation in a dependency).
func TestSDKMemberWithAnImplementationInTheProject(t *testing.T) {
	t.Parallel()
	rep := dartFixture(t, "sdkimpl").analyze(t, nil)
	got := sinkFuncs(rep)
	for _, fn := range []string{
		"mapEntries", "mapValues", "mapped", "byHand", "listFor", "setFor", "splitFor", "listForEach$1",
		"setLookup", "listAsMap", "patternAllMatches", "uriToFilePath", "ownFixed",
		"updateAllCb$1", "takeWhileCb$1", "updateAllSink",
	} {
		if !got[fn] {
			t.Errorf("no finding in %s", fn)
		}
	}
	for _, fn := range []string{"ownClean", "ownTyped"} {
		if got[fn] {
			t.Errorf("a finding in %s", fn)
		}
	}
	if own := sinkFuncs(dartFixture(t, "sdkimplown").analyze(t, nil)); !own["ownEcho"] {
		t.Error("no finding in ownEcho")
	}
	// the only implementation is in a dependency that the program imports and does not use
	dep := sinkFuncs(dartFixture(t, "sdkimpldep").analyze(t, nil))
	for _, fn := range []string{"castIndex", "castKeys", "castDecoded"} {
		if !dep[fn] {
			t.Errorf("no finding in %s", fn)
		}
	}
	if dep["castClean"] {
		t.Error("a finding in castClean")
	}
	// the guess is said on the finding itself
	noted := false
	for _, f := range rep.Findings {
		if !strings.HasSuffix(f.Sink.Func, "#ownFixed") {
			continue
		}
		for _, u := range f.Uncertainties {
			noted = noted || u.Kind == "unmodeled_library_call" && u.Symbol == "dart:core#Iterator.current"
		}
	}
	if !noted {
		t.Error("the finding in ownFixed does not say that dart:core#Iterator.current was guessed")
	}
}
