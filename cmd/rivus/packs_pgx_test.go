package main

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"
)

// The fixed case of the pack of pgx (internal/packs/models/go-pgx.yaml), for v4 and v5. The library is a stub in
// vendor/, so it is a dependency (a replace with a directory would make it the project's own) and nothing is fetched. Its SanitizeSQL writes the arguments into the text as they are:
// read by its body an argument comes out, so only the row keeps it out.

const pgxSanitizeStub = `package sanitize

import "fmt"

func SanitizeSQL(sql string, args ...any) (string, error) { return sql + fmt.Sprint(args...), nil }
`

func pgxFiles(major string) map[string]string {
	mod := "github.com/jackc/pgx/" + major
	vendor := "app/vendor/" + mod
	return map[string]string{
		vendor + "/internal/sanitize/sanitize.go": pgxSanitizeStub,
		vendor + "/conn.go": "package pgx\n\nimport \"" + mod + "/internal/sanitize\"\n\n" +
			"func Render(sql string, args ...any) string {\n\ts, _ := sanitize.SanitizeSQL(sql, args...)\n\treturn s\n}\n",
		"app/go.mod":             "module example.com/app\n\ngo 1.26\n\nrequire " + mod + " " + major + ".99.0\n",
		"app/vendor/modules.txt": "# " + mod + " " + major + ".99.0\n## explicit; go 1.26\n" + mod + "\n" + mod + "/internal/sanitize\n",
		"app/main.go": `package main

import (
	"database/sql"
	"net/http"

	"` + mod + `"
)

var db *sql.DB

func argument(w http.ResponseWriter, r *http.Request) {
	db.Query(pgx.Render("select $1", r.FormValue("q")))
}

func statement(w http.ResponseWriter, r *http.Request) {
	db.Query(pgx.Render("select "+r.FormValue("q"), 1))
}

func main() {
	http.HandleFunc("/a", argument)
	http.HandleFunc("/s", statement)
	_ = http.ListenAndServe(":0", nil)
}
`,
	}
}

func TestPgxPackKeepsArgumentsOutOfTheStatement(t *testing.T) {
	t.Parallel()
	for _, major := range []string{"v4", "v5"} {
		t.Run(major, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeTree(t, dir, pgxFiles(major))
			sinks := func(flags ...string) []string {
				out := runIn(t, binary, dir+"/app", nil, append(append([]string{"analyze", "-workers", "2", "-detail", "summary"}, flags...), "./...")...)
				var res struct {
					Findings []struct {
						Sink struct {
							Position struct{ Line int } `json:"position"`
						} `json:"sink"`
					} `json:"findings"`
				}
				if err := json.Unmarshal(out, &res); err != nil {
					t.Fatal(err)
				}
				var lines []string
				for _, f := range res.Findings {
					lines = append(lines, strconv.Itoa(f.Sink.Position.Line))
				}
				slices.Sort(lines)
				return lines
			}
			if got, want := sinks(), []string{"17"}; !slices.Equal(got, want) {
				t.Errorf("with the pack: sinks at lines %v, want %v (the statement only)", got, want)
			}
			if got, want := sinks("-rules-exclude", "builtin:go/pgx"), []string{"13", "17"}; !slices.Equal(got, want) {
				t.Errorf("without the pack: sinks at lines %v, want %v", got, want)
			}
		})
	}
}
