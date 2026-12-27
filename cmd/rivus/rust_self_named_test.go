package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A function of Rust that a rule names counts `self` as arg0, with or without a row of a model file, as a use of a
// model file does: the same cases reach the sink however the call is made.
func TestRustSelfFirstFunctionNamedByARule(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-self-named"))
	if err != nil {
		t.Fatal(err)
	}
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(t.TempDir(), "self.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}

	functions := []string{"rust_self_named::Run::run", "rust_self_named::T::call", "rust_self_named::plain"}
	calls := []string{"method_direct", "method_generic", "method_dyn", "type_direct", "plain_direct"}
	for _, position := range []struct {
		at       string
		operands []string // the tainted operands that the position takes
	}{
		{"arg0", []string{"f", "g"}},
		{"arg1", []string{"q"}},
		{"arg0.f", []string{"f"}},
	} {
		var want []string
		for _, c := range calls {
			for _, o := range position.operands {
				want = append(want, c+"_"+o)
			}
		}
		slices.Sort(want)
		// who says the use: a rule that names the function, alone or beside a row of a model file, or the model file
		for _, by := range []string{"rule", "rule beside a row", "model"} {
			t.Run(position.at+"/"+by, func(t *testing.T) {
				t.Parallel()
				model := "model: test/self-named\nlanguage: rust\nentries:\n" +
					"  - function: rust_self_named::source\n    value_from:\n      - {at: result, label: http.request}\n"
				var uses []string
				for _, f := range functions {
					switch by {
					case "rule":
						uses = append(uses, "{function: "+f+", at: "+position.at+"}")
					case "rule beside a row":
						uses = append(uses, "{function: "+f+", at: "+position.at+"}")
						model += "  - function: " + f + "\n    moves: none\n"
					case "model":
						model += "  - function: " + f + "\n    used_as:\n      - {at: " + position.at + ", label: acme/sink.test}\n"
					}
				}
				if by == "model" {
					uses = []string{"{label: acme/sink.test}"}
					model += "labels:\n  used_as:\n    - {name: acme/sink.test, means: a sink of test}\n"
				}
				rules := "rules:\n  - rule: test\n    pairs:\n      - pair: input\n        value_from:\n          - {label: \"*\"}\n" +
					"        used_as:\n          - " + strings.Join(uses, "\n          - ") + "\n"
				files := t.TempDir()
				for name, data := range map[string]string{"model.yaml": model, "test.rules.yaml": rules} {
					if err := os.WriteFile(filepath.Join(files, name), []byte(data), 0o644); err != nil {
						t.Fatal(err)
					}
				}

				cmd := exec.Command(binary, append([]string{"analyze"}, heavyLimits("-no-builtin-rules", "-ir", irFile,
					"-rules", filepath.Join(files, "model.yaml"), "-rules", filepath.Join(files, "test.rules.yaml"))...)...)
				cmd.Stdin = noInput()
				out, err := cmd.Output()
				if err = notFailedIf(err, false); err != nil {
					t.Fatalf("analyze: %v", err)
				}
				var rep report.Report
				if err := json.Unmarshal(out, &rep); err != nil {
					t.Fatal(err)
				}
				var got []string
				for _, f := range rep.Findings {
					got = append(got, f.Source.Func[strings.LastIndex(f.Source.Func, "::")+2:])
				}
				slices.Sort(got)
				got = slices.Compact(got)
				if !slices.Equal(got, want) {
					t.Errorf("cases that reach the sink:\n got %v\nwant %v", got, want)
				}
			})
		}
	}
}
