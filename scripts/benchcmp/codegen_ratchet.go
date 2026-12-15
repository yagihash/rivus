package main

import (
	"fmt"
	"io"
	"strings"
)

// The ratchet of the codegen set: scripts/bench/baselines/codegen holds, for each language and each fixture of rivus-bench (codegen/<lang>/fixtures/<shape>--<mechanism>), the
// counts of codegen.json (benchcmp codegen -json) that must not get worse. It is the ratchet of the programs (programs_ratchet.go) with the fixture in the place
// of the program and without the default flags: the flow rows are judged as the rows of baselines/flow are (and control_ok), the calls rows as the calls of
// baselines/calls are.

var codegenSet = progRatchetSet{cmd: "codegen-ratchet", baseline: "scripts/bench/baselines/codegen", counts: "codegen.json", noun: "fixtures", read: ReadCodegenCounts, calls: true}

// ReadCodegenCounts reads codegen.json (the output of benchcmp codegen -json): the form of programs.json, measured with -numeric-taint.
func ReadCodegenCounts(r io.Reader, def bool) (progMeasured, error) {
	if def {
		return progMeasured{}, fmt.Errorf("codegen.json has no side of the default flags")
	}
	m, err := ReadProgCounts(r, false)
	if err != nil {
		return m, fmt.Errorf("%s", strings.ReplaceAll(err.Error(), "programs.json", "codegen.json"))
	}
	return m, nil
}

// codegenRatchetMain is `benchcmp codegen-ratchet -counts codegen.json [-baseline FILE] [-langs L] [-update]`, and `benchcmp codegen-ratchet -base BASE_FILE [-baseline FILE]
// [-warn]`; it returns the exit code.
func codegenRatchetMain(args []string, stdout, stderr io.Writer) int {
	return progRatchetMain(codegenSet, args, stdout, stderr)
}
