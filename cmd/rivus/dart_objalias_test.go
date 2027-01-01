package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// An object of Dart that is put into a field of another object (by a constructor), into a list, or captured by a bound method is
// the same object when it is written through the holder (internal/taint/aliassum.go; testdata/dart/cases/objalias: a function whose
// name ends in F has a flow, one that ends in C has none: it is another object). Both without and with -numeric-taint.
func TestDartObjectsHeldInOtherObjectsAreTheSameObject(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "objalias"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	// the package has no dependency: pub resolves it without the network
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
	}
	cmd := exec.Command(words[0], append(append([]string{}, words[1:]...), "run", "bin/rivus_dart.dart", dir)...)
	cmd.Dir = extractor
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	irFile := filepath.Join(t.TempDir(), "objalias.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		args := append([]string{"analyze", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml")}, flags...)
		c := exec.Command(binary, args...)
		c.Dir = dir
		out, err := c.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze %v: %v", flags, err)
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		aliased := map[string]bool{} // the findings that say pointer_alias
		for _, f := range rep.Findings {
			name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
			seen[name] = true
			for _, u := range f.Uncertainties {
				if u.Kind == taint.KindPointerAlias {
					aliased[name] = true
				}
			}
			// a note of a hop belongs to the hops of the paths (-detail snippet keeps them)
			for _, p := range f.Paths {
				for _, st := range p.StepList() {
					for _, u := range st.Notes {
						if u.Kind == taint.KindPointerAlias {
							aliased[name] = true
						}
					}
				}
			}
		}
		// the places that elemPointees and retAliasLocs add are approximations of a pointer: a flow through them is not told as exact
		for _, n := range []string{"elemLoadF", "retAliasF", "retPassF"} {
			if !seen[n] {
				t.Errorf("%v: %s: no finding: the case has a flow", flags, n)
			} else if !aliased[n] {
				t.Errorf("%v: %s: the flow goes through an aliased place but has no pointer_alias", flags, n)
			}
		}
		for _, n := range []string{"elemLoadC", "retAliasC"} {
			if seen[n] {
				t.Errorf("%v: %s: a finding where nothing flows", flags, n)
			}
		}
		for _, n := range []string{"ctorFieldF", "listElemF", "boundMethodF", "routeF", "deepClosureF", "deepBothLastF", "deepBothNameF", "deepShallowF", "deepTwoRoutesNameF", "forInTakeF", "forInTakeNamesF", "elemOfElemF", "elemOfElemVarF", "elemOfElemFieldF", "elemTwoFieldsF", "elemDeepF", "elemIdxF", "elemRetF", "mapValuesForInF", "mapEntriesForInF", "mapValuesToListF", "mapValuesVarF", "mapEntriesVarF", "mapEntriesMapF", "mapValuesForEachF", "mapEntriesForEachF", "mapValuesMapF", "mapValuesPassF", "mapValuesPassToListF", "mapValuesRetF", "listForInF", "listForEachF", "listToListForInF", "listToListVarF", "listToListForEachF", "listWhereForEachF", "listMapF", "listIdxF", "listVarHeldF", "listVarHeldToListF", "listPassF", "listPassToListF", "listRetF", "getterBlockF", "getterArrowF", "getterMethodF", "getterSetterF", "getterChainF", "getterDeepF", "literalF", "literalBackF", "builtF", "holdBothF", "manyF", "wrapF", "wrapTwiceF", "outerF", "outerTwiceF", "againF"} {
			if !seen[n] {
				t.Errorf("%v: %s: no finding: the case has a flow", flags, n)
			}
		}
		for _, n := range []string{"ctorFieldC", "listElemC", "boundMethodC", "routeC", "deepClosureC", "deepBothC", "deepNarrowC", "deepTwoRoutesNarrowC", "forInTakeC", "elemOfElemC", "elemOfElemFieldC", "elemTwoFieldsC", "elemDeepC", "elemIdxC", "elemRetC", "mapValuesForInC", "mapEntriesForInC", "mapEntriesKeyC", "mapValuesToListC", "mapValuesVarC", "mapEntriesVarC", "mapEntriesMapC", "mapValuesForEachC", "mapValuesPassC", "mapValuesRetC", "mapValuesListAddC", "mapValuesListAddWholeC", "mapValuesListSetC", "mapValuesListKeyC", "listForEachC", "listToListForInC", "listMapC", "listVarHeldC", "listPassC", "listRetC", "listToListAddC", "getterCopyC", "getterOtherC", "getterSecondC", "getterChainC", "literalApartC", "builtApartC", "holdBothC", "wrapApartC", "outerApartC", "wrapCallsC", "outerCallsC"} {
			if seen[n] {
				t.Errorf("%v: %s: a finding where nothing flows", flags, n)
			}
		}
	}
}
