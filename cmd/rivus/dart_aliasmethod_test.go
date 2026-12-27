package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A model whose alias flow names an argument of a method counts it as every other flow does, the receiver not being an
// argument (testdata/dart/cases/aliasmethod: a function whose name ends in F has a flow, one that ends in C has none).
func TestDartAliasOfMethodArgument(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "aliasmethod"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	// the package has no dependency: pub resolves it without the network
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
	}
	cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err = notFailedIf(err, false); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range rep.Findings {
		seen[f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]] = true
	}
	for _, n := range []string{"methodArg0F", "methodArg1F", "functionF", "receiverF", "staticF", "interfaceF", "valueCellsF"} {
		if !seen[n] {
			t.Errorf("%s: no finding: the case has a flow", n)
		}
	}
	for _, n := range []string{"methodArg0ReceiverC", "methodArg1OtherC", "interfaceReceiverC", "tearOffReceiverC"} {
		if seen[n] {
			t.Errorf("%s: a finding where nothing flows", n)
		}
	}
}
