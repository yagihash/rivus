package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// An `extend` that says what the bundled row says changes no finding and no id, and with -no-builtin-sources-sinks what
// it says stays, as when rows of your own say it.
func TestUserExtendThatSaysWhatIsBundled(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("go.mod", "module example.com/tmp\n\ngo 1.26\n\nrequire google.golang.org/grpc v1.75.0\n\nreplace google.golang.org/grpc => ./grpc\n")
	w.write("grpc/go.mod", "module google.golang.org/grpc\n\ngo 1.21\n")
	w.write("grpc/metadata/metadata.go", "package metadata\n\nimport \"context\"\n\nfunc FromIncomingContext(ctx context.Context) (map[string][]string, bool) { return nil, false }\n")
	w.write("main/main.go", `package main

import (
	"context"
	"database/sql"

	"google.golang.org/grpc/metadata"
)

func Query(ctx context.Context, db *sql.DB) {
	md, _ := metadata.FromIncomingContext(ctx)
	db.Exec(md["q"][0])
}

func main() {}
`)
	const head = "model: test/same\nlanguage: go\nentries:\n"
	w.write("sink.yaml", head+"- extend: (*database/sql.DB).Exec\n  add: {used_as: [{label: sql.statement, at: arg0}]}\n")
	w.write("source.yaml", head+"- extend: google.golang.org/grpc/metadata.FromIncomingContext\n  add: {value_from: [{label: http.request, at: result}]}\n")
	w.write("own.yaml", head+"- function: (*database/sql.DB).Exec\n  moves: none\n  used_as: [{label: sql.statement, at: arg0}]\n"+
		"- function: google.golang.org/grpc/metadata.FromIncomingContext\n  value_from: [{label: http.request, at: result}]\n")
	run := func(flags ...string) []string {
		t.Helper()
		var rep report.Report
		if err := json.Unmarshal(w.run(append(append([]string{"analyze"}, flags...), "./main")...), &rep); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range rep.Findings {
			got = append(got, f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]+" "+f.Category+" "+f.ID)
		}
		return got
	}
	want := run()
	if len(want) != 1 || !strings.HasPrefix(want[0], "Query sql_injection ") {
		t.Fatalf("the bundled rows give %q", want)
	}
	both := []string{"-rules", "sink.yaml", "-rules", "source.yaml"}
	if got := run(both...); !slices.Equal(got, want) {
		t.Errorf("with the extends: %q, want %q", got, want)
	}
	// (the id of a finding is not the same with the flag, whatever rows of yours give it)
	own := run("-rules", "own.yaml", "-no-builtin-sources-sinks")
	if len(own) != 1 {
		t.Fatalf("your own rows give %q", own)
	}
	if got := run(append(both, "-no-builtin-sources-sinks")...); !slices.Equal(got, own) {
		t.Errorf("with the extends, without the bundled sources and sinks: %q, want %q", got, own)
	}
	for _, one := range []string{"sink.yaml", "source.yaml"} {
		if got := run("-rules", one, "-no-builtin-sources-sinks"); len(got) != 0 {
			t.Errorf("with %s alone: %q, want none", one, got)
		}
	}
}
