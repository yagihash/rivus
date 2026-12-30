package main

import (
	"encoding/json"
	"testing"
)

// summary_sink_reaches counts the ways from a parameter to a sink that the summaries hold: one for each function
// and sink that its parameter reaches. A sink added raises it; code with no sink added does not.
// The function that holds the most is named with its number; a tie goes to the smaller name.
func TestStatsCountSinkReaches(t *testing.T) {
	t.Parallel()
	const head = "package main\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"strings\"\n)\n\n"
	const tail = "func outer(s string) { run(s) }\n\nfunc main() { outer(os.Getenv(strings.ToUpper(\"a\"))) }\n"
	for _, tc := range []struct {
		name, code string
		want       int
		largest    string
		most       int
	}{
		// run and outer each hold the way to the one sink
		{"one sink", "func run(s string) { exec.Command(s).Run() }\n", 2, "reaches.outer", 1},
		{"a second sink", "func run(s string) { exec.Command(s).Run(); os.Remove(s) }\n", 4, "reaches.outer", 2},
		{"a function with no sink", "func run(s string) { exec.Command(s).Run() }\n\nfunc upper(s string) string { return strings.ToUpper(s) }\n", 2, "reaches.outer", 1},
		{"the largest is not the first name", "func run(s string) { exec.Command(s).Run() }\n\nfunc zed(a, b string) { run(a); run(b) }\n", 4, "reaches.zed", 2},
		// Counted by hand: a function holds one way for each part of its parameters and each sink, however many
		// calls or paths bring it there. run 1, outer 1, twice 1, mid 1, diamond 1, rec 1; two 2 (two parameters),
		// fields 2 (two fields), joined 2 (two parameters in one value).
		{"one way by several calls and paths", "func run(s string) { exec.Command(s).Run() }\n\n" +
			"func twice(s string) { run(s); run(s) }\n\n" +
			"func mid(s string) { run(s) }\n\n" +
			"func diamond(s string) { run(s); mid(s) }\n\n" +
			"func rec(s string, n int) {\n\tif n > 0 {\n\t\trun(s)\n\t\trec(s, n-1)\n\t}\n}\n\n" +
			"func two(a, b string) { run(a); run(b) }\n\n" +
			"type pair struct{ a, b string }\n\n" +
			"func fields(p pair) { run(p.a); run(p.b) }\n\n" +
			"func joined(a, b string) { run(a + b) }\n", 12, "reaches.fields", 2},
	} {
		dir := writeFiles(t, map[string]string{"go.mod": "module reaches\n\ngo 1.27\n", "a.go": head + tc.code + tail})
		for _, workers := range []string{"1", "4"} {
			var rep struct {
				Stats struct {
					SinkReaches int    `json:"summary_sink_reaches"`
					Largest     string `json:"largest_sink_summary"`
					Most        int    `json:"largest_summary_sink_reaches"`
				} `json:"stats"`
			}
			if err := json.Unmarshal(analyzeWith(t, dir, "", "-workers", workers, "./..."), &rep); err != nil {
				t.Fatal(err)
			}
			if got := rep.Stats.SinkReaches; got != tc.want {
				t.Errorf("%s, -workers %s: summary_sink_reaches = %d, want %d", tc.name, workers, got, tc.want)
			}
			if st := rep.Stats; st.Largest != tc.largest || st.Most != tc.most {
				t.Errorf("%s, -workers %s: largest sink summary = %q with %d, want %q with %d", tc.name, workers, st.Largest, st.Most, tc.largest, tc.most)
			}
		}
	}
}
