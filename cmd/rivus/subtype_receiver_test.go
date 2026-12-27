package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// Go says no supertypes, and `as: subtype_parameter` still finds there: on the methods of the row's type itself that take
// a value of `with_param_type`, whose other parameters come from outside.
func TestSubtypeParameterOfTheTypeItselfInGo(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"go.mod": "module demo\n\ngo 1.27\n",
		"demo.go": `package main

import "os/exec"

type Req struct{ X string }
type Svc struct{}
type Other struct{}

func (*Svc) Do(_ *Req, name string)   { _ = exec.Command(name).Run() }
func (*Svc) Without(name string)      { _ = exec.Command(name).Run() }
func (*Other) Do(_ *Req, name string) { _ = exec.Command(name).Run() }

func main() {}
`,
		"rules.yaml": `model: a/b
language: go
entries:
- type: "*demo.Svc"
  value_from: [{label: http.request, as: subtype_parameter, with_param_type: "*demo.Req"}]
`,
	})
	cmd := exec.Command(binary, "analyze", "-rules", filepath.Join(dir, "rules.yaml"), "./...")
	cmd.Dir = dir
	out, _ := cmd.Output()
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var got []string
	for _, f := range rep.Findings {
		got = append(got, f.Source.Func)
	}
	if want := []string{"(*demo.Svc).Do"}; !slices.Equal(got, want) {
		t.Errorf("findings from %q, want %q", got, want)
	}
}
