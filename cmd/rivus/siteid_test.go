package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The program of the report that found these: one function with two calls of the same sink, each with its own argument.
const sidMain = `package main

import "net/http"

func fetch(r *http.Request) {
	c := &http.Client{}
	if res, err := c.Get(r.URL.Query().Get("a")); err == nil {
		res.Body.Close()
	}
	res, err := c.Get(r.URL.Query().Get("b"))
	if err == nil {
		res.Body.Close()
	}
}

func main() { http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fetch(r) }) }
`

const sidSink = "(*net/http.Client).Get"

func newSidWorkspace(t *testing.T) *workspace {
	w := &workspace{t: t, dir: t.TempDir()}
	w.write("go.mod", "module example.com/sid\n\ngo 1.22\n")
	w.write("main.go", sidMain)
	return w
}

func (w *workspace) sidAnalyze() report.Report {
	w.t.Helper()
	var rep report.Report
	if err := json.Unmarshal(w.run("analyze", "-lang", "go", "-sites", "./..."), &rep); err != nil {
		w.t.Fatal(err)
	}
	return rep
}

// sinkIDs are the IDs of the sink sites of the Get calls, by the line of the call.
func sidSinkIDs(rep report.Report) map[int]string {
	out := map[int]string{}
	for _, s := range rep.Sites {
		if s.Role == "sink" && s.Symbol == sidSink {
			out[s.Position.Line] = s.ID
		}
	}
	return out
}

func TestSiteIDsAreTheSameInEveryCommandAndTheQueryAddsNoSite(t *testing.T) {
	t.Parallel()
	w := newSidWorkspace(t)
	rep := w.sidAnalyze()
	ids := sidSinkIDs(rep)
	if len(ids) != 2 || ids[7] == ids[10] {
		t.Fatalf("two calls, two sites: %v", ids)
	}
	if len(rep.Findings) != 2 {
		t.Fatalf("findings: %d", len(rep.Findings))
	}

	var q report.QueryResult
	if err := json.Unmarshal(w.run("query", "-lang", "go", "-sink", sidSink, "./..."), &q); err != nil {
		t.Fatal(err)
	}
	if len(q.Matched) != 2 || len(q.Findings) != 2 {
		t.Fatalf("matched %d, findings %d: the query made a site of its own for a call that has one", len(q.Matched), len(q.Findings))
	}
	for _, m := range q.Matched {
		if ids[m.Position.Line] != m.ID {
			t.Errorf("line %d: the query says %s, analyze says %s", m.Position.Line, m.ID, ids[m.Position.Line])
		}
	}
	if len(q.Notes) == 0 || !strings.Contains(strings.Join(q.Notes, " "), "ssrf") {
		t.Errorf("the answer says which rule it used: %v", q.Notes)
	}
	for _, id := range ids {
		var one report.QueryResult
		if err := json.Unmarshal(w.run("query", "-lang", "go", "-site", id, "./..."), &one); err != nil {
			t.Fatal(err)
		}
		if len(one.Matched) != 1 || one.Matched[0].ID != id {
			t.Errorf("query -site %s: %+v", id, one.Matched)
		}
	}
}

// editing the program and asking where the calls went
func (w *workspace) sidResolve(edited string) map[string]*report.Resolution {
	w.t.Helper()
	rep := w.sidAnalyze()
	path := filepath.Join(w.dir, "bm.json")
	data, _ := json.Marshal(rep) // the output of analyze, as it is
	if err := os.WriteFile(path, data, 0o644); err != nil {
		w.t.Fatal(err)
	}
	w.write("main.go", edited)
	return w.sidResolveWith(path)
}

func (w *workspace) sidResolveWith(path string) map[string]*report.Resolution {
	var res report.ResolveResult
	if err := json.Unmarshal(w.runAllowing(true, "resolve", "-lang", "go", "-bookmarks", path, "./..."), &res); err != nil {
		w.t.Fatal(err)
	}
	out := map[string]*report.Resolution{}
	for _, r := range res.Results {
		out[r.Bookmark] = r
	}
	return out
}

