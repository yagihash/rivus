package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A sanitizer hides the value from the sinks of the rules that name its check and from no others, and the value that goes on keeps
// the label of the check, with the sanitizer on its path. A method sanitizer takes what it is called on as data.
const scopeLib = `package lib

func Source() string { return "" }
func SinkHTML(s string)  {}
func SinkCmd(s string)   {}
func Escape(s string) string { return s }
func Encode(s string) string { return s }
func CleanCmd(s string) string { return s }

type Text string

func (t Text) Clean() string { return string(t) }
`

// userInputLabels are the labels of what comes from outside, without what a file holds.
const userInputLabels = "[http.request, http.request.body, http.request.query, http.request.path, http.request.header, rpc.request.message, rpc.request.metadata, cli.argument, cli.stdin, archive.entry_name, vcs.post_text, vcs.file_content, validation.target]"

const scopeModel = `model: test/scope
language: go
labels:
  checks:
    - {name: test/check.lib_html_escaped, means: "escaped for HTML by lib.Escape"}
    - {name: test/check.cleaned_cmd, means: "cleaned by lib.CleanCmd"}
entries:
  - function: example.com/tmp/lib.Source
    value_from: [{label: http.request, at: result}]
  - function: example.com/tmp/lib.SinkHTML
    used_as: [{label: html.response_body, at: args}]
  - function: example.com/tmp/lib.SinkCmd
    used_as: [{label: process.program, at: args}]
  - function: example.com/tmp/lib.Escape
    moves: [{from: args, to: result}]
    adds_check: [{label: test/check.lib_html_escaped, at: result, only_on_values_from: ` + userInputLabels + `}]
  - function: example.com/tmp/lib.Encode
    moves: [{from: args, to: result}]
    adds_check: [{label: url.percent_encoded, at: result, only_on_values_from: ` + userInputLabels + `}]
  - function: example.com/tmp/lib.CleanCmd
    moves: [{from: args, to: result}]
    adds_check: [{label: test/check.cleaned_cmd, at: result, only_on_values_from: ` + userInputLabels + `}]
`

const scopeRules = `rules:
  - extend: xss
    add:
      not_reported_when_checked: [test/check.lib_html_escaped]
  - extend: command_injection
    add:
      not_reported_when_checked: [test/check.cleaned_cmd]
`

// scopeMethod is a method sanitizer without flows, which takes its receiver by default. A model file always writes the moves,
// so this row is a rule file of its own.
const scopeMethod = `sanitizers:
  - symbol: (example.com/tmp/lib.Text).Clean
    drops: [other]
`

const scopeMain = `package main

import "example.com/tmp/lib"

func EscapeToHTML()  { lib.SinkHTML(lib.Escape(lib.Source())) }
func EscapeToCmd()   { lib.SinkCmd(lib.Escape(lib.Source())) }
func EncodeToHTML()  { lib.SinkHTML(lib.Encode(lib.Source())) }
func ChainToCmd()    { lib.SinkCmd(lib.CleanCmd(lib.Escape(lib.Source()))) }
func ChainToHTML()   { lib.SinkHTML(lib.CleanCmd(lib.Escape(lib.Source()))) }
func ChainReverse()  { lib.SinkHTML(lib.Escape(lib.CleanCmd(lib.Source()))) }
func EncodeThenCmd() { lib.SinkCmd(lib.CleanCmd(lib.Encode(lib.Source()))) }
func MethodKeeps()   { lib.SinkCmd(lib.Text(lib.Source()).Clean()) }
`

func TestSanitizerHidesTheValueFromItsOwnCategoryOnly(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", scopeLib)
	w.write("model.yaml", scopeModel)
	w.write("rules.yaml", scopeRules)
	w.write("method.yaml", scopeMethod)
	w.write("main/main.go", scopeMain)
	var rep report.Report
	if err := json.Unmarshal(w.run("analyze", "-rules", "model.yaml", "-rules", "rules.yaml", "-rules", "method.yaml", "./main"), &rep); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range rep.Findings {
		fn := f.Sink.Func
		if i := strings.LastIndex(fn, "."); i >= 0 {
			fn = fn[i+1:]
		}
		got[fn] = strings.Join(f.Labels, ",")
		if fn == "EncodeToHTML" {
			var steps []string
			for _, p := range f.Paths {
				for _, s := range p.StepList() {
					steps = append(steps, s.Desc)
				}
			}
			if !strings.Contains(strings.Join(steps, "|"), "sanitized by example.com/tmp/lib.Encode") {
				t.Errorf("the path of EncodeToHTML does not show the sanitizer: %v", steps)
			}
		}
	}
	want := map[string]string{
		"EscapeToCmd":  "test/check.lib_html_escaped",
		"EncodeToHTML": "url_encoded",
		"MethodKeeps":  "user_input",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: labels %q, want %q (findings: %v)", k, got[k], v, got)
		}
	}
	if _, ok := got["EscapeToHTML"]; ok {
		t.Errorf("EscapeToHTML: the HTML escape is for xss, and there is a finding: %v", got)
	}
	if len(got) != len(want) {
		t.Errorf("findings: %v", got)
	}
}

