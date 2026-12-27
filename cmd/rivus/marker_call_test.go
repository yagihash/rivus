package main

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A marker row says that the generated code is missing when the code of the project calls its marker_call and no
// interface has the marked method: once on stderr and once in the uncertainties of the result, by analyze, which converts
// the program before it asks.
func TestAnalyzeMarkerCallNote(t *testing.T) {
	t.Parallel()
	const (
		user, shipped = `"UserMarker*"`, `"mustEmbedUnimplemented*"`
		missing       = "the code generated from the service definitions"
		userRow       = "model: test/marker\nlanguage: go\nentries:\n- marker: \"UserMarker*\"\n" +
			"  value_from: [{label: http.request, as: parameter, marker_call: example.com/dep.Serve}]\n"
		grpc    = "google.golang.org/grpc"
		noCall  = "package main\n\nimport _ \"example.com/dep\"\n\nfunc main() {}\n"
		calls   = "package main\n\nimport \"example.com/dep\"\n\nfunc main() { dep.Serve() }\n"
		inDep   = "package main\n\nimport \"example.com/dep\"\n\nfunc main() { dep.Start() }\n"
		server  = "package main\n\nimport \"google.golang.org/grpc\"\n\nfunc main() { grpc.NewServer() }\n"
		noSrv   = "package main\n\nimport _ \"google.golang.org/grpc\"\n\nfunc main() {}\n"
		depSrv  = "package main\n\nimport \"example.com/dep\"\n\nfunc main() { dep.GRPC() }\n"
		service = "\ntype Msg struct{}\n\ntype Svc interface {\n\t%s\n\tCall(m *Msg)\n}\n"
	)
	marked := func(src, method string) string { return src + strings.Replace(service, "%s", method, 1) }
	for _, c := range []struct {
		name, main, marker string
		want               bool
	}{
		{"user row, called", calls, user, true},
		{"user row, called by defer", strings.Replace(calls, "dep.Serve()", "defer dep.Serve()", 1), user, true},
		{"user row, called in a closure", strings.Replace(calls, "dep.Serve()", "func() { dep.Serve() }()", 1), user, true},
		{"user row, not called", noCall, user, false},
		{"user row, called with the marker", marked(calls, "UserMarkerSvc()"), user, false},
		{"user row, called in a dependency only", inDep, user, false},
		{"shipped row, called", server, shipped, true},
		{"shipped row, not called", noSrv, shipped, false},
		{"shipped row, called with the marker", marked(server, "mustEmbedUnimplementedSvc()"), shipped, false},
		{"shipped row, called in a dependency only", depSrv, shipped, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeTree(t, dir, map[string]string{
				"go.mod": "module example.com/app\n\ngo 1.27\n\nrequire (\n\texample.com/dep v1.0.0\n\t" + grpc + " v1.75.0\n)\n",
				"vendor/modules.txt": "# example.com/dep v1.0.0\n## explicit; go 1.27\nexample.com/dep\n" +
					"# " + grpc + " v1.75.0\n## explicit; go 1.27\n" + grpc + "\n",
				"vendor/example.com/dep/dep.go": "package dep\n\nimport \"" + grpc + "\"\n\nfunc Serve() {}\n\n" +
					"func Start() { Serve() }\n\nfunc GRPC() { grpc.NewServer() }\n",
				"vendor/" + grpc + "/grpc.go": "package grpc\n\ntype Server struct{}\n\nfunc NewServer() *Server { return &Server{} }\n",
				"main.go":                     c.main,
				"m.yaml":                      userRow,
			})
			cmd := exec.Command(binary, "analyze", "-no-project-rules", "-rules", "m.yaml", "./...")
			cmd.Dir = dir
			var stderr strings.Builder
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("%v\n%s\n%s", err, out, stderr.String())
			}
			var rep report.Report
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatalf("%v\n%s", err, stderr.String())
			}
			var uncertain []string
			for _, u := range rep.Uncertainties {
				if strings.HasPrefix(u.Detail, "generated_code_missing:") && u.Symbol == c.marker[1:len(c.marker)-1] {
					uncertain = append(uncertain, string(u.Kind)+" "+u.Detail)
				}
			}
			var said, named []string
			for _, l := range strings.Split(stderr.String(), "\n") {
				if strings.Contains(l, c.marker[1:len(c.marker)-1]) {
					named = append(named, l)
					if strings.Contains(l, missing) {
						said = append(said, l)
					}
				}
			}
			want := 0
			if c.want {
				want = 1
			}
			if len(said) != want {
				t.Errorf("%d line(s) say that the generated code is missing for %s, want %d:\n%s", len(said), c.marker, want, stderr.String())
			}
			if len(uncertain) != want || want == 1 && !strings.HasPrefix(uncertain[0], "missing_source ") {
				t.Errorf("generated_code_missing uncertainties of %s = %q, want %d", c.marker, uncertain, want)
			}
			// the user's row is not told of a second time, as a row that found nothing
			if c.want && len(named) != 1 {
				t.Errorf("stderr names %s in %d lines, want 1:\n%s", c.marker, len(named), stderr.String())
			}
		})
	}
}
