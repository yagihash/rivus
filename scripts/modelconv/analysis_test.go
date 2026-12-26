package main

import (
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
	"github.com/yagihash/rivus/internal/testutil"
)

// The ids of the findings are what users keep them by. An id is made of what the sink accepts, so a row without
// accepts that the rule file does not name for file.content gives the same findings other ids.
func TestConvertedFileContentKeepsTheIDs(t *testing.T) {
	embedded, _, read := readBack(t)
	// Without the dependencies: what a function of the standard library passes on is then what its row says.
	prog, err := goir.Load(testutil.Testdata(), []string{"./cases/fixedhost"}, gossa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(prog.LoadErrors) != 0 {
		t.Fatalf("load errors: %v", prog.LoadErrors)
	}
	code, err := goir.Extract(prog, goir.Options{All: true})
	if err != nil {
		t.Fatal(err)
	}
	analyze := func(sets []*model.RuleSet) []string {
		t.Helper()
		findings, _ := analyzed(t, prog, code, sets)
		return findings
	}

	wantIDs := ids(t, analyze(embedded))
	if got := ids(t, analyze(read)); !slices.Equal(got, wantIDs) {
		t.Errorf("finding ids: got %v, want %v", got, wantIDs)
	}
	const named = "net/http.Get"
	dropped := 0
	_, without := convertAndRead(t, embedded, func(all []*converted) {
		for _, c := range all {
			before := len(c.fileContent)
			c.fileContent = slices.DeleteFunc(slices.Clone(c.fileContent), func(u fileContentUse) bool { return u.function == named })
			dropped += before - len(c.fileContent)
		}
	})
	if dropped != 1 {
		t.Fatalf("%d places of %s named, want 1", dropped, named)
	}
	if got := ids(t, analyze(without)); len(got) != len(wantIDs) || slices.Equal(got, wantIDs) {
		t.Errorf("without %s named: got ids %v, want %d of which some differ from %v", named, got, len(wantIDs), wantIDs)
	}
}

// ids are the ids of the findings, sorted.
func ids(t *testing.T, findings []string) []string {
	t.Helper()
	var out []string
	for _, line := range findings {
		var f struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(line), &f); err != nil {
			t.Fatal(err)
		}
		if f.ID == "" {
			t.Fatalf("a finding without an id: %s", line)
		}
		out = append(out, f.ID)
	}
	slices.Sort(out)
	return out
}

// without is the rows of all but for one for each row of done.
func without[T any](all, done []T) []T {
	out := slices.Clone(all)
	for _, d := range done {
		if i := slices.IndexFunc(out, func(x T) bool { return reflect.DeepEqual(x, d) }); i >= 0 {
			out = slices.Delete(out, i, i+1)
		}
	}
	return out
}

// lines is each of the values as one line, sorted.
func lines[T any](t *testing.T, values []T) []string {
	t.Helper()
	var out []string
	for _, v := range values {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(data))
	}
	slices.Sort(out)
	return out
}

// compareLines names each line that only one side has.
func compareLines(t *testing.T, what string, want, got []string) {
	t.Helper()
	if slices.Equal(want, got) {
		return
	}
	t.Errorf("%s: %d in the current form, %d from the model files", what, len(want), len(got))
	for _, l := range without(want, got) {
		t.Errorf("%s only in the current form: %.600s", what, l)
	}
	for _, l := range without(got, want) {
		t.Errorf("%s only from the model files: %.600s", what, l)
	}
}

// analyzed are the findings and the uncertainties that the rules of the sets make of the program, a line for each.
func analyzed(t *testing.T, prog *gossa.Program, code *ir.Program, sets []*model.RuleSet) (findings, uncertainties []string) {
	t.Helper()
	rules := model.Merge(sets...)
	if _, err := rules.Fit(code, prog, model.DefaultMaxImplementations); err != nil {
		t.Fatal(err)
	}
	return analyzedProgram(t, code, goir.NewTexts(prog), rules, true)
}

// analyzedProgram is analyzed for rules that already fit the program, of any language. charTaint is on for Go only, as
// analyze has it without -numeric-taint.
func analyzedProgram(t *testing.T, code *ir.Program, texts ir.Texts, rules *model.Rules, charTaint bool) (findings, uncertainties []string) {
	t.Helper()
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	src := ir.MemSource(code)
	st := sites.Enumerate(src, texts, rules)
	graph, err := sg.Build(src)
	if err != nil {
		t.Fatal(err)
	}
	opts := taint.DefaultOptions()
	opts.CharTaint = charTaint
	opts.Workers = 1
	res := taint.New(graph, texts, st, rules, opts).Run()
	findings = lines(t, res.Findings)
	// a model file does not say who wrote a row, so the origin of the models on a path is not compared
	for i := range findings {
		findings[i] = modelOrigin.ReplaceAllString(findings[i], `"origin":""`)
	}
	slices.Sort(findings)
	return findings, lines(t, res.Uncertainties)
}

var modelOrigin = regexp.MustCompile(`"origin":"(builtin|human)"`)