// The sanitizers of the built-in model say which kind of sink they are safe for: an HTML escape of Go and of Dart is safe for
// xss and for no other, percent encoding is safe for none (and the value says that it was encoded), and Uri.encodeFull is no sanitizer.
func TestBuiltinSanitizersAreScopedGo(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", "package lib\n\nfunc Source() string { return \"\" }\nfunc SinkHTML(s string) {}\nfunc SinkCmd(s string)  {}\n")
	w.write("rules.yaml", `model: test/scope
language: go
entries:
  - function: example.com/tmp/lib.Source
    value_from: [{label: http.request, at: result}]
  - function: example.com/tmp/lib.SinkHTML
    used_as: [{label: html.response_body, at: args}]
  - function: example.com/tmp/lib.SinkCmd
    used_as: [{label: process.program, at: args}]
`)
	w.write("main/main.go", `package main

import (
	"html"
	"html/template"

	"example.com/tmp/lib"
)

func EscapeToHTML()  { lib.SinkHTML(html.EscapeString(lib.Source())) }
func EscapeToCmd()   { lib.SinkCmd(html.EscapeString(lib.Source())) }
func HTMLToHTML()    { lib.SinkHTML(template.HTMLEscapeString(lib.Source())) }
func HTMLToCmd()     { lib.SinkCmd(template.HTMLEscapeString(lib.Source())) }
func JSToHTML()      { lib.SinkHTML(template.JSEscapeString(lib.Source())) }
func JSToCmd()       { lib.SinkCmd(template.JSEscapeString(lib.Source())) }
`)
	var rep report.Report
	if err := json.Unmarshal(w.run("analyze", "-rules", "rules.yaml", "./main"), &rep); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range rep.Findings {
		fn := f.Sink.Func
		got[fn[strings.LastIndex(fn, ".")+1:]] = strings.Join(f.Labels, ",")
	}
	// these claim no category (they are safe in some places of the HTML only): the value reaches the xss sink too, with a note
	want := map[string]string{"EscapeToHTML": "html_escaped", "EscapeToCmd": "html_escaped", "HTMLToHTML": "html_escaped", "HTMLToCmd": "html_escaped", "JSToHTML": "js_escaped", "JSToCmd": "js_escaped"}
	if len(got) != len(want) {
		t.Errorf("findings %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: labels %q, want %q (%v)", k, got[k], v, got)
		}
	}
}

func TestBuiltinSanitizersAreScopedDart(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pubspec.yaml", "name: dx\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n")
	write("rules.yaml", `model: test/dx
language: dart
entries:
  - function: "package:dx/lib.dart#source"
    value_from: [{label: http.request, at: result}]
  - function: "package:dx/lib.dart#sinkHtml"
    used_as: [{label: html.response_body, at: args}]
  - function: "package:dx/lib.dart#sinkCmd"
    used_as: [{label: process.program, at: args}]
`)
	write("lib/lib.dart", "String source() => 'x';\nvoid sinkHtml(String s) {}\nvoid sinkCmd(String s) {}\n")
	write("lib/c.dart", `import 'dart:convert';
import 'lib.dart';
void escapeToHtml() { sinkHtml(const HtmlEscape().convert(source())); }
void escapeToCmd() { sinkCmd(const HtmlEscape().convert(source())); }
void converterToHtml() { sinkHtml(HtmlEscape(HtmlEscapeMode(name: source())).convert('x')); }
void componentToHtml() { sinkHtml(Uri.encodeComponent(source())); }
void queryToCmd() { sinkCmd(Uri.encodeQueryComponent(source())); }
void fullToCmd() { sinkCmd(Uri.encodeFull(source())); }
`)
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("dart pub get: %v\n%s", err, out)
	}
	cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range rep.Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]
		got[name] = strings.Join(f.Labels, ",")
		// the note is a caveat of the xss findings only; a value that reaches the result through the converter carries it too
		var noted bool
		for _, u := range f.Uncertainties {
			noted = noted || u.Kind == "context_dependent_sanitizer"
		}
		if noted != (name == "escapeToHtml" || name == "converterToHtml") {
			t.Errorf("%s: context_dependent_sanitizer note = %v", name, noted)
		}
	}
	want := map[string]string{"escapeToHtml": "html_escaped", "converterToHtml": "html_escaped", "escapeToCmd": "html_escaped", "componentToHtml": "url_encoded", "queryToCmd": "url_encoded", "fullToCmd": "user_input"}
	if len(got) != len(want) {
		t.Errorf("findings %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: labels %q, want %q (%v)", k, got[k], v, got)
		}
	}
}

