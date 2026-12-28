package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/report"
)

// A row of a user's file that names an argument which no declaration and no call of the function has is told in
// summary.unmatched_rules (at) and on stderr. Each case has places that are there (not told) beside places that are not.

// atRules are the rows of unmatched_rules as "file role symbol at,at" (at is empty for a name that met nothing).
func atRules(t *testing.T, dir string, args ...string) ([]string, string) {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"analyze"}, args...)...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatal(err)
		}
	}
	var rep report.Report
	if err := json.Unmarshal(stdout.Bytes(), &rep); err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	var out []string
	for _, u := range rep.Summary.UnmatchedRules {
		line := strings.TrimSpace(u.File + " " + u.Role + " " + u.Symbol + " " + strings.Join(u.At, ","))
		if u.BodyRead {
			line += " body_read"
		}
		if u.NoSource {
			line += " no_source"
		}
		out = append(out, line)
	}
	slices.Sort(out)
	return out, stderr.String()
}

func checkAtRules(t *testing.T, got []string, stderr string, want []string) {
	t.Helper()
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("unmatched_rules =\n%s\nwant\n%s\nstderr:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"), stderr)
	}
	if !strings.Contains(stderr, "name an argument that no declaration or call of the function") {
		t.Errorf("stderr does not say it:\n%s", stderr)
	}
}

const everyInput = `[{label: "http.*"}, {label: "rpc.*"}, {label: "cli.*"}, {label: "vcs.*"}, {label: archive.entry_name}, {label: validation.target}]`

