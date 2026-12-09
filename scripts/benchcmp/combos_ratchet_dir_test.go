package main

import (
	"strings"
	"testing"
)

// TestCheckCombosRatchetDir: a job that measures one direction (the matrix of bench-combos in ci.yml) checks that direction only, and the two jobs together
// fail where the one job of both directions failed.
func TestCheckCombosRatchetDir(t *testing.T) {
	base := comboBase()
	dart := base["dart"]
	delete(base, "dart")
	base["go:ret"] = ComboLangBaseline{Contexts: map[string]ComboContextBaseline{"call": {Flow: &ProgFlowBaseline{Baseline: Baseline{Match: 5}}, Calls: &ComboCallsBaseline{Edge: 6}}}}
	arg := cloneCombos(t, base)
	delete(arg, "go:ret")
	ret := CombosRatchetFile{"go:ret": cloneCombos(t, base)["go:ret"]}
	langs := []string{"go"}

	if got := checkCombosRatchetDir(base, measured(arg), langs, dirArg); len(got) != 0 {
		t.Errorf("the argument direction alone failed: %v", got)
	}
	if got := checkCombosRatchetDir(base, measured(ret), langs, dirRet); len(got) != 0 {
		t.Errorf("the return direction alone failed: %v", got)
	}
	// both directions in one job, with only the argument one measured: the return direction is missing
	if got := checkCombosRatchetDir(base, measured(arg), langs, "both"); len(got) == 0 {
		t.Error("a measurement without go:ret passed in the job of both directions")
	}
	// the wrong direction does not pass for the other
	if got := checkCombosRatchetDir(base, measured(ret), langs, dirArg); len(got) == 0 {
		t.Error("the return measurement passed as the argument direction")
	}
	if got := checkCombosRatchetDir(base, measured(arg), langs, dirRet); len(got) == 0 {
		t.Error("the argument measurement passed as the return direction")
	}
	worse := cloneCombos(t, ret)
	c := worse["go:ret"].Contexts["call"]
	c.Flow = &ProgFlowBaseline{Baseline: Baseline{Match: 4}}
	worse["go:ret"].Contexts["call"] = c
	if got := strings.Join(checkCombosRatchetDir(base, measured(worse), langs, dirRet), "\n"); !strings.Contains(got, "go:ret/call flow: match 5 -> 4 (worse)") {
		t.Errorf("the worse count of go:ret is not named: %s", got)
	}
	// a language of the job that has no ground truth in the return direction is said, not failed
	if got := checkCombosRatchetDir(CombosRatchetFile{"dart": dart}, measured(CombosRatchetFile{}, "dart:ret"), []string{"dart"}, dirRet); len(got) != 0 {
		t.Errorf("dart:ret without a ground truth failed: %v", got)
	}
}
