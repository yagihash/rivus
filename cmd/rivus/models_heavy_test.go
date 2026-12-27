package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// heavyRotation is the body of a function that is expensive to analyse: n strings that are passed round in a loop, so
// that each holds the taint of all of them.
func heavyRotation(open, decl, loop string, n int) string {
	var b strings.Builder
	b.WriteString(open)
	for i := range n {
		fmt.Fprintf(&b, decl, i, i)
	}
	b.WriteString(loop)
	for i := range n {
		fmt.Fprintf(&b, "\t\tv%d = v%d + v%d\n", i, i, (i+1)%n)
	}
	b.WriteString("\t}\n\treturn v0\n}\n")
	return b.String()
}

func goHeavyDir(t *testing.T) string {
	t.Helper()
	params := func() string {
		var p []string
		for i := range 40 {
			p = append(p, fmt.Sprintf("p%d", i))
		}
		return strings.Join(p, ", ")
	}()
	fn := func(name string) string {
		return heavyRotation("func "+name+"("+params+" string) string {\n", "\tv%d := p%d\n", "\tfor len(v0) < 100 {\n", 40)
	}
	args := strings.Repeat("s, ", 39) + "s"
	// the dependency is vendored: a module that a replace directive points to a directory would be the project's own
	return writeFiles(t, map[string]string{
		"go.mod":             "module heavy\n\ngo 1.27\n\nrequire example.org/dep v1.0.0\n",
		"vendor/modules.txt": "# example.org/dep v1.0.0\n## explicit; go 1.27\nexample.org/dep\n",
		"vendor/example.org/dep/dep.go": "package dep\n\n" + fn("Churn") + "\nfunc Small(s string) string { return s }\n" +
			"\nfunc Gen[T any](x T) T { return x }\n\ntype B[T any] struct{ v T }\n\nfunc (b *B[T]) Put(x T) T {\n\tb.v = x\n\treturn b.v\n}\n",
		"main.go": "package main\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\n\t\"example.org/dep\"\n)\n\n" + fn("churn") +
			"\nfunc small(s string) string { return s }\n\nfunc main() {\n\ts := os.Getenv(\"X\")\n\texec.Command(small(churn(" + args + "))).Run()\n\texec.Command(dep.Small(dep.Churn(" + args + "))).Run()\n\tprintln(dep.Gen(s), (&dep.B[int]{}).Put(1), (&dep.B[string]{}).Put(s))\n}\n",
		"rules.yaml": `ruleset: test/heavy@1
sources:
  - symbol: os.Getenv
    labels: [user_input]
sinks:
  - symbol: os/exec.Command
    category: command_injection
propagators:
  - symbol: example.org/dep.Small
    flows:
      - {from: arg0, to: result}
  - symbol: example.org/dep.Gen
    flows:
      - {from: arg0, to: result}
  - symbol: (*example.org/dep.B[int]).Put
    flows:
      - {from: arg0, to: result}
`,
	})
}

// runHeavy runs "rivus models heavy" in dir; a result that is incomplete (the coarse settings stop the passes early) is a result.
func runHeavy(t *testing.T, dir string, args ...string) report.Report {
	t.Helper()
	c := exec.Command(binary, append([]string{"models", "heavy"}, args...)...)
	c.Dir = dir
	c.Stdin = noInput()
	out, err := c.Output()
	var ee *exec.ExitError
	if err != nil && !(errors.As(err, &ee) && ee.ExitCode() == exitIncomplete) {
		t.Fatalf("models heavy %v: %v\n%s", args, err, stderrOf(err))
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("models heavy %v: %v\n%s", args, err, out)
	}
	return rep
}

func stderrOf(err error) string {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return string(ee.Stderr)
	}
	return ""
}

// rowKeys are the rows of the list as "kind name", in order.
func rowKeys(rows []*report.HeavyRow) []string {
	var out []string
	for _, r := range rows {
		name := r.Symbol
		if name == "" {
			name = r.Package
		}
		out = append(out, r.Kind+" "+name)
	}
	return out
}

func rowOf(t *testing.T, rep report.Report, key string) *report.HeavyRow {
	t.Helper()
	i := slices.Index(rowKeys(rep.Heavy), key)
	if i < 0 {
		t.Fatalf("no row %q in %v", key, rowKeys(rep.Heavy))
	}
	return rep.Heavy[i]
}