func TestUnmatchedArgumentsGo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod": "module example.com/p\n\ngo 1.27\n",
		"main.go": `package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type T struct{}

func (T) M(a string) {}

type I interface{ N(a, b string) }

type Box[V any] struct{}

func (Box[V]) Put(a string) {}

func one(a string)                 {}
func slicey(a []string)            {}
func vari(f string, a ...string)   {}
func uncalled(a, b string)         {}
func gen[V any](a V)               {}
func dyn(i I)                      { i.N("a", "b") }

func mvFrom(a string) string          { return a }
func mvTo(a, b string)                {}
func num(a string) string             { return a }
func callAt(f func())                 {}
func callWith(f func(string), a string) {}
func callRet(f func() string, a string) {}
func cell(m map[string]string, k string) string { return m[k] }
func variMove(a ...string)            {}
func both(a string)                   {}
func bothSource(a string)             {}

type U struct{}

func (U) Mv(a string)  {}
func (U) Via(a string) {}

// sources that name an argument: what a call writes, and the function that a call is given
func out(p *string)               {}
func variOut(p ...*string)        {}
func result(a string) string      { return a }
func cbF(f func(string))          {}
func variCb(f ...func(string))    {}

// sinks whose conditions look at an argument
func typed(a string)              {}
func typedNot(a string)           {}
func constant(a string)           {}
func constantNot(a string)        {}
func header(a string)             {}
func headerNot(a string)          {}
func neither(a string)            {}
func twice(a string)              {}
func variCond(f string, a ...string) {}
func variType(a ...string)          {}
func noVari(a string, b []string)   {}

type C struct{ Name string }

func (C) M(a string) {}
func (C) N(a string) {}
func (C) P()         {}

type S struct{}

func (S) Out(p *string)      {}
func (S) Cb(f func(string))  {}

// an interface method that rows that stand for its implementations name, with two implementations
type Doer interface {
	Use(s string)
	Param(s string)
	Write(p *string)
	Move(a, b string)
	Vari(a ...string)
	Direct(s string)
}

type D1 struct{}

func (D1) Use(s string)     {}
func (D1) Param(s string)   {}
func (D1) Write(p *string)  {}
func (D1) Move(a, b string) {}
func (D1) Vari(a ...string) {}
func (D1) Direct(s string)  {}

type D2 struct{ D1 }

func (*D2) Use(s string) {}

func main() {
	var d Doer = D1{}
	d.Use(os.Args[1])
	d.Param(os.Args[1])
	d.Write(&os.Args[1])
	d.Move(os.Args[1], os.Args[1])
	d.Vari(os.Args[1])
	// only an implementation is called: its declaration says the arguments
	D1{}.Direct(os.Args[1])
	q := os.Args[1]
	out(&q)
	variOut(&q)
	result(q)
	cbF(func(string) {})
	variCb(func(string) {})
	S{}.Out(&q)
	S{}.Cb(func(string) {})
	strings.ToUpper(q)
	strings.IndexFunc(q, func(rune) bool { return true })
	one(q)
	slicey(nil)
	vari(q)
	T{}.M(q)
	gen(q)
	Box[int]{}.Put(q)
	fmt.Println(q)
	os.Getenv(q)
	mvFrom(q)
	mvTo(q, q)
	num(q)
	callAt(func() {})
	callWith(func(string) {}, q)
	callRet(func() string { return q }, q)
	cell(nil, q)
	variMove(q)
	both(q)
	bothSource(q)
	U{}.Mv(q)
	U{}.Via(q)
	typed(q)
	typedNot(q)
	constant(q)
	constantNot(q)
	header(q)
	headerNot(q)
	neither(q)
	twice(q)
	variCond(q, q)
	strings.Repeat(q, 2)
	C{}.M(q)
	C{}.N(q)
	C{}.P()
	strconv.Quote(q)
	strconv.Itoa(len(q))
	strings.Map(func(r rune) rune { return r }, q)
}
`,
		"m.yaml": `model: test/mine
language: go
entries:
  - function: example.com/p.one
    used_as: [{label: sql.statement, at: arg0}, {label: sql.statement, at: arg5}, {label: sql.statement, at: named.a}, {label: sql.statement, at: arg3.Field}]
  - function: example.com/p.slicey
    used_as: [{label: sql.statement, at: arg1}]
  - function: example.com/p.vari
    used_as: [{label: sql.statement, at: arg7}]
  - function: fmt.Println
    used_as: [{label: sql.statement, at: arg4}]
  - function: (example.com/p.T).M
    used_as: [{label: sql.statement, at: arg0}, {label: sql.statement, at: arg1}]
  - function: (example.com/p.I).N
    used_as: [{label: sql.statement, at: arg1}, {label: sql.statement, at: arg2}]
  - function: example.com/p.gen
    used_as: [{label: sql.statement, at: arg0}, {label: sql.statement, at: arg1}]
  - function: (example.com/p.Box).Put
    used_as: [{label: sql.statement, at: arg0}, {label: sql.statement, at: arg1}]
  - function: example.com/p.uncalled
    value_from: [{label: http.request, at: arg1, as: parameter}, {label: http.request, at: arg2, as: parameter}]
  - function: example.com/p.missing
    used_as: [{label: sql.statement, at: arg9}]
    moves: [{from: arg9, to: result}]
`,
		"c.yaml": `model: test/conditions
language: go
entries:
  - function: example.com/p.typed
    used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: arg0, types: [string]}]}]
  - function: example.com/p.typedNot
    used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: arg5, types: [string]}]}]
  - function: example.com/p.constant
    used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_constant_is, of: arg0, values: [x]}]}]
  - function: example.com/p.constantNot
    used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_constant_is, of: arg6, values: [x]}]}]
  - function: example.com/p.header
    used_as: [{label: sql.statement, at: arg0, not_when: [{fact: earlier_header_is, "on": arg0, via: x.Via, set: x.Set, key: k, values: [v]}]}]
  - function: example.com/p.headerNot
    used_as: [{label: sql.statement, at: arg0, not_when: [{fact: earlier_header_is, "on": arg3, via: x.Via, set: x.Set, key: k, values: [v]}]}]
  - function: example.com/p.neither
    used_as: [{label: sql.statement, at: arg4, only_when: [{fact: argument_type_is, of: arg5, types: [string]}]}]
  - function: example.com/p.twice
    used_as: [{label: sql.statement, at: arg2, only_when: [{fact: argument_type_is, of: arg2, types: [string]}]}]
  - function: example.com/p.variCond
    used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: arg7, types: [string]}]}]
  # a condition on a variadic argument of a function that has none, beside one of a function that does
  - function: example.com/p.variType
    used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: vararg9, types: [string]}]}]
  - function: example.com/p.noVari
    used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: vararg0, types: [string]}]}]
  # the receiver is not an argN, and a condition on it names no argument
  - function: (example.com/p.C).M
    used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: arg1, types: [string]}]}]
  - function: (example.com/p.C).N
    used_as:
      - {label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: recv, types: [string]}]}
      - {label: html.response_body, at: arg0, not_when: [{fact: earlier_header_is, "on": recv, via: x.Via, set: x.Set, key: k, values: [v]}]}
  # without an argument, so a condition on the receiver that were read as one on arg0 would be told
  - function: (example.com/p.C).P
    used_as: [{label: sql.statement, at: recv.Name, only_when: [{fact: argument_type_is, of: recv, types: [string]}]}]
  - extend: strings.Repeat
    add:
      used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_constant_is, of: arg8, values: [x]}]}]
`,
		"v.yaml": `model: test/moves
language: go
entries:
  - function: example.com/p.mvFrom
    moves: [{from: arg0, to: result}, {from: arg5, to: result}]
  - function: example.com/p.mvTo
    moves: [{from: arg0, to: arg1}, {from: arg0, to: arg5}]
  - function: example.com/p.num
    moves: none
    numeric_moves: [{from: arg0, to: result}, {from: arg5, to: result}]
  - function: example.com/p.callAt
    calls: [{function_at: arg0}, {function_at: arg5}]
  - function: example.com/p.callWith
    calls: [{function_at: arg0, with: [arg1, arg5]}]
  - function: example.com/p.callRet
    calls: [{function_at: arg0, with: [arg1], return_to: "arg5[]"}]
  - function: example.com/p.cell
    moves: [{from: "arg0[arg1]", to: result}, {from: "arg0[arg6]", to: result}]
  - function: example.com/p.variMove
    moves: [{from: arg7, to: result}]
  - function: example.com/p.both
    used_as: [{label: sql.statement, at: arg4}]
    moves: [{from: arg5, to: result}]
  - function: example.com/p.bothSource
    value_from: [{label: http.request, at: arg4, as: parameter}]
    moves: [{from: arg5, to: result}]
  # the receiver is not an argN
  - function: (example.com/p.U).Mv
    moves: [{from: arg0, to: recv}, {from: arg1, to: recv}]
  # in a row with a method it is arg0
  - function: (example.com/p.U).Via
    calls: [{method: Mv, with: [arg1, arg2]}]
`,
		"x.yaml": `model: test/extend
language: go
entries:
  - extend: strconv.Quote
    add:
      moves: [{from: arg0, to: result}, {from: arg3, to: result}]
  - extend: strconv.Itoa
    add:
      numeric_moves: [{from: arg4, to: result}]
  - extend: strings.Map
    add:
      calls: [{function_at: arg0, with: [arg1, arg5]}, {function_at: arg6}]
`,
		"s.yaml": `model: test/sources
language: go
entries:
  - function: example.com/p.out
    value_from: [{label: http.request, at: arg0}, {label: http.request, at: arg5}]
  - function: (example.com/p.S).Out
    value_from: [{label: http.request, at: arg0}, {label: http.request, at: arg1}]
  - function: example.com/p.variOut
    value_from: [{label: http.request, at: arg7}]
  - function: example.com/p.result
    value_from: [{label: http.request, at: result}]
  - function: example.com/p.cbF
    callbacks:
      - {function_at: arg0, value_from: [{label: http.request, at: arg0}]}
      - {function_at: arg5, value_from: [{label: http.request, at: arg0}]}
  - function: (example.com/p.S).Cb
    callbacks:
      - {function_at: arg0, value_from: [{label: http.request, at: arg0}]}
      - {function_at: arg1, value_from: [{label: http.request, at: arg0}]}
  - function: example.com/p.variCb
    callbacks: [{function_at: arg7, value_from: [{label: http.request, at: arg0}]}]
  - extend: strings.ToUpper
    add:
      value_from: [{label: http.request, at: arg3}]
  - extend: strings.IndexFunc
    add:
      callbacks: [{function_at: arg4, value_from: [{label: http.request, at: arg0}]}]
`,
		"i.yaml": `model: test/implementations
language: go
entries:
  - function: (example.com/p.Doer).Use
    match: implementations
    used_as: [{label: sql.statement, at: arg0}, {label: sql.statement, at: arg5}]
  - function: (example.com/p.Doer).Param
    match: implementations
    value_from: [{label: http.request, at: arg0, as: parameter}, {label: http.request, at: arg1, as: parameter}]
  - function: (example.com/p.Doer).Write
    match: implementations
    value_from: [{label: http.request, at: arg0}, {label: http.request, at: arg2}]
  - function: (example.com/p.Doer).Move
    match: implementations
    moves: [{from: arg0, to: arg1}, {from: arg0, to: arg3}]
  - function: (example.com/p.Doer).Vari
    match: implementations
    used_as: [{label: sql.statement, at: arg7}]
  - function: (example.com/p.Doer).Direct
    match: implementations
    used_as: [{label: sql.statement, at: arg0}, {label: sql.statement, at: arg4}]
  # not an interface of the program: that it is not expanded is all that is said on stderr
  - function: (example.com/p.Nobody).Use
    match: implementations
    used_as: [{label: sql.statement, at: arg5}]
`,
		"r.yaml": `rules:
  - rule: mine
    pairs:
      - pair: p
        value_from: ` + everyInput + `
        used_as: [{function: example.com/p.T.nothing, at: arg0}, {function: os.Getenv, at: arg0}, {function: os.Getenv, at: arg4}, {function: example.com/p.dyn, at: arg2}, {function: os.Open, at: arg3}]
`,
	})
	got, stderr := atRules(t, dir, "-rules", "m.yaml", "-rules", "c.yaml", "-rules", "v.yaml", "-rules", "x.yaml", "-rules", "s.yaml", "-rules", "i.yaml", "-rules", "r.yaml", "./...")
	checkAtRules(t, got, stderr, []string{
		"m.yaml sink example.com/p.one arg3,arg5,named.a",
		"m.yaml sink example.com/p.slicey arg1",
		"m.yaml sink (example.com/p.T).M arg1",
		"m.yaml sink (example.com/p.I).N arg2",
		"m.yaml sink example.com/p.gen arg1",
		// a method of a generic type, written without the type arguments that the program calls it with
		"m.yaml sink (example.com/p.Box).Put arg1",
		"m.yaml source example.com/p.uncalled arg2",
		// a name that the program does not have is told once, as before, whatever it names
		"m.yaml sink example.com/p.missing",
		"r.yaml sink example.com/p.T.nothing",
		"r.yaml sink example.com/p.dyn arg2",
		// a function that a bundled file has a row of: the rule's place is told under the rule file
		"r.yaml sink os.Getenv arg4",
		"c.yaml sink example.com/p.typedNot arg5",
		"c.yaml sink example.com/p.constantNot arg6",
		"c.yaml sink example.com/p.headerNot arg3",
		"c.yaml sink example.com/p.neither arg4,arg5",
		"c.yaml sink example.com/p.twice arg2",
		"c.yaml sink example.com/p.noVari vararg0",
		"c.yaml sink (example.com/p.C).M arg1",
		"c.yaml sink strings.Repeat arg8",
		"v.yaml propagator example.com/p.mvFrom arg5",
		"v.yaml propagator example.com/p.mvTo arg5",
		"v.yaml propagator example.com/p.num arg5",
		"v.yaml propagator example.com/p.callAt arg5",
		"v.yaml propagator example.com/p.callWith arg5",
		"v.yaml propagator example.com/p.callRet arg5",
		"v.yaml propagator example.com/p.cell arg6",
		// the places of the moves are told beside those of the other role of the function
		"v.yaml sink example.com/p.both arg4",
		"v.yaml propagator example.com/p.both arg5",
		"v.yaml source example.com/p.bothSource arg4",
		"v.yaml propagator example.com/p.bothSource arg5",
		"v.yaml propagator (example.com/p.U).Mv arg1",
		"v.yaml propagator (example.com/p.U).Via arg2",
		"x.yaml propagator strconv.Quote arg3",
		"x.yaml propagator strconv.Itoa arg4",
		"x.yaml propagator strings.Map arg5,arg6",
		"s.yaml source example.com/p.out arg5",
		"s.yaml source (example.com/p.S).Out arg1",
		"s.yaml source example.com/p.cbF arg5",
		"s.yaml source (example.com/p.S).Cb arg1",
		"s.yaml source strings.ToUpper arg3",
		"s.yaml source strings.IndexFunc arg4",
		// under the name the row writes, once, however many implementations there are
		"i.yaml sink (example.com/p.Doer).Use arg5",
		"i.yaml source (example.com/p.Doer).Param arg1",
		"i.yaml source (example.com/p.Doer).Write arg2",
		"i.yaml propagator (example.com/p.Doer).Move arg3",
		"i.yaml sink (example.com/p.Doer).Direct arg4",
		"i.yaml sink (example.com/p.Nobody).Use",
	})
	if n := strings.Count(stderr, "sink (example.com/p.Nobody).Use"); n != 1 || !strings.Contains(stderr, "sink (example.com/p.Nobody).Use: not expanded") {
		t.Errorf("the row of a name that is not an interface is told %d times, want only that it is not expanded:\n%s", n, stderr)
	}
}

