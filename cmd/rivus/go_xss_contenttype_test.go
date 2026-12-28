package main

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sites"
)

// A write to a response whose Content-Type was set to a constant that a browser does not run as HTML (`not_when` of
// go-net-http.yaml), on every path before it and with nothing in the way, is not an xss sink; the bytes of json.Marshal are
// an xss sink with a context_dependent_sanitizer note (they escape < > & only); everything else is a sink as before (testdata/go/cases/xsscontenttype). A function whose name ends in Q has an
// xss finding at its write, one whose name ends in CSS a css_injection finding and no xss (the type is text/css), any other
// none of the two.
func TestGoXSSContentType(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile("../../testdata/go/cases/xsscontenttype/app.go")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{}
	for _, m := range regexp.MustCompile(`(?m)^func (\w+)\(w (?:http\.ResponseWriter|io\.Writer)`).FindAllStringSubmatch(string(src), -1) {
		switch {
		case strings.HasSuffix(m[1], "CSS"):
			want[m[1]] = []string{"css_injection"}
		case strings.HasSuffix(m[1], "Q") && m[1] != "marshalExecQ":
			want[m[1]] = []string{"xss"}
		default:
			want[m[1]] = nil
		}
	}
	if len(want) < 50 {
		t.Fatalf("read %d functions of the fixture", len(want))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		var rep report.Report
		rivusJSON(t, &rep, append(append([]string{"analyze"}, flags...), "./cases/xsscontenttype")...)
		got := map[string][]string{}
		noted := map[string]bool{}
		other := map[string]bool{}
		for _, f := range rep.Findings {
			name := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
			if f.Category == "xss" || f.Category == "css_injection" {
				for _, c := range f.Categories {
					if !slices.Contains(got[name], c) {
						got[name] = append(got[name], c)
					}
				}
				if len(f.Categories) == 0 && !slices.Contains(got[name], f.Category) {
					got[name] = append(got[name], f.Category)
				}
				for _, u := range f.Uncertainties {
					if u.Kind == "context_dependent_sanitizer" {
						noted[name] = true
					}
				}
			} else {
				other[name] = true
			}
		}
		for name, q := range want {
			if !slices.Equal(got[name], q) {
				t.Errorf("%v: %s: categories of the response findings = %v, want %v", flags, name, got[name], q)
			}
		}
		// every write that the header takes off a rule is counted, once: off xss (text/css among them), and off css_injection
		// where the type is safe and not text/css; the sinks that stay are not
		n := map[string]int{}
		for _, c := range rep.Summary.SinksSuppressedByCondition {
			if c.Lang != "go" || c.Reason != "header_set" {
				t.Errorf("%v: unexpected row of sinks_suppressed_by_condition: %+v", flags, c)
			}
			n[c.Category] += c.Count
		}
		if want := map[string]int{"xss": 55, "css_injection": 44}; !maps.Equal(n, want) {
			t.Errorf("%v: sinks counted as taken away by the header = %v, want %v", flags, n, want)
		}
		for name := range got {
			if strings.HasPrefix(name, "marshal") && name != "marshalExecQ" && !noted[name] {
				t.Errorf("%v: %s: an xss finding of a Marshal'd value without a context_dependent_sanitizer note", flags, name)
			}
		}
		if !noted["escapedCSS"] {
			t.Errorf("%v: escapedCSS: no context_dependent_sanitizer note on the css_injection finding", flags)
		}
		if !noted["marshalQ"] {
			t.Errorf("%v: marshalQ has no context_dependent_sanitizer note", flags)
		}
		if !other["marshalExecQ"] {
			t.Errorf("%v: the bytes of json.Marshal are still tainted for a command: no finding of marshalExecQ", flags)
		}
	}
}

const ginStub = `package gin

type Context struct{}

func (c *Context) Query(key string) string                        { return "" }
func (c *Context) Data(code int, contentType string, data []byte) {}
func (c *Context) String(code int, format string, values ...any)  {}
func (c *Context) JSON(code int, obj any)                         {}
`

const ginApp = `package main

import "github.com/gin-gonic/gin"

const jsonType = "application/json"

func main() {}

func dataJSON(c *gin.Context)  { c.Data(200, "application/json; charset=utf-8", []byte(c.Query("q"))) }
func dataConst(c *gin.Context) { c.Data(200, jsonType, []byte(c.Query("q"))) }
func dataPlain(c *gin.Context) { c.Data(200, "text/plain", []byte(c.Query("q"))) }
func dataCSS(c *gin.Context)   { c.Data(200, "text/css", []byte(c.Query("q"))) }
func dataPDF(c *gin.Context)   { c.Data(200, "application/pdf", []byte(c.Query("q"))) }
func dataHTMLQ(c *gin.Context) { c.Data(200, "text/html", []byte(c.Query("q"))) }
func dataSVGQ(c *gin.Context)  { c.Data(200, "image/svg+xml", []byte(c.Query("q"))) }
func dataVarQ(c *gin.Context, t string) {
	c.Data(200, t, []byte(c.Query("q")))
}
func jsonBody(c *gin.Context) { c.JSON(200, map[string]string{"q": c.Query("q")}) }
func stringQ(c *gin.Context)  { c.String(200, "%s", c.Query("q")) }
`

// gin's Context.Data is given its Content-Type: a constant of the list is not an xss sink (not_when: argument_constant_is), and JSON has no row.
func TestGoGinDataContentType(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/ginapp\n\ngo 1.23\n\nrequire github.com/gin-gonic/gin v0.0.0\n\nreplace github.com/gin-gonic/gin => ./stubs/gin\n")
	write("main.go", ginApp)
	write("stubs/gin/go.mod", "module github.com/gin-gonic/gin\n\ngo 1.23\n")
	write("stubs/gin/gin.go", ginStub)
	cmd := exec.Command(binary, "analyze", "./...")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	got, css := map[string]bool{}, []string{}
	for _, f := range rep.Findings {
		name := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
		switch f.Category {
		case "xss":
			got[name] = true
		case "css_injection":
			css = append(css, name)
		}
	}
	if !slices.Equal(css, []string{"dataCSS"}) {
		t.Errorf("css_injection findings at %v, want dataCSS only", css)
	}
	for _, name := range []string{"dataJSON", "dataConst", "dataPlain", "dataCSS", "dataPDF", "jsonBody", "dataHTMLQ", "dataSVGQ", "dataVarQ", "stringQ"} {
		if q := strings.HasSuffix(name, "Q"); got[name] != q {
			t.Errorf("%s: xss finding = %v, want %v", name, got[name], q)
		}
	}
	// the five calls that the constant took away are counted; text/html, image/svg+xml and the variable are not
	want := []sites.Suppressed{{Lang: "go", Category: "xss", Reason: "arg_value", Count: 5}}
	if !reflect.DeepEqual(rep.Summary.SinksSuppressedByCondition, want) {
		t.Errorf("summary.sinks_suppressed_by_condition = %+v, want %+v", rep.Summary.SinksSuppressedByCondition, want)
	}
}