// With no flag, the expensive function of the project and the expensive dependency are at the top of the list, in the same
// order in two runs, with the findings and the settings that were used.
func TestModelsHeavy(t *testing.T) {
	t.Parallel()
	dir := goHeavyDir(t)
	rep := runHeavy(t, dir, "-rules", "rules.yaml", "./...")
	keys := rowKeys(rep.Heavy)
	top := keys[:min(3, len(keys))]
	for _, want := range []string{"function heavy.churn", "function example.org/dep.Churn", "package example.org/dep"} {
		if !slices.Contains(top, want) {
			t.Errorf("%q is not among the first three rows: %v", want, keys)
		}
	}
	for i := 1; i < len(rep.Heavy); i++ {
		if rep.Heavy[i].Adds > rep.Heavy[i-1].Adds {
			t.Errorf("the rows are not ordered by adds: %v before %v", rep.Heavy[i-1], rep.Heavy[i])
		}
	}
	own, dep, pkg, small := rowOf(t, rep, "function heavy.churn"), rowOf(t, rep, "function example.org/dep.Churn"), rowOf(t, rep, "package example.org/dep"), rowOf(t, rep, "function example.org/dep.Small")
	if own.Dependency || !dep.Dependency || !pkg.Dependency || own.Package != "heavy" || dep.Package != "example.org/dep" {
		t.Errorf("own %+v, dependency %+v, package %+v", own, dep, pkg)
	}
	if own.HasModel || dep.HasModel || !small.HasModel || !pkg.HasModel {
		t.Errorf("has_model: own %v, dep.Churn %v, dep.Small %v, package %v", own.HasModel, dep.HasModel, small.HasModel, pkg.HasModel)
	}
	var sum int64
	for _, r := range rep.Heavy {
		if r.Kind == "function" && r.Package == "example.org/dep" {
			sum += r.Adds
		}
	}
	if pkg.Adds != sum || sum <= dep.Adds+small.Adds {
		t.Errorf("the package has %d adds, its functions %d", pkg.Adds, sum)
	}
	// a row of a generic function covers its instances, a row for one instance no other
	for key, want := range map[string]bool{"example.org/dep.Gen[string]": true, "(*example.org/dep.B[int]).Put": true, "(*example.org/dep.B[string]).Put": false} {
		if r := rowOf(t, rep, "function "+key); r.HasModel != want {
			t.Errorf("has_model of %s: %v, want %v", key, r.HasModel, want)
		}
	}
	if own.Cut || dep.Cut || pkg.Cut {
		t.Errorf("cut without a limit reached: %+v %+v %+v", own, dep, pkg)
	}
	if rep.Summary.Coarse == nil || rep.Summary.Coarse.HeavyTotal != len(rep.Heavy) {
		t.Fatalf("summary.coarse = %+v with %d rows", rep.Summary.Coarse, len(rep.Heavy))
	}
	want := map[string]string{"k": "1", "func-timeout": "5s", "max-passes": "2", "timeout": "3m0s", "workers": "2", "stop-memory": "6GiB"}
	if got := rep.Summary.Coarse.Settings; !maps.Equal(got, want) {
		t.Errorf("settings %v, want %v", got, want)
	}
	if len(rep.Findings) != 2 || rep.Summary.AccessPathDepth == nil || rep.Summary.AccessPathDepth.Project != 1 {
		t.Errorf("findings %d, depth %+v", len(rep.Findings), rep.Summary.AccessPathDepth)
	}
	if again := runHeavy(t, dir, "-rules", "rules.yaml", "./..."); !slices.Equal(rowKeys(again.Heavy), keys) {
		t.Errorf("the second run orders the rows otherwise:\n%v\n%v", keys, rowKeys(again.Heavy))
	}
}

// A flag that was given wins over the coarse settings, and -top cuts the list only.
func TestModelsHeavyFlagsWin(t *testing.T) {
	t.Parallel()
	rep := runHeavy(t, goHeavyDir(t), "-rules", "rules.yaml", "-k", "2", "-max-passes", "12", "-top", "1", "./...")
	c := rep.Summary.Coarse
	if c.Settings["k"] != "2" || c.Settings["max-passes"] != "12" || c.Settings["workers"] != "2" || rep.Summary.AccessPathDepth.Project != 2 {
		t.Errorf("settings %v, depth %+v", c.Settings, rep.Summary.AccessPathDepth)
	}
	if len(rep.Heavy) != 1 || c.HeavyTotal <= 1 {
		t.Errorf("-top 1: %d rows of %d", len(rep.Heavy), c.HeavyTotal)
	}
}

