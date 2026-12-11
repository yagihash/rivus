package main

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
)

// The ratchet of the axes: scripts/bench/baselines/axes holds, for each language and each fixture of rivus-bench (axes/<lang>/fixtures/<axis>--<variant>), the
// counts of axes.json (benchcmp axes -json) that must not get worse. It is the ratchet of the programs (programs_ratchet.go) with the fixture in the place of the
// program, and without the calls and the default flags: the flow rows are judged as the rows of baselines/flow are (silent_miss, false_positive, match, and
// match_caveat that must equal the measurement), and control_ok too, which is what the axes are for: a control that is no longer reported as nothing means the
// tool has stopped telling the pair apart. A count that gets worse fails, one that gets better fails until the baseline is rewritten (benchcmp axes-ratchet
// -update), and a pull request must not make the file worse than the one of its base (-base).

var axesSet = progRatchetSet{cmd: "axes-ratchet", baseline: "scripts/bench/baselines/axes", counts: "axes.json", noun: "fixtures", read: ReadAxesCounts}

// ReadAxesCounts reads axes.json (the output of benchcmp axes -json). A measured language with no flow row is an error (nothing was measured).
func ReadAxesCounts(r io.Reader, def bool) (progMeasured, error) {
	if def {
		return progMeasured{}, fmt.Errorf("axes.json has no side of the default flags")
	}
	var j axesJSON
	if err := json.NewDecoder(r).Decode(&j); err != nil {
		return progMeasured{}, err
	}
	if !slices.Contains(j.RivusFlags, "-numeric-taint") {
		return progMeasured{}, fmt.Errorf("axes.json was not measured with -numeric-taint: the ratchet of the axes guards the measurement with the flags of bench-flow")
	}
	out := progMeasured{File: ProgramsRatchetFile{}, NoTruth: j.NoTruth, Rows: map[string]int{}, Lines: map[string]int{}}
	for _, l := range j.Languages {
		fc := j.Flow[l]
		if fc == nil || fc.Total == nil || fc.Total.Rows == 0 {
			return progMeasured{}, fmt.Errorf("axes.json: %s has no flow row", l)
		}
		fixtures := map[string]ProgBaseline{}
		for n, c := range fc.Programs {
			fixtures[n] = ProgBaseline{Flow: flowBaseline(c)}
		}
		out.Rows[l] = fc.Total.Rows
		out.File[l] = fixtures
	}
	return out, nil
}

// axesRatchetMain is `benchcmp axes-ratchet -counts axes.json [-baseline FILE] [-langs L] [-update]`, and `benchcmp axes-ratchet -base BASE_FILE [-baseline FILE]
// [-warn]`; it returns the exit code.
func axesRatchetMain(args []string, stdout, stderr io.Writer) int {
	return progRatchetMain(axesSet, args, stdout, stderr)
}