func TestUnmatchedArgumentsDart(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"pubspec.yaml":                   "name: p\nenvironment:\n  sdk: ^3.0.0\n",
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"p","rootUri":"../","packageUri":"lib/","languageVersion":"3.0"}]}`,
		"lib/p.dart": `void one(String a) {}
void named(String a, {String cmd = '', String other = ''}) {}
void opt(String a, [String b = '']) {}
void uncalled(String a, {String cmd = ''}) {}
class C {
  C(String a);
  void m(String a) {}
}
class D {
  void d(String a, {String cmd = ''}) {}
}
abstract class A {
  void o(String a);
}
class B implements A {
  void o(String a, {String cmd = ''}) {}
}
String mv(String a, {String cmd = ''}) => a;
void entry(Map<String, String> a) {}
void entryNot(Map<String, String> a) {}
void entryNamed(String a, {Map<String, String>? headers}) {}
void entryNamedNot(String a, {Map<String, String>? headers}) {}
void cb(void Function(String) f, String a) {}
void on(String a, {void Function(String)? done}) {}
void out(List<String> a) {}
void viaA(A x, String q) {
  x.o(q);
}

void main(List<String> args) {
  final q = args[0];
  one(q);
  named(q);
  opt(q);
  mv(q);
  cb((s) {}, q);
  on(q, done: (s) {});
  out([q]);
  entry({'k': q});
  entryNot({'k': q});
  entryNamed(q);
  entryNamedNot(q);
  C(q).m(q);
  dynamic x = D();
  x.d(q);
  viaA(B(), q);
}
`,
		"m.yaml": `model: test/mine