// A dependency function that a limit stops is analysed again without its body: it stays in the list, as cut.
func TestModelsHeavyKeepsTheStoppedDependency(t *testing.T) {
	t.Parallel()
	dir := goHeavyDir(t)
	c := exec.Command(binary, "models", "heavy", "-rules", "rules.yaml", "./...")
	c.Dir = dir
	c.Env = append(os.Environ(), "RIVUS_INTERNAL_DEP_FUNC_TIMEOUT=1ns")
	out, err := c.Output()
	var ee *exec.ExitError
	if err != nil && !(errors.As(err, &ee) && ee.ExitCode() == exitIncomplete) {
		t.Fatalf("%v\n%s", err, stderrOf(err))
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Summary.Reanalysis == nil {
		t.Fatalf("the dependency was not analysed again: %+v", rep.Summary.FunctionsCut)
	}
	for _, key := range []string{"function example.org/dep.Churn", "package example.org/dep"} {
		if r := rowOf(t, rep, key); !r.Cut {
			t.Errorf("%s: %+v", key, r)
		}
	}
	if r := rowOf(t, rep, "function example.org/dep.Churn"); r.Limit != "func_timeout" {
		t.Errorf("limit %q", r.Limit)
	}
}

// The same on Dart: the expensive function of the project and the expensive dependency.
func TestModelsHeavyDart(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	var params []string
	for i := range 40 {
		params = append(params, fmt.Sprintf("String p%d", i))
	}
	fn := func(name string) string {
		return heavyRotation("String "+name+"("+strings.Join(params, ", ")+") {\n", "\tvar v%d = p%d;\n", "\twhile (v0.length < 100) {\n", 40)
	}
	// Dart statements end with a semicolon
	semi := func(s string) string {
		lines := strings.Split(s, "\n")
		for i, l := range lines {
			if strings.Contains(l, " = ") || strings.HasPrefix(l, "\treturn ") {
				lines[i] = l + ";"
			}
		}
		return strings.ReplaceAll(strings.Join(lines, "\n"), ";;", ";")
	}
	args := strings.Repeat("s, ", 39) + "s"
	root := writeFiles(t, map[string]string{
		"app/dep/pubspec.yaml": "name: dep\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n",
		"app/dep/lib/dep.dart": semi(fn("depChurn")),
		"app/pubspec.yaml":     "name: app\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\ndependencies:\n  dep:\n    path: dep\n",
		"app/lib/lib.dart": "import 'package:dep/dep.dart';\n\nString source() => 'x';\nvoid sink(Object o) {}\n\n" + semi(fn("churn")) +
			"\nvoid main() {\n  final s = source();\n  sink(churn(" + args + "));\n  sink(depChurn(" + args + "));\n}\n",
	})
	// the dependency is a directory of the project that is read as a dependency
	fx := dartPackage(t, dart, filepath.Join(root, "app"), "--dep-dir", filepath.Join(root, "app", "dep"))
	rules := modelAndRules(t, `model: test/models_heavy
language: dart
labels:
  used_as: [{name: test/sink.cmd, means: a sink of cmd}]
entries:
- function: package:app/lib.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:app/lib.dart#sink
  used_as: [{at: arg0, label: test/sink.cmd}]
`, `rules:
- rule: cmd
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.cmd}]}]
`)
	args2 := append(rules, "-ir", fx.ir)
	rep := runHeavy(t, fx.dir, args2...)
	keys := rowKeys(rep.Heavy)
	top := keys[:min(3, len(keys))]
	for _, want := range []string{"function package:app/lib.dart#churn", "function package:dep/dep.dart#depChurn", "package package:dep"} {
		if !slices.Contains(top, want) {
			t.Errorf("%q is not among the first three rows: %v", want, keys)
		}
	}
	if len(rep.Findings) != 2 {
		t.Errorf("findings %d", len(rep.Findings))
	}
	if again := runHeavy(t, fx.dir, args2...); !slices.Equal(rowKeys(again.Heavy), keys) {
		t.Errorf("the second run orders the rows otherwise:\n%v\n%v", keys, rowKeys(again.Heavy))
	}
}

// cycleDir has three cycles, on both sides of the size from which one is listed: one of 8 functions across the
// dependency example.org/walk and the project (the dependency calls back through an interface), one of 7 and one of 2.
func cycleDir(t *testing.T) string {
	t.Helper()
	walk := "package walk\n\ntype Visitor interface{ Visit(s string, n int) string }\n"
	for i := range 6 {
		walk += fmt.Sprintf("\nfunc W%d(v Visitor, s string, n int) string { return W%d(v, s, n) }\n", i, i+1)
	}
	walk += "\nfunc W6(v Visitor, s string, n int) string {\n\tif n == 0 {\n\t\treturn s\n\t}\n\treturn v.Visit(s+s, n-1)\n}\n"
	var seven string
	for i := range 7 {
		seven += fmt.Sprintf("func r%d(s string, n int) string {\n\tif n == 0 {\n\t\treturn s\n\t}\n\treturn r%d(s, n-1)\n}\n\n", i, (i+1)%7)
	}
	return writeFiles(t, map[string]string{
		"go.mod":                          "module cyc\n\ngo 1.27\n\nrequire example.org/walk v1.0.0\n",
		"vendor/modules.txt":              "# example.org/walk v1.0.0\n## explicit; go 1.27\nexample.org/walk\n",
		"vendor/example.org/walk/walk.go": walk,
		"main.go": "package main\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\n\t\"example.org/walk\"\n)\n\n" +
			"type v struct{}\n\nfunc (x v) Visit(s string, n int) string { return walk.W0(x, s, n) }\n\n" +
			"func ping(s string, n int) string {\n\tif n == 0 {\n\t\treturn s\n\t}\n\treturn pong(s, n-1)\n}\n\n" +
			"func pong(s string, n int) string { return ping(s, n) }\n\n" + seven +
			"func main() {\n\texec.Command(walk.W0(v{}, os.Getenv(\"X\"), 3)).Run()\n\texec.Command(ping(os.Getenv(\"X\"), 3)).Run()\n\texec.Command(r0(os.Getenv(\"X\"), 3)).Run()\n}\n",
		"rules.yaml": `ruleset: test/cycle@1
sources:
  - symbol: os.Getenv
    labels: [user_input]
sinks:
  - symbol: os/exec.Command
    category: command_injection
`,
	})
}

// A cycle of 8 functions across two packages is a row with both of them and its functions; cycles of 7 and of 2 functions
// are none.
func TestModelsHeavyCycle(t *testing.T) {
	t.Parallel()
	rep := runHeavy(t, cycleDir(t), "-rules", "rules.yaml", "-top", "0", "./...")
	var cycles []*report.HeavyRow
	for _, r := range rep.Heavy {
		if r.Kind == "cycle" {
			cycles = append(cycles, r)
		}
	}
	if len(cycles) != 1 {
		t.Fatalf("%d cycle rows, want 1: %v", len(cycles), rowKeys(rep.Heavy))
	}
	c := cycles[0]
	want := []taint.SCCPackage{{Package: "example.org/walk", Functions: 7}, {Package: "cyc", Functions: 1}}
	if c.Functions != 8 || !slices.Equal(c.Packages, want) || c.PackagesCount != 2 || c.Package != "example.org/walk" || c.Symbol != "" || c.Dependency {
		t.Errorf("cycle row %+v", c)
	}
	var sum int64
	for _, r := range c.Top {
		sum += r.Adds
		if r.Kind != "function" || r.Symbol == "cyc.ping" || r.Symbol == "cyc.pong" || strings.HasPrefix(r.Symbol, "cyc.r") {
			t.Errorf("top has %s %s", r.Kind, r.Symbol)
		}
	}
	if len(c.Top) != 8 || sum != c.Adds || c.Adds == 0 {
		t.Errorf("adds %d, %d functions in top with %d", c.Adds, len(c.Top), sum)
	}
	rowOf(t, rep, "function cyc.ping")
	rowOf(t, rep, "function cyc.r0")
}

// -h says the values that the command has in place of the defaults of the flags.
func TestModelsHeavyHelpSaysTheCoarseSettings(t *testing.T) {
	t.Parallel()
	for _, extra := range [][]string{{"-h"}, {"-h", "-help-all"}} {
		out, err := exec.Command(binary, append([]string{"models", "heavy"}, extra...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v\n%s", extra, err, out)
		}
		header, _, _ := strings.Cut(string(out), "\n  -")
		for _, s := range coarseSettings {
			if !strings.Contains(header+" ", " -"+s.name+" "+s.value) {
				t.Errorf("%v does not say -%s %s:\n%s", extra, s.name, s.value, header)
			}
		}
	}
}