func sidFinding(rep report.Report, line int) string {
	for _, f := range rep.Findings {
		if f.Sink.Position.Line == line {
			return f.ID
		}
	}
	return ""
}

func TestResolveAFirstCallThatWasRemovedIsNotGivenTheOtherCall(t *testing.T) {
	t.Parallel()
	w := newSidWorkspace(t)
	rep := w.sidAnalyze()
	fa, fb := sidFinding(rep, 7), sidFinding(rep, 10)
	// e5: the first if block is removed
	edited := strings.Replace(sidMain, `	if res, err := c.Get(r.URL.Query().Get("a")); err == nil {
		res.Body.Close()
	}
`, "", 1)
	got := w.sidResolve(edited)
	if r := got[fa]; r.Status != report.StatusUnresolved || r.Reason != report.ReasonNotFound {
		t.Errorf("the removed call: %+v", r)
	}
	if r := got[fb]; r.Status != report.StatusUnchanged || r.Flow.Status != report.FlowPresent {
		t.Errorf("the call that is left: %+v", r)
	}
}

func TestResolveLinesAddedAndCallsSwappedAndAnArgumentChanged(t *testing.T) {
	t.Parallel()
	w := newSidWorkspace(t)
	rep := w.sidAnalyze()
	fa, fb := sidFinding(rep, 7), sidFinding(rep, 10)
	ids := sidSinkIDs(rep)

	// e1: lines above: both are the same calls, at other lines
	got := w.sidResolve(strings.Replace(sidMain, "import \"net/http\"\n", "import \"net/http\"\n\nvar _ = 1\nvar _ = 2\n", 1))
	for _, f := range []string{fa, fb} {
		if got[f].Status != report.StatusUnchanged || got[f].Flow.Status != report.FlowPresent {
			t.Errorf("e1 %s: %+v", f, got[f])
		}
	}
	if got[fa].Sink.Current.Position.Line != 10 {
		t.Errorf("e1: the position is the new one: %+v", got[fa].Sink.Current)
	}

	// e4: the argument of the second call only
	w.write("main.go", sidMain)
	got = w.sidResolve(strings.Replace(sidMain, `Get("b")`, `Get("c")`, 1))
	if got[fa].Status != report.StatusUnchanged || got[fb].Status != report.StatusChanged {
		t.Errorf("e4: the call that was not edited is unchanged, the edited one changed: %s %s", got[fa].Status, got[fb].Status)
	}
	if got[fb].Sink.Current.ID == "" || got[fb].Sink.Current.Position.Line != 10 || got[fa].Sink.Current.ID != ids[7] {
		t.Errorf("e4: %+v %+v", got[fb].Sink, got[fa].Sink)
	}

	// e3: the function is renamed: it is another function, and the answer says it is not found
	w.write("main.go", sidMain)
	got = w.sidResolve(strings.NewReplacer("fetch(", "fetchURL(").Replace(sidMain))
	for _, f := range []string{fa, fb} {
		if got[f].Status != report.StatusUnresolved || got[f].Reason != report.ReasonNotFound {
			t.Errorf("e3 %s: %+v", f, got[f])
		}
	}

	// e2: the two calls swapped, and e6: a call added before
	w.write("main.go", sidMain)
	swapped := strings.NewReplacer(`Get("a")`, `Get("TMP")`, `Get("b")`, `Get("a")`).Replace(sidMain)
	swapped = strings.Replace(swapped, `Get("TMP")`, `Get("b")`, 1)
	got = w.sidResolve(swapped)
	if got[fa].Sink.Current.Position.Line != 10 || got[fb].Sink.Current.Position.Line != 7 {
		t.Errorf("e2: %+v %+v", got[fa].Sink.Current, got[fb].Sink.Current)
	}
	w.write("main.go", sidMain)
	got = w.sidResolve(strings.Replace(sidMain, "\tc := &http.Client{}\n", "\tc := &http.Client{}\n\tc.Get(\"z\")\n", 1))
	if got[fa].Sink.Current.Position.Line != 8 || got[fb].Sink.Current.Position.Line != 11 {
		t.Errorf("e6: %+v %+v", got[fa].Sink.Current, got[fb].Sink.Current)
	}
}
