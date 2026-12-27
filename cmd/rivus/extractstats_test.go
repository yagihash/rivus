package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/extractstats"
	"github.com/yagihash/rivus/internal/ir"
)

func extractOf(t *testing.T, out []byte) []extractstats.Language {
	t.Helper()
	var rep struct {
		Stats struct {
			Extract []extractstats.Language `json:"extract"`
		} `json:"stats"`
	}
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	return rep.Stats.Extract
}

func TestStatsSayWhatTheExtractionOfGoCost(t *testing.T) {
	t.Parallel()
	dir := genTarget(t)
	cmd := exec.Command(binary, "analyze", "-workers", "1", "-v", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
	cmd.Stdin = noInput()
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, stderr.String())
	}
	ex := extractOf(t, out)
	if len(ex) != 1 || ex[0].Language != "go" {
		t.Fatalf("stats.extract = %+v", ex)
	}
	l := ex[0]
	if _, ok := l.StageMilli["load"]; !ok || len(l.StageMilli) != 2 {
		t.Errorf("stage_ms = %v", l.StageMilli)
	}
	if l.Packages == 0 || l.Files == 0 || l.Functions == 0 || len(l.TopPackages) == 0 {
		t.Errorf("no counts: %+v", l)
	}
	if !strings.Contains(stderr.String(), "rivus: extract: go: load ") {
		t.Errorf("-v does not say it:\n%s", stderr.String())
	}
}

// What an extractor that is a process says on its standard error comes into stats, one that says nothing has no entry.
func TestStatsSayWhatAnExtractorProcessSaid(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	if err := ir.Write(&buf, &ir.Program{}); err != nil {
		t.Fatal(err)
	}
	stream := filepath.Join(t.TempDir(), "stream.jsonl")
	if err := os.WriteFile(stream, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	line := extractstats.Prefix + `{"stage_ms":{"merge":3},"packages":[{"package":"app","files":2,"functions":4,"ir_bytes":500}]}`
	for _, c := range []struct {
		name, say string
		want      int
	}{{"says", "echo '" + line + "' >&2\n", 1}, {"silent", "", 0}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			script := filepath.Join(t.TempDir(), "extractor.sh")
			if err := os.WriteFile(script, []byte("#!/bin/sh\n"+c.say+"cat "+stream+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			project := t.TempDir()
			if err := os.WriteFile(filepath.Join(project, "Cargo.toml"), []byte("[package]\nname = \"app\"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Join(project, "src"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(project, "src", "main.rs"), []byte("fn main() {}\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binary, "analyze", "-lang", "rust", "-rust-extractor", script, "-unsafe-host-exec", ".")
			cmd.Stdin = noInput()
			cmd.Dir = project
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("%v: %s", err, stderr.String())
			}
			ex := extractOf(t, out)
			if len(ex) != c.want {
				t.Fatalf("stats.extract = %+v", ex)
			}
			if c.want == 1 && (ex[0].Language != "rust" || ex[0].Functions != 4 || ex[0].TopPackages[0].IRBytes != 500) {
				t.Errorf("%+v", ex[0])
			}
			if strings.Contains(stderr.String(), extractstats.Prefix) {
				t.Errorf("the line of the extractor is printed as it is:\n%s", stderr.String())
			}
		})
	}
}