language: dart
entries:
  - function: package:p/p.dart#one
    used_as: [{label: sql.statement, at: arg0}, {label: sql.statement, at: arg5}, {label: sql.statement, at: named.a}]
  - function: package:p/p.dart#named
    used_as: [{label: sql.statement, at: named.cmd}, {label: sql.statement, at: named.cmdd}]
  - function: package:p/p.dart#opt
    used_as: [{label: sql.statement, at: arg1}]
  - function: package:p/p.dart#C.new
    used_as: [{label: sql.statement, at: arg1}]
  - function: package:p/p.dart#C.m
    used_as: [{label: sql.statement, at: arg0}, {label: sql.statement, at: arg1}]
  - function: package:p/p.dart#D.d
    used_as: [{label: sql.statement, at: named.cmd}, {label: sql.statement, at: named.nope}]
  - function: package:p/p.dart#B.o
    used_as: [{label: sql.statement, at: named.cmd}, {label: sql.statement, at: named.nope}]
  - function: package:p/p.dart#uncalled
    value_from: [{label: http.request, at: arg0, as: parameter}, {label: http.request, at: arg2, as: parameter}]
  - function: package:p/p.dart#entry
    used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_map_entry_is, of: arg0, key: k, values: [v]}]}]
  - function: package:p/p.dart#entryNot
    used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_map_entry_is, of: arg2, key: k, values: [v]}]}]
  # every call leaves the named parameter out
  - function: package:p/p.dart#entryNamed
    used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_map_entry_is, of: named.headers, key: k, values: [v]}]}]
  - function: package:p/p.dart#entryNamedNot
    used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_map_entry_is, of: named.header, key: k, values: [v]}]}]
  # a named parameter is counted after the others (moves cannot name it)
  - function: package:p/p.dart#mv
    moves: [{from: arg1, to: result}, {from: arg5, to: result}, {from: arg0, to: arg6}]
    numeric_moves: [{from: arg7, to: result}]
  - function: package:p/p.dart#cb
    calls: [{function_at: arg0, with: [arg1, arg3]}, {function_at: arg4}]
  # a callback in a named parameter is at the number after the others
  - function: package:p/p.dart#on
    callbacks:
      - {function_at: arg1, value_from: [{label: http.request, at: arg0}]}
      - {function_at: arg2, value_from: [{label: http.request, at: arg0}]}
  - function: package:p/p.dart#out
    value_from: [{label: http.request, at: arg0}, {label: http.request, at: arg1}]