// Sanitizers that are stacked: the value has the labels of both (`test/check.cleaned_cmd&test/check.lib_html_escaped`, the
// names sorted, so the order does not
// matter), it is hidden from the sinks of the categories of both and from no others, and it is the same when a sanitizer is
// in another function (the summary of the function says that the sanitizer was applied).
func TestStackedSanitizersCombineTheirCategories(t *testing.T) {
	t.Parallel()
	w := newWorkspace(t)
	w.write("lib/lib.go", `package lib

func Source() string { return "" }
func SinkHTML(s string)  {}
func SinkCmd(s string)   {}
func SinkSQL(s string)   {}
func Escape(s string) string { return s }
func CleanCmd(s string) string { return s }
`)
	w.write("model.yaml", `model: test/stacked
language: go
labels:
  checks:
    - {name: test/check.lib_html_escaped, means: "escaped for HTML by lib.Escape"}
    - {name: test/check.cleaned_cmd, means: "cleaned by lib.CleanCmd"}
entries:
  - function: example.com/tmp/lib.Source
    value_from: [{label: http.request, at: result}]
  - function: example.com/tmp/lib.SinkHTML
    used_as: [{label: html.response_body, at: args}]
  - function: example.com/tmp/lib.SinkCmd
    used_as: [{label: process.program, at: args}]
  - function: example.com/tmp/lib.SinkSQL
    used_as: [{label: sql.statement, at: args}]
  - function: example.com/tmp/lib.Escape
    moves: [{from: args, to: result}]
    adds_check: [{label: test/check.lib_html_escaped, at: result, only_on_values_from: `+userInputLabels+`}]
  - function: example.com/tmp/lib.CleanCmd
    moves: [{from: args, to: result}]
    adds_check: [{label: test/check.cleaned_cmd, at: result, only_on_values_from: `+userInputLabels+`}]
`)
	w.write("rules.yaml", scopeRules)
	w.write("main/main.go", `package main

import "example.com/tmp/lib"

func cmdFirst(s string) string  { return lib.Escape(lib.CleanCmd(s)) }
func htmlFirst(s string) string { return lib.CleanCmd(lib.Escape(s)) }
func onlyCmd(s string) string   { return lib.CleanCmd(s) }

func CmdFirstToSQL()  { lib.SinkSQL(lib.Escape(lib.CleanCmd(lib.Source()))) }
func HTMLFirstToSQL() { lib.SinkSQL(lib.CleanCmd(lib.Escape(lib.Source()))) }
func CmdFirstToHTML() { lib.SinkHTML(lib.Escape(lib.CleanCmd(lib.Source()))) }
func HTMLFirstToCmd() { lib.SinkCmd(lib.CleanCmd(lib.Escape(lib.Source()))) }

func InFunctionsToSQL1()  { lib.SinkSQL(cmdFirst(lib.Source())) }
func InFunctionsToSQL2()  { lib.SinkSQL(htmlFirst(lib.Source())) }
func InFunctionsToHTML()  { lib.SinkHTML(cmdFirst(lib.Source())) }
func InFunctionsToCmd()   { lib.SinkCmd(htmlFirst(lib.Source())) }
func SplitToHTML()        { lib.SinkHTML(lib.Escape(onlyCmd(lib.Source()))) }
func SplitToSQL()         { lib.SinkSQL(lib.Escape(onlyCmd(lib.Source()))) }
func OnlyOneToHTML()      { lib.SinkHTML(onlyCmd(lib.Source())) }
`)
	var rep report.Report
	if err := json.Unmarshal(w.run("analyze", "-rules", "model.yaml", "-rules", "rules.yaml", "./main"), &rep); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range rep.Findings {
		fn := f.Sink.Func
		got[fn[strings.LastIndex(fn, ".")+1:]] = strings.Join(f.Labels, ",")
	}
	const both = "test/check.cleaned_cmd&test/check.lib_html_escaped"
	want := map[string]string{
		"CmdFirstToSQL": both, "HTMLFirstToSQL": both, "InFunctionsToSQL1": both, "InFunctionsToSQL2": both, "SplitToSQL": both,
		"OnlyOneToHTML": "test/check.cleaned_cmd", // one sanitizer: it is not safe for xss
	}
	if len(got) != len(want) {
		t.Errorf("findings %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: labels %q, want %q (%v)", k, got[k], v, got)
		}
	}
}
