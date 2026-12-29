package main

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// Where the files do not go together without the entry that was left out, the run ends with that error, and says first
// which entry was left out and why.
func TestSignatureMismatchToldBeforeError(t *testing.T) {
	dir := writeFiles(t, map[string]string{"go.mod": "module example.com/s\n\ngo 1.26\n",
		"s.go": "package main\n\nimport \"os\"\n\nfunc main() { os.UserCacheDir() }\n"})
	rule := writeFiles(t, map[string]string{"m.yaml": "model: example/s\nlanguage: go\nentries:\n" +
		"- function: os.UserCacheDir\n  signature: func()\n  moves: [{from: arg0, to: result0}]\n" +
		"- extend: os.UserCacheDir\n  add: {moves: [{from: arg0, to: result1}]}\n"}) + "/m.yaml"
	log, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = log
	_, _, err = analyzeReport(t, "-C", dir, "-rules", rule, "./...")
	os.Stderr = old
	log.Close()
	if err == nil || !strings.Contains(err.Error(), "E-moves-conflict") {
		t.Fatalf("error %v, want E-moves-conflict", err)
	}
	said, err := os.ReadFile(log.Name())
	if err != nil {
		t.Fatal(err)
	}
	if want := rule + ":4: the entry of os.UserCacheDir is not used: it says signature func()"; !strings.Contains(string(said), want) {
		t.Errorf("stderr lacks %q:\n%s", want, said)
	}
}

// The entries of a language that was skipped are not listed as not checked.
func TestSignatureOfSkippedLanguage(t *testing.T) {
	t.Setenv("RIVUS_DART_EXTRACTOR", filepath.Join(t.TempDir(), "missing"))
	dir := writeFiles(t, map[string]string{"go.mod": "module example.com/s\n\ngo 1.26\n", "s.go": "package s\n\nimport \"os\"\n\nfunc F() { os.Getenv(\"A\") }\n",
		"pubspec.yaml": "name: app\n"})
	entry := func(language, function, signature string) string {
		return writeFiles(t, map[string]string{"m.yaml": "model: example/" + language + "\nlanguage: " + language +
			"\nentries:\n- function: " + function + "\n  signature: " + signature + "\n  moves: none\n"}) + "/m.yaml"
	}
	rep, _, err := analyzeReport(t, "-C", dir, "-rules", entry("dart", "package:app/a.dart#f", "void Function()"),
		"-rules", entry("go", "os.Getenv[int]", "func()"), "./...")
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Summary.Unread.SkippedLanguages) != 1 {
		t.Fatalf("skipped languages %v, want dart", rep.Summary.Unread.SkippedLanguages)
	}
	var got []string
	for _, s := range rep.Summary.SignatureChecks {
		got = append(got, s.Language)
	}
	if !slices.Equal(got, []string{"go"}) {
		t.Errorf("signature checks of %v, want go alone", got)
	}
}

// The flag and the variable that the hint of an extractor names are those that choose the extractor that is run.
func TestSetupHintNamesWhatIsRead(t *testing.T) {
	names := regexp.MustCompile("with -([a-z-]+) or ([A-Z_]+) set")
	for _, lang := range []string{model.LangDart, model.LangRust} {
		m := names.FindStringSubmatch(setupHint(lang))
		if m == nil {
			t.Fatalf("%s: the hint %q names no flag and variable", lang, setupHint(lang))
		}
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv(m[2], "'"+exe+"' from-env")
		o := analyzeOpts{}
		if got, err := o.findExtractorCommand(lang); err != nil || !slices.Equal(got, []string{exe, "from-env"}) {
			t.Errorf("%s: with %s, command %q, %v", lang, m[2], got, err)
		}
		o = analyzeOpts{}
		fs := flag.NewFlagSet("", flag.ContinueOnError)
		o.registerLanguages(fs)
		if err := fs.Parse([]string{"-" + m[1], "'" + exe + "' from-flag"}); err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		if got, err := o.findExtractorCommand(lang); err != nil || !slices.Equal(got, []string{exe, "from-flag"}) {
			t.Errorf("%s: with -%s, command %q, %v", lang, m[1], got, err)
		}
	}
}

// A signature that the extractor leaves unanswered is said with the hint that names how to get the right one.
func TestUnansweredSignatureHint(t *testing.T) {
	o := withRun(analyzeOpts{})
	o.bundles = &ruleBundles{signatures: []modelfile.SignatureRow{{Signed: modelfile.Signed{Language: model.LangDart, Function: "package:a/a.dart#f", Signature: "void Function()"}}}}
	if err := o.noteRowSignatures(nil); err == nil || !strings.HasSuffix(err.Error(), setupHint(model.LangDart)) {
		t.Errorf("error %v, want the hint %q", err, setupHint(model.LangDart))
	}
}
