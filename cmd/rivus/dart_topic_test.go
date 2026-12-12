package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The routing of an event bus by topic, as Dart code has it (`if (e.topic == ev.topic) e.sub.handle(ev)`): testdata/dart/cases/topic.
// A case is a function with a source; its name ends in F (the flow is real: there must be a finding), C (there must be none) or X
// (there is none to be had, and rivus still reports one: a known false positive; the case is renamed C when the finding goes).
// Both without and with -numeric-taint.
//
// Which fields hold constants is a fact of the whole program, so a topic that is not a constant has a fixture of its own
// (topic_event, topic_sub, topic_source, topic_dynamic, topic_sdk): in one program it would turn every case into a flow that stays.
func TestDartTopicRouting(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	for _, name := range []string{"topic", "topic_event", "topic_sub", "topic_source", "topic_dynamic", "topic_sdk", "topic_sdk_control"} {
		t.Run(name, func(t *testing.T) { t.Parallel(); runDartTopic(t, dart, name) })
	}
}

func runDartTopic(t *testing.T, dart, name string) {
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", name))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "lib", "topic.dart"))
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
	cmd := exec.Command(words[0], append(append([]string{}, words[1:]...), "run", "bin/rivus_dart.dart", dir)...)
	cmd.Dir = extractor
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	irFile := filepath.Join(t.TempDir(), "topic.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		args := append([]string{"analyze", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml")}, flags...)
		c := exec.Command(binary, args...)
		c.Dir = dir
		out, err := c.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze %v: %v", flags, err)
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, f := range rep.Findings {
			seen[f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]] = true
		}
		cases := 0
		for _, m := range regexp.MustCompile(`(?m)^void (\w+[FCX])\(`).FindAllStringSubmatch(string(src), -1) {
			cases++
			if want := !strings.HasSuffix(m[1], "C"); seen[m[1]] != want {
				t.Errorf("%v: %s: finding = %v, want %v", flags, m[1], seen[m[1]], want)
			}
		}
		if cases < 1 || (name == "topic" && cases < 9) {
			t.Errorf("%v: only %d cases read from the fixture", flags, cases)
		}
	}
}