`,
		"r.yaml": `rules:
  - rule: mine
    pairs:
      - pair: p
        value_from: ` + everyInput + `
        used_as: [{function: "package:p/p.dart#uncalled", at: named.cmd}, {function: "package:p/p.dart#uncalled", at: named.nope}]
`,
	})
	got, stderr := atRules(t, dir, "-ir", dartPackage(t, dart, dir).ir, "-rules", "m.yaml", "-rules", "r.yaml")
	checkAtRules(t, got, stderr, []string{
		"m.yaml sink package:p/p.dart#one arg5,named.a",
		"m.yaml sink package:p/p.dart#named named.cmdd",
		"m.yaml sink package:p/p.dart#C.new arg1",
		"m.yaml sink package:p/p.dart#C.m arg1",
		// reached only by a dynamic call, or through the method that it overrides: such a call does not name the parameters
		// of this one, so the declaration is asked too
		"m.yaml sink package:p/p.dart#D.d named.nope",
		"m.yaml sink package:p/p.dart#B.o named.nope",
		"m.yaml source package:p/p.dart#uncalled arg2",
		// the sink of a function that a model file has a row of is one, with the places of the rule: both files list it
		"m.yaml sink package:p/p.dart#uncalled named.nope",
		"r.yaml sink package:p/p.dart#uncalled named.nope",
		"m.yaml sink package:p/p.dart#entryNot arg2",
		"m.yaml sink package:p/p.dart#entryNamedNot named.header",
		"m.yaml propagator package:p/p.dart#mv arg5,arg6,arg7",
		"m.yaml propagator package:p/p.dart#cb arg3,arg4",
		"m.yaml source package:p/p.dart#on arg2",
		"m.yaml source package:p/p.dart#out arg1",
	})
}

func TestUnmatchedArgumentsRust(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"Cargo.toml": "[package]\nname = \"p\"\nversion = \"0.1.0\"\nedition = \"2021\"\n",
		"src/main.rs": `struct S;
