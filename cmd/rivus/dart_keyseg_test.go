package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The key of a Dart map lookup that is a copy of a constant reads the cell of that constant only (`final want = 'b'; m[want]`
// does not see a source stored under 'a'); a variable that two constants reach (`var k = 'a'; if (c) k = 'b'; m[k]`) and a key
// that is a parameter stay any key, so that a source under either key reaches the read.
func TestDartConstantKeyCopyAndAnyKey(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	write := func(name, text string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pubspec.yaml", "name: kc\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n")
	write(".dart_tool/package_config.json", `{"configVersion":2,"packages":[{"name":"kc","rootUri":"../","packageUri":"lib/","languageVersion":"3.10"}],"generator":"pub","generatorVersion":"3.13.7"}`)
	write("rules.yaml", `ruleset: t/kc@1
sources:
  - symbol: package:kc/lib.dart#source
    labels: [user_input]
sinks:
  - symbol: package:kc/lib.dart#sink
    args: [0]
    category: cmd
`)
	write("lib/lib.dart", `String source() => 'x';
void sink(Object o) {}
void constCopyReadsA(bool c) { final m = <String, String>{}; m['a'] = source(); m['b'] = 'ok'; final want = 'b'; sink(m[want]!); }
void constCopyReadsB(bool c) { final m = <String, String>{}; m['b'] = source(); m['a'] = 'ok'; final want = 'b'; sink(m[want]!); }
void reassignedA(bool c) { final m = <String, String>{}; m['a'] = source(); m['b'] = 'ok'; var k = 'a'; if (c) k = 'b'; sink(m[k]!); }
void reassignedB(bool c) { final m = <String, String>{}; m['b'] = source(); m['a'] = 'ok'; var k = 'a'; if (c) k = 'b'; sink(m[k]!); }
void paramA(String k) { final m = <String, String>{}; m['a'] = source(); m['b'] = 'ok'; sink(m[k]!); }
void paramB(String k) { final m = <String, String>{}; m['b'] = source(); m['a'] = 'ok'; sink(m[k]!); }
`)
	cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", "./...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var r struct {
		Findings []struct {
			Source struct{ Func string } `json:"source"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range r.Findings {
		got = append(got, f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:])
	}
	sort.Strings(got)
	want := []string{"constCopyReadsB", "paramA", "paramB", "reassignedA", "reassignedB"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("functions with a finding = %v, want %v", got, want)
	}
}
