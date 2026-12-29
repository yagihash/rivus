package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/report"
)

// A module under the directory that ./... does not reach is named in the result (all of them) and in one line on stderr
// (the number and the first ones); the run stays complete and ends with 0.
func TestModulesNotIncludedAreTold(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	files := map[string]string{"go.mod": "module mm\n\ngo 1.24\n", "main.go": "package main\n\nfunc main() {}\n"}
	for _, m := range []string{"m1", "m2", "m3", "m4", "m5"} {
		files[m+"/go.mod"] = "module mm/" + m + "\n\ngo 1.24\n"
	}
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	cmd := exec.Command(binary, "analyze", "-C", dir, "./...")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = noInput(), &out, &errOut
	cmd.Env = append(os.Environ(), "GOWORK=")
	if err := cmd.Run(); err != nil {
		t.Fatalf("%v\n%s", err, errOut.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Summary.Incomplete || rep.Summary.Unread == nil {
		t.Fatalf("incomplete %v, unread %+v", rep.Summary.Incomplete, rep.Summary.Unread)
	}
	var want []ir.ModuleNotIncluded
	for _, m := range []string{"m1", "m2", "m3", "m4", "m5"} {
		want = append(want, ir.ModuleNotIncluded{Dir: m, Module: "mm/" + m})
	}
	if got := rep.Summary.Unread.ModulesNotIncluded; !reflect.DeepEqual(got, want) {
		t.Errorf("modules_not_included = %+v, want %+v", got, want)
	}
	line := "rivus: 5 Go module(s) under the directory are not included in the analysis: m1, m2, m3, and 2 more; add them to a go.work"
	if !strings.Contains(errOut.String(), line) {
		t.Errorf("stderr = %q, want %q", errOut.String(), line)
	}
}
