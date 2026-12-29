package main

import (
	"fmt"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sigcheck"
)

// An entry of a user's model file takes effect where the function of the program has the type it writes. Where it has
// another, the entry is not used, so that the shipped row it replaced is in use again, and the run says so.
func TestSignatureOfModelEntry(t *testing.T) {
	const main = `package main

import (
	"database/sql"
	"net/http"
	"os"

	"example.com/sig/lib"
)

func main() {
	var db *sql.DB
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		db.Query(os.ExpandEnv(r.FormValue("q")))
		lib.Run(r.FormValue("r"))
	})
}
`
	const lib = "package lib\n\nfunc Run(cmd string) { run(cmd) }\n\nfunc run(string)\n"
	// os.ExpandEnv passes what it is given by a shipped row; lib.Run is a sink by the user's entry and the user's extend
	model := func(signature, sink, extend string) string {
		out := "model: example/sig\nlanguage: go\nentries:\n- function: os.ExpandEnv\n" + signature + "  moves: none\n" +
			"- function: example.com/sig/lib.Run\n" + sink + "  used_as: [{label: sql.statement, at: arg0}]\n"
		return out + extend
	}
	const extend = "- extend: example.com/sig/lib.Run\n  add: {used_as: [{label: file.path, at: arg0}]}\n"
	const right, wrong, wrongSink = "  signature: func(string) string\n", "  signature: func([]byte) string\n", "  signature: func(int)\n"
	dir := writeFiles(t, map[string]string{"go.mod": "module example.com/sig\n\ngo 1.26\n", "main.go": main, "lib/lib.go": lib})
	for _, c := range []struct {
		name, model string
		categories  []string
		checks      []string // result line actual
	}{
		{"no signature", model("", "", ""), []string{"sql_injection"}, nil},
		{"they fit", model(right, "  signature: func(string)\n", ""), []string{"sql_injection"}, nil},
		{"the replaced shipped row is back", model(wrong, "", ""), []string{"sql_injection", "sql_injection"}, []string{"mismatch 4 [func(s string) string]"}},
		{"a sink is left out", model("", wrongSink, ""), nil, []string{"mismatch 6 [func(cmd string)]"}},
		{"an extend is left", model("", wrongSink, extend), []string{"path_traversal"}, []string{"mismatch 6 [func(cmd string)]"}},
		{"a function the program does not have", model("", "", "- function: os.NoSuch\n  signature: func()\n  moves: none\n"), []string{"sql_injection"}, nil},
		{"the types cannot be told", model("", "", "- function: os.Getenv[int]\n  signature: func()\n  moves: none\n"), []string{"sql_injection"}, []string{"unverified 8 type_arguments"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			rule := writeFiles(t, map[string]string{"m.yaml": c.model}) + "/m.yaml"
			log, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
			if err != nil {
				t.Fatal(err)
			}
			old := os.Stderr
			os.Stderr = log
			rep, _, err := analyzeReport(t, "-C", dir, "-rules", rule, "./...")
			os.Stderr = old
			log.Close()
			if err != nil {
				t.Fatal(err)
			}
			said, err := os.ReadFile(log.Name())
			if err != nil {
				t.Fatal(err)
			}
			stderr := string(said)
			var categories []string
			for _, f := range rep.Findings {
				categories = append(categories, f.Category)
			}
			slices.Sort(categories)
			if !reflect.DeepEqual(categories, c.categories) {
				t.Errorf("findings %v, want %v\n%s", categories, c.categories, stderr)
			}
			var checks []string
			for _, s := range rep.Summary.SignatureChecks {
				why := s.Reason
				if s.Result == report.SignatureMismatch {
					why = fmt.Sprint(s.Actual)
				}
				checks = append(checks, fmt.Sprintf("%s %d %s", s.Result, s.Line, why))
				if s.File != rule {
					t.Errorf("file %q, want %q", s.File, rule)
				}
				// the line of stderr has the place, the type that was written and those of the function
				for _, want := range append([]string{fmt.Sprintf("%s:%d: ", rule, s.Line), s.Signature}, s.Actual...) {
					if !strings.Contains(stderr, want) {
						t.Errorf("stderr lacks %q:\n%s", want, stderr)
					}
				}
			}
			if !slices.Equal(checks, c.checks) {
				t.Errorf("signature checks %q, want %q", checks, c.checks)
			}
		})
	}
}

// What no Go types tell is said not to be checked: the entry of another language, and any entry of a run of an IR file.
func TestSignatureNotChecked(t *testing.T) {
	signed := func(language string) string {
		return "model: example/" + language + "\nlanguage: " + language + "\nentries:\n- function: a.F\n  signature: func(int)\n  moves: none\n"
	}
	c := newCommon()
	c.bundles = &ruleBundles{}
	files := []userFile{{path: "go.yaml", data: []byte(signed("go"))}, {path: "rust.yaml", data: []byte(signed("rust"))}, {path: "dart.yaml", data: []byte(signed("dart"))}}
	layered, err := layerer{}.layerUser(files, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.bundles.signatures = layered.signatures
	for _, tc := range []struct {
		read  []string
		typed bool
		want  []string
	}{
		{[]string{"go"}, true, nil},
		{[]string{"go", "rust", "dart"}, true, []string{"dart.yaml language_not_checked", "rust.yaml language_not_checked"}},
		{nil, false, []string{"dart.yaml language_not_checked", "go.yaml no_types", "rust.yaml language_not_checked"}},
	} {
		var got []string
		for _, s := range c.signatureChecks(tc.read, tc.typed) {
			got = append(got, s.File+" "+s.Reason)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("read %v: %v, want %v", tc.read, got, tc.want)
		}
	}
}

// A signature that does not read as a type is refused with the file and the line.
func TestSignatureSyntax(t *testing.T) {
	dir := writeFiles(t, map[string]string{"go.mod": "module example.com/s\n\ngo 1.26\n", "s.go": "package s\n",
		"m.yaml": "model: example/s\nlanguage: go\nentries:\n- function: example.com/s.F\n  signature: \"func(\"\n  moves: none\n"})
	_, _, err := analyzeReport(t, "-C", dir, "-rules", dir+"/m.yaml", "./...")
	if err == nil || !strings.Contains(err.Error(), "m.yaml:5: E-signature-syntax") {
		t.Errorf("error %v", err)
	}
}

// An entry for every major of a module is left out only where no major of the program has its type.
func TestJudgeSignatureOfMajors(t *testing.T) {
	major := func(path string, param types.BasicKind) *types.Package {
		pkg := types.NewPackage(path, "p")
		in := types.NewTuple(types.NewVar(token.NoPos, pkg, "", types.Typ[param]))
		pkg.Scope().Insert(types.NewFunc(token.NoPos, pkg, "F", types.NewSignatureType(nil, nil, nil, in, nil, false)))
		return pkg
	}
	ix := sigcheck.NewIndex([]*types.Package{major("x/p/v2", types.String), major("x/p/v3", types.Int)})
	for _, c := range []struct {
		signature string
		want      goSignature
	}{
		{"func(bool)", goSignature{result: sigcheck.Mismatch, actual: []string{"func(int)", "func(string)"}}},
		{"func(int)", goSignature{result: sigcheck.Undecided, reason: report.SignatureMajors}},
	} {
		if got := judgeSignature(ix, modelfile.Signed{Language: "go", Function: "x/p/v*.F", Signature: c.signature}); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.signature, got, c.want)
		}
	}
}