impl S { fn m(&self, _a: &str) {} }
fn one(_a: &str) {}
fn uncalled(_a: &str) {}
fn mv(a: String) -> String { a }
fn cb(f: fn(&str), a: &str) { f(a) }
fn noop(_a: &str) {}
impl S { fn p(&self, a: String) -> String { a } }
trait Tr { fn t(&self, _a: &str); }
impl Tr for S { fn t(&self, _a: &str) {} }
fn through(x: &dyn Tr) { x.t("a") }
impl S { fn o(&self, _a: &mut String) {} fn c(&self, f: fn(&str)) { f("a") } }
fn out(_a: &mut String) {}
fn with(f: fn(&str)) { f("a") }
fn main() {
    through(&S);
    let q: String = std::env::args().nth(1).unwrap();
    one(&q);
    S.m(&q);
    let _ = mv(q.clone());
    let _ = S.p(q.clone());
    cb(noop, &q);
    let mut b = String::new();
    out(&mut b);
    with(noop);
    S.o(&mut b);
    S.c(noop);
}
`,
		"m.yaml": `model: test/mine
language: rust
entries:
  - function: p::one
    used_as: [{label: sql.statement, at: arg0}, {label: sql.statement, at: arg1}, {label: sql.statement, at: named.a}]
  - function: p::S::m
    used_as: [{label: sql.statement, at: arg1}, {label: sql.statement, at: arg2}]
  - function: p::Tr::t
    used_as: [{label: sql.statement, at: arg1}, {label: sql.statement, at: arg2}]
  - function: p::uncalled
    value_from: [{label: http.request, at: arg0, as: parameter}, {label: http.request, at: arg1, as: parameter}]
  - function: p::mv
    moves: [{from: arg0, to: result}, {from: arg3, to: result}]
    numeric_moves: [{from: arg4, to: result}]
  # self is arg0
  - function: p::S::p
    moves: [{from: arg0, to: result}, {from: arg1, to: result}, {from: arg2, to: result}]
  - function: p::cb
    calls: [{function_at: arg0, with: [arg1, arg5]}, {function_at: arg6}]
  - function: p::out
    value_from: [{label: http.request, at: arg0}, {label: http.request, at: arg1}]
  - function: p::S::o
    value_from: [{label: http.request, at: arg1}, {label: http.request, at: arg2}]
  - function: p::with
    callbacks:
      - {function_at: arg0, value_from: [{label: http.request, at: arg0}]}
      - {function_at: arg1, value_from: [{label: http.request, at: arg0}]}
  - function: p::S::c
    callbacks:
      - {function_at: arg1, value_from: [{label: http.request, at: arg0}]}
      - {function_at: arg2, value_from: [{label: http.request, at: arg0}]}
