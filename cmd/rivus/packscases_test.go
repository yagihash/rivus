package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// packCase is one case of a table of a pack: the body of a handler and the imports it needs.
type packCase struct {
	name, imports, body string
	// alone gives the case a program of its own, for one whose result another case would change.
	alone bool
	// flags are those of the analysis, for a table analysed by analyzeCasesByFlags.
	flags []string
}

// caseResult is what one analysis says of a case. findings and uncertainties are those whose position is in the file of
// the case; rep is the report of the whole program the case is in.
type caseResult struct {
	rep           *report.Report
	findings      []*taint.Finding
	uncertainties []*taint.Uncertainty
}

// analyzeCases puts the cases in one program, a file for each, and analyses it once for each set of flags: an analysis
// costs much more for the program than for a case in it. write makes the project that has the stubs of the library and
// the given main.go. The result is indexed by the set of flags, then by the case.
//
// The cases share the package: two that declare the same name do not compile, and one that writes a package variable
// which another reads changes its result. A finding that touches the files of two cases fails the test. Such cases are
// marked alone.
func analyzeCases(t *testing.T, write func(t *testing.T, main string) string, cases []packCase, flagSets ...[]string) [][]caseResult {
	t.Helper()
	var shared []int
	var programs [][]int
	for i, c := range cases {
		if c.alone {
			programs = append(programs, []int{i})
		} else {
			shared = append(shared, i)
		}
	}
	if len(shared) > 0 {
		programs = append(programs, shared)
	}
	results := make([][]caseResult, len(flagSets))
	for i := range results {
		results[i] = make([]caseResult, len(cases))
	}
	for _, program := range programs {
		analyzeProgram(t, write, cases, program, flagSets, results)
	}
	return results
}

// analyzeCasesByFlags is analyzeCases for cases that each have flags of their own: the cases of the same flags share a
// program, so that no program has a case that runs with other flags. The result is indexed by the case.
func analyzeCasesByFlags(t *testing.T, write func(t *testing.T, main string) string, cases []packCase) []caseResult {
	t.Helper()
	groups := map[string][]int{}
	for i, c := range cases {
		key := strings.Join(c.flags, " ")
		groups[key] = append(groups[key], i)
	}
	results := make([]caseResult, len(cases))
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		var group []packCase
		for _, i := range groups[key] {
			group = append(group, cases[i])
		}
		for n, got := range analyzeCases(t, write, group, group[0].flags)[0] {
			results[groups[key][n]] = got
		}
	}
	return results
}

var caseFile = regexp.MustCompile(`\bcase(\d{3})\.go\b`)

// analyzeProgram analyses the program of the cases numbered in program and fills their places in results.
func analyzeProgram(t *testing.T, write func(t *testing.T, main string) string, cases []packCase, program []int, flagSets [][]string, results [][]caseResult) {
	t.Helper()
	root := write(t, "package main\n\nfunc main() {}\n")
	files := map[string]string{}
	byFile := map[string]int{}
	for _, i := range program {
		c := cases[i]
		const main = "\nfunc main() {\n"
		src := otelMain(c.imports, c.body)
		if strings.Count(src, main) != 1 {
			t.Fatalf("case %q: want one func main to rename", c.name)
		}
		file := fmt.Sprintf("case%03d.go", i)
		files[file] = strings.Replace(src, main, "\nfunc init() {\n", 1)
		byFile[file] = i
	}
	writeTree(t, root, files)

	for n, flags := range flagSets {
		rep := analyzeAt(t, root, flags...)
		if rep.Summary.Unread != nil {
			// one file that does not compile takes the whole program: say whose it is
			var why []string
			for _, e := range rep.LoadErrors {
				msg := e.Package + ": " + e.Message
				for _, file := range caseFile.FindAllString(msg, -1) {
					if i, ok := byFile[file]; ok {
						msg += fmt.Sprintf(" (%s is case %q)", file, cases[i].name)
					}
				}
				why = append(why, msg)
			}
			t.Fatalf("%v: the program was not read: %+v\n%s", flags, rep.Summary.Unread, strings.Join(why, "\n"))
		}
		for _, i := range program {
			results[n][i].rep = rep
		}
		for _, f := range rep.Findings {
			// the whole finding, so that a source or a step in the file of another case is seen
			data, err := json.Marshal(f)
			if err != nil {
				t.Fatal(err)
			}
			touched := map[string]bool{}
			for _, file := range caseFile.FindAllString(string(data), -1) {
				touched[file] = true
			}
			i, ok := byFile[filepath.Base(f.Sink.Position.File)]
			if !ok || len(touched) != 1 {
				t.Errorf("%v: a finding is not of one case: sink %s, files %v", flags, f.Sink.Position, slices.Sorted(maps.Keys(touched)))
				continue
			}
			results[n][i].findings = append(results[n][i].findings, f)
		}
		for _, u := range rep.Uncertainties {
			if i, ok := byFile[filepath.Base(u.Position.File)]; ok {
				results[n][i].uncertainties = append(results[n][i].uncertainties, u)
			}
		}
	}
}
