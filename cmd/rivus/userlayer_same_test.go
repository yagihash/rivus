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

// The same of an `extend` of a rule: the bundled rule names Exec for what was read from a file. No bundled Go row is such
// a source, so the source is yours.
func TestUserRuleExtendThatSaysWhatIsBundled(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("go.mod", "module example.com/tmp\n\ngo 1.26\n")
	w.write("main/main.go", `package main

import (
	"database/sql"
	"os"
)

func Query(db *sql.DB) {
	b, _ := os.ReadFile("q.sql")
	db.Exec(string(b))
}

func main() {}
`)
	w.write("source.yaml", "model: test/same\nlanguage: go\nentries:\n- extend: os.ReadFile\n  add: {value_from: [{label: file.content, at: result0}]}\n")
	w.write("rule.yaml", "rules:\n- extend: sql_injection\n  add: {to_pair: {file_content: {used_as: [{function: (*database/sql.DB).Exec, at: arg0}]}}}\n")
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
	want := run("-rules", "source.yaml")
	if len(want) != 1 || !strings.HasPrefix(want[0], "Query sql_injection ") {
		t.Fatalf("the bundled rule gives %q", want)
	}
	both := []string{"-rules", "source.yaml", "-rules", "rule.yaml"}
	if got := run(both...); !slices.Equal(got, want) {
		t.Errorf("with the extend of the rule: %q, want %q", got, want)
	}
	if got := run(append(both, "-no-builtin-sources-sinks")...); len(got) != 1 || !strings.HasPrefix(got[0], "Query sql_injection ") {
		t.Errorf("with the extends, without the bundled sources and sinks: %q, want the finding", got)
	}
	if got := run("-rules", "source.yaml", "-no-builtin-sources-sinks"); len(got) != 0 {
		t.Errorf("without the extend of the rule: %q, want none", got)
	}
}

// The same where a flag takes out the rows of the function that the bundled rule names.
func TestUserRuleExtendThatSaysWhatIsBundledWhereTheRowsAreOut(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("go.mod", "module example.com/tmp\n\ngo 1.26\n\nrequire github.com/jmoiron/sqlx v1.4.0\n\nreplace github.com/jmoiron/sqlx => ./sqlx\n")
	w.write("sqlx/go.mod", "module github.com/jmoiron/sqlx\n\ngo 1.21\n")
	w.write("sqlx/sqlx.go", "package sqlx\n\ntype DB struct{}\n\nfunc (db *DB) MustExec(query string, args ...any) {}\n")
	w.write("main/main.go", `package main

import (
	"database/sql"
	"os"

	"github.com/jmoiron/sqlx"
)

func Std(db *sql.DB) {
	b, _ := os.ReadFile("q.sql")
	db.Exec(string(b))
}

func Pack(db *sqlx.DB) {
	b, _ := os.ReadFile("q.sql")
	db.MustExec(string(b))
}

func main() {}
`)
	w.write("source.yaml", "model: test/same\nlanguage: go\nentries:\n- extend: os.ReadFile\n  add: {value_from: [{label: file.content, at: result0}]}\n")
	w.write("rule.yaml", "rules:\n- extend: sql_injection\n  add: {to_pair: {file_content: {used_as: [{function: (*database/sql.DB).Exec, at: arg0}, {function: (*github.com/jmoiron/sqlx.DB).MustExec, at: arg0}]}}}\n")
	run := func(flags ...string) []string {
		t.Helper()
		var rep report.Report
		if err := json.Unmarshal(w.run(append(append([]string{"analyze", "-rules", "source.yaml"}, flags...), "./main")...), &rep); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range rep.Findings {
			got = append(got, f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]+" "+f.Category)
		}
		slices.Sort(got)
		return got
	}
	both := []string{"Pack sql_injection", "Std sql_injection"}
	for _, c := range []struct {
		flags        []string
		without, got []string // without and with the extend of the rule
	}{
		{nil, both, both},
		{[]string{"-no-builtin-rules"}, nil, both},
		{[]string{"-rules-exclude", "builtin:go/sqlx"}, []string{"Std sql_injection"}, both},
	} {
		if got := run(c.flags...); !slices.Equal(got, c.without) {
			t.Errorf("%q without the extend of the rule: %q, want %q", c.flags, got, c.without)
		}
		if got := run(append(c.flags, "-rules", "rule.yaml")...); !slices.Equal(got, c.got) {
			t.Errorf("%q with it: %q, want %q", c.flags, got, c.got)
		}
	}
}
