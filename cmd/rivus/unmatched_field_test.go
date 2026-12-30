package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// fieldRuleFiles are a file of new field rows, one of extends of rows of that file and of a bundled field row, and the
// lines that summary.unmatched_rules has to have: the fields that are not there, whether the type is or not. typ and gone
// are a type of the program and one that it does not have, by the names of the language. `read` is read, `written` only
// written and `declared` neither.
func fieldRuleFiles(lang, typ, gone string, declarations bool) (rows, extends string, want []string) {
	head := "language: " + lang + "\nentries:\n"
	const take = "{value_from: [{label: http.request}]}"
	rows, extends = "model: test/rows\n"+head, "model: test/extends\n"+head
	fields := []string{typ + ".read", typ + ".written", typ + ".declared", typ + ".*", typ + ".nope", gone + ".nope", gone + ".*"}
	met := []string{typ + ".read", typ + ".written", typ + ".*"}
	if declarations {
		met = append(met, typ+".declared")
	}
	for _, f := range fields {
		rows += fmt.Sprintf("- field: %q\n  value_from: [{label: http.request}]\n", f)
		extends += fmt.Sprintf("- extend: %q\n  add: %s\n", f, take)
		if !slices.Contains(met, f) {
			want = append(want, "extends.yaml source field "+f, "rows.yaml source field "+f)
		}
	}
	slices.Sort(want)
	return rows, extends, want
}

func checkUnmatchedFields(t *testing.T, rep report.Report, want []string) {
	t.Helper()
	var got []string
	for _, u := range rep.Summary.UnmatchedRules {
		got = append(got, fmt.Sprintf("%s %s %s %s", u.File, u.Role, u.Kind, u.Symbol))
	}
	for i := range got {
		got[i] = got[i][strings.LastIndexByte(got[i][:strings.IndexByte(got[i], ' ')], '/')+1:]
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("unmatched_rules = %q, want %q", got, want)
	}
}

// A `field:` row of the user's, or what an `extend` of the user's adds to one, that names a field the program does not
// have is in summary.unmatched_rules, and a line of stderr says so.
func TestUnmatchedFieldRules(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("go.mod", "module example.com/uf\n\ngo 1.26\n")
	w.write("main.go", `package main

type T struct{ read, written, declared string }

type E struct{}

type A = T

func use(t *T, _ E) string {
	t.written = "x"
	return t.read
}

func main() { println(use(&T{}, E{})) }
`)
	rows, extends, want := fieldRuleFiles("go", "example.com/uf.T", "example.com/uf.Gone", true)
	// a field named through an alias of its type is met
	rows += "- field: example.com/uf.A.read\n  value_from: [{label: http.request}]\n"
	// a type with no field has none for `*`; a bundled row of a library that the program does not use is met by nothing
	rows += "- field: example.com/uf.E.*\n  value_from: [{label: http.request}]\n" +
		"- field: example.com/uf.Gone.f\n  value_from: none\n"
	// a bundled row, and one of a pack that the program does not load
	for _, f := range []string{"archive/tar.Header.Name", "github.com/go-chi/chi/v5.Context.RoutePath"} {
		extends += "- extend: " + f + "\n  add: {value_from: [{label: http.request}]}\n"
		want = append(want, "extends.yaml source field "+f)
	}
	want = append(want,
		"rows.yaml source field example.com/uf.E.*", "rows.yaml source field example.com/uf.Gone.f")
	slices.Sort(want)
	w.write("rows.yaml", rows)
	w.write("extends.yaml", extends)
	cmd := []string{"analyze", "-rules", "rows.yaml", "-rules", "extends.yaml", "."}
	var rep report.Report
	c := exec.Command(binary, cmd...)
	var stderr strings.Builder
	c.Dir, c.Stderr = w.dir, &stderr
	out, err := c.Output()
	if err := notFailed(err); err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	checkUnmatchedFields(t, rep, want)
	if line := fmt.Sprintf("%d field row(s) of your model or rule files met no field", len(want)); !strings.Contains(stderr.String(), line) {
		t.Errorf("stderr lacks %q:\n%s", line, stderr.String())
	}
}

func TestUnmatchedFieldRulesDart(t *testing.T) {
	t.Parallel()
	fx := dartFixture(t, "unmatchedfields")
	rows, extends, want := fieldRuleFiles("dart", "package:unmatchedfields/t.dart#T", "package:unmatchedfields/t.dart#Gone", true)
	const bundled = "package:archive/src/archive_file.dart#ArchiveFile.name"
	extends += "- extend: " + bundled + "\n  add: {value_from: [{label: http.request}]}\n"
	want = append(want, "extends.yaml source field "+bundled)
	slices.Sort(want)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "rows.yaml"), rows)
	write(t, filepath.Join(dir, "extends.yaml"), extends)
	rep := fx.analyze(t, nil, "-rules", filepath.Join(dir, "rows.yaml"), "-rules", filepath.Join(dir, "extends.yaml"))
	checkUnmatchedFields(t, rep, want)
}

// Rust's extractor lists no declarations of fields: a field that is only declared is not met.
func TestUnmatchedFieldRulesRust(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	proj := filepath.Join(t.TempDir(), "unmatchedfields")
	copyTree(t, "../../testdata/rust/cases/unmatchedfields", proj)
	rows, extends, want := fieldRuleFiles("rust", "unmatchedfields::T", "unmatchedfields::Gone", false)
	write(t, filepath.Join(proj, "rows.yaml"), rows)
	write(t, filepath.Join(proj, "extends.yaml"), extends)
	args := []string{"analyze", "-lang", "rust", "-C", proj, "-rules", filepath.Join(proj, "rows.yaml"), "-rules", filepath.Join(proj, "extends.yaml"), "-no-project-rules", "-yes", "-rust-extractor", bin}
	if runtime.GOOS != "darwin" {
		args = append(args, "-unsafe-host-exec")
	}
	cmd := exec.Command(binary, args...)
	cmd.Env = append(os.Environ(), "RIVUS_RUST_EXTRACTOR="+bin)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v\n%s", err, stderr.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	checkUnmatchedFields(t, rep, want)
}
