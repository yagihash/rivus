package modelfile

import (
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/libfacts"
)

// The `facts` of testdata/samples/facts.yaml are the facts that the analysis reads (internal/libfacts), no more and no
// fewer.
func TestFactsSampleIsTheTableOfTheAnalysis(t *testing.T) {
	const name = "testdata/samples/facts.yaml"
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	set, err := Load([]File{{Name: name, Data: data, Bundled: true}})
	if err != nil {
		t.Fatal(err)
	}
	types, functions, packages := map[string]bool{}, map[string]libfacts.OperandMethods{}, map[string]bool{}
	content := map[string]bool{}
	for _, f := range set.Models[0].Facts {
		switch f := f.(type) {
		case *TypeFact:
			if f.KeepsWrites {
				types[f.Type] = true
			}
			if f.HoldsWritesAsContent {
				content[f.Type] = true
			}
		case *FunctionFact:
			functions[f.Function] = libfacts.OperandMethods{To: f.OperandMethodsTo.Text, Only: f.OnlyOperandMethods}
		case *PackageFact:
			packages[f.Package] = f.RecoversPanics
		}
	}
	if !maps.Equal(types, libfacts.KeepsWrites) {
		t.Errorf("types: %v, the table has %v", types, libfacts.KeepsWrites)
	}
	if !maps.Equal(content, libfacts.ContentWriters) {
		t.Errorf("content writers: %v, the table has %v", content, libfacts.ContentWriters)
	}
	if !maps.Equal(functions, libfacts.Functions) {
		t.Errorf("functions: %v, the table has %v", functions, libfacts.Functions)
	}
	if !maps.Equal(packages, libfacts.RecoveringPackages) {
		t.Errorf("packages: %v, the table has %v", packages, libfacts.RecoveringPackages)
	}
}

func TestFacts(t *testing.T) {
	for _, c := range []struct {
		facts string
		want  Code
	}{
		{"{function: a.F, operand_methods_to: arg1}", ""},
		{"{function: a.F}", CodeMissingField},
		{"{type: a.T}", CodeMissingField},
		{"{type: a.T, keeps_writes: false}", CodeValue},
		{"{package: a, recovers_panics: yes-please}", CodeValue},
		{"{type: a.T, package: a, keeps_writes: true}", CodeMissingField},
		{"{keeps_writes: true}", CodeMissingField},
		{"{function: a.F, operand_methods_to: recv}", CodePosition},
		{"{function: a.F, operand_methods_to: result.value}", CodePosition},
		{"{package: a, recovers_panics: true, keeps_writes: true}", CodeUnknownField},
		{"{package: a, recovers_panics: true}, {package: a, recovers_panics: true}", CodeDuplicateRow},
	} {
		got := loadText(t, bundledModel("facts: ["+c.facts+"]\nentries: []\n"))
		if (c.want == "") != (got == "") || !strings.Contains(got, string(c.want)) {
			t.Errorf("%s: got %q, want %q", c.facts, got, c.want)
		}
	}
	if got := loadText(t, userModel("facts: [{package: a, recovers_panics: true}]\nentries: []\n")); !strings.Contains(got, string(CodeBundledOnly)) {
		t.Errorf("facts in a user's file: %q", got)
	}
}