`,
		// the set of an extend does not say that it is of Rust: self is arg0 all the same
		"x.yaml": `model: test/extend
language: rust
entries:
  - extend: p::Tr::t
    add:
      value_from: [{label: http.request, at: arg1, as: parameter}]
`,
		"r.yaml": `rules:
  - rule: mine
    pairs:
      - pair: p
        value_from: ` + everyInput + `
        used_as: [{function: std::env::args, at: arg0}]
`,
	})
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	write(t, dir+"/p.jsonl", string(stream))
	got, stderr := atRules(t, dir, "-ir", "p.jsonl", "-rules", "m.yaml", "-rules", "x.yaml", "-rules", "r.yaml")
	checkAtRules(t, got, stderr, []string{
		"m.yaml sink p::one arg1,named.a",
		"m.yaml sink p::S::m arg2",
		"m.yaml sink p::Tr::t arg2",
		"m.yaml source p::uncalled arg1",
		"r.yaml sink std::env::args arg0",
		"m.yaml propagator p::mv arg3,arg4",
		"m.yaml propagator p::S::p arg2",
		"m.yaml propagator p::cb arg5,arg6",
		"m.yaml source p::out arg1",
		"m.yaml source p::S::o arg2",
		"m.yaml source p::with arg1",
		"m.yaml source p::S::c arg2",
	})
}

// Without the types of the program (-ir), a slice at the end of a Go function may be the variadic arguments, so a number
// past it is not told.
func TestArgumentPastASliceWithoutTypes(t *testing.T) {
	t.Parallel()
	for last, want := range map[ir.TypeID]bool{"[]string": true, "string": false} {
		shape := &argShape{callNames: map[string]bool{}, declNames: map[string]bool{}}
		shapes := argShapes{"p.f": shape}
		shapes.declared(&ir.Func{ID: "p.f", Symbol: "p.f", Params: []ir.Param{{Type: last}}})
		if got := shape.has(argPlace{index: 3}, nil); got != want {
			t.Errorf("last %s: has(arg3) = %v, want %v", last, got, want)
		}
		no := false
		if shape.has(argPlace{index: 3}, &no) {
			t.Errorf("last %s: the types say it is not variadic", last)
		}
	}
}
