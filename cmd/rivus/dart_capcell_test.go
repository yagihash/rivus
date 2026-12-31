package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A closure of Dart that is called in another function than the one that made it (returned, passed as an argument, a local
// function passed as an argument) is called with the values it captured: the closure value carries them
// (internal/taint/capcells.go), and the call binds them (testdata/dart/cases/capcell: a function whose name ends in F has a
// flow, one that ends in C has none; KnownC: none, but a false positive that is known). No capture_unbound is said of them. Both without and with -numeric-taint.
func TestDartCapturedValuesCarriedByTheClosure(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "capcell"))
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
	irFile := filepath.Join(t.TempDir(), "capcell.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}, {"-k", "4", "-dep-k", "4"}, {"-k", "8", "-dep-k", "8"}} {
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
		for _, f := range rep.Findings {
			name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
			name, _, _ = strings.Cut(name, "$") // a sink in a local function is the case's
			seen[name] = true
			if strings.HasSuffix(name, "C") && !strings.HasSuffix(name, "KnownC") {
				t.Errorf("%v: %s: a finding where nothing flows", flags, name)
			}
		}
		for _, n := range []string{"returnedF", "returnedTwiceF", "argApplyF", "argTwiceF", "localFnArgF", "writeByRefF", "flowThenF", "holderF", "holderFnF", "listParamF", "listFnsF", "fnListF", "directTagF", "twiceTagF", "loopTagF", "listTagF", "mapKeyFnsF", "flowF", "flowSingleF", "keptRightF", "keptTwoF", "keptByRefF", "wholeF", "methodF", "argF", "writingF", "nestedF", "dynamicF", "heldF", "heldItselfF", "abstractF", "storedF", "innerAbstractF", "mixinF", "noSuchMethodF", "ranF", "ranWholeF", "ranSwapF", "ranTearOffF", "nestedRanF", "stepsF", "stepsSwapF", "defaultedF", "setterF", "nestedDefaultedF", "defaultStepF", "condStepF", "mapPickF", "staticStepF"} {
			if !seen[n] {
				t.Errorf("%v: %s: no finding: the case has a flow", flags, n)
			}
		}
		// false positives that are known (lib/fields.dart, lib/kept.dart and lib/called.dart say why): when one is fixed, rename the case to C
		for _, n := range []string{"pipeThenNameKnownC", "wholeKnownC", "methodKnownC", "argKnownC", "writingKnownC", "nestedKnownC", "ranSwapKnownC"} {
			if !seen[n] {
				t.Errorf("%v: %s: no finding: the case is a known false positive; if it is fixed, rename it to end in C", flags, n)
			}
		}
		// mapKeyFnsF puts a list of closures that captured the source in the keys of a map: the step of the model that writes
		// them below an element of the list carries the container note (what is captured is read back from an imprecise cell)
		var raw struct {
			Findings []struct {
				Sink  struct{ Func string }
				Paths []struct {
					Steps []struct {
						Desc  string
						Notes []struct{ Kind string }
					}
				}
			}
		}
		if err := json.Unmarshal(out, &raw); err != nil {
			t.Fatal(err)
		}
		noted := false
		for _, f := range raw.Findings {
			if !strings.HasSuffix(f.Sink.Func, "#mapKeyFnsF") {
				continue
			}
			for _, p := range f.Paths {
				for _, st := range p.Steps {
					if !strings.Contains(st.Desc, "Map.putIfAbsent") {
						continue
					}
					for _, n := range st.Notes {
						noted = noted || n.Kind == "container_element_imprecision"
					}
				}
			}
		}
		if !noted {
			t.Errorf("%v: mapKeyFnsF: the step of Map.putIfAbsent has no container_element_imprecision note", flags)
		}
		for _, u := range rep.Uncertainties {
			if strings.HasPrefix(u.Detail, "capture_unbound") {
				t.Errorf("%v: capture_unbound at %s:%d: the calls bind what the closures captured", flags, u.Position.File, u.Position.Line)
			}
		}
	}
}
