package main

import (
	"encoding/json"
	"testing"
)

// summary_sink_reaches counts the ways from a parameter to a sink that the summaries hold: one for each function
// and sink that its parameter reaches. A sink added raises it; code with no sink added does not.
func TestStatsCountSinkReaches(t *testing.T) {
	t.Parallel()
	const head = "package main\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"strings\"\n)\n\n"
	const tail = "func outer(s string) { run(s) }\n\nfunc main() { outer(os.Getenv(strings.ToUpper(\"a\"))) }\n"
	for _, tc := range []struct {
		name, code string
		want       int
	}{
		// run and outer each hold the way to the one sink
		{"one sink", "func run(s string) { exec.Command(s).Run() }\n", 2},
		{"a second sink", "func run(s string) { exec.Command(s).Run(); os.Remove(s) }\n", 4},
		{"a function with no sink", "func run(s string) { exec.Command(s).Run() }\n\nfunc upper(s string) string { return strings.ToUpper(s) }\n", 2},
	} {
		dir := writeFiles(t, map[string]string{"go.mod": "module reaches\n\ngo 1.27\n", "a.go": head + tc.code + tail})
		for _, workers := range []string{"1", "4"} {
			var rep struct {
				Stats struct {
					SinkReaches int `json:"summary_sink_reaches"`
				} `json:"stats"`
			}
			if err := json.Unmarshal(analyzeWith(t, dir, "", "-workers", workers, "./..."), &rep); err != nil {
				t.Fatal(err)
			}
			if got := rep.Stats.SinkReaches; got != tc.want {
				t.Errorf("%s, -workers %s: summary_sink_reaches = %d, want %d", tc.name, workers, got, tc.want)
			}
		}
	}
}
