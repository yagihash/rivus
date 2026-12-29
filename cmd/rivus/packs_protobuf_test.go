package main

import (
	"testing"

	"github.com/yagihash/rivus/internal/packs"
)

// writeProtobufProject is a program that vendors stubs of the protobuf modules. The bodies of the stubs do the opposite of
// what the shipped rows say (a function that carries a value drops it, and Marshal mixes the values of all its calls through
// a shared buffer, as the real one does through shared state), so a finding tells whether the rows or the bodies were used.
func writeProtobufProject(t *testing.T, version, golangVersion, main string) string {
	t.Helper()
	root := t.TempDir()
	const (
		pb     = "google.golang.org/protobuf"
		golang = "github.com/golang/protobuf"
		v      = "vendor/"
	)
	writeTree(t, root, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.21\n\nrequire (\n\t" + golang + " " + golangVersion + "\n\t" + pb + " " + version + "\n)\n",
		"vendor/modules.txt": "# " + golang + " " + golangVersion + "\n## explicit; go 1.21\n" + golang + "/proto\n" +
			"# " + pb + " " + version + "\n## explicit; go 1.21\n" + pb + "/proto\n" + pb + "/reflect/protoreflect\n" + pb + "/types/known/wrapperspb\n",
		v + pb + "/proto/proto.go": `package proto

type Message interface{ Raw() []byte }

var shared []byte

func Marshal(m Message) ([]byte, error) {
	shared = append(shared, m.Raw()...)
	return shared, nil
}

func Unmarshal(b []byte, m Message) error { return nil }

func Int32(v int32) *int32 { return new(int32) }
func Int64(v int64) *int64 { return new(int64) }
`,
		v + pb + "/reflect/protoreflect/value.go": `package protoreflect

type ExtensionType interface {
	ValueOf(v any) any
	InterfaceOf(v any) any
}

type extension struct{}

func (extension) ValueOf(v any) any     { return nil }
func (extension) InterfaceOf(v any) any { return nil }

func Extension() ExtensionType { return extension{} }

type Value struct{ n int64 }

func ValueOfInt64(n int64) Value { return Value{} }
func (v Value) Int() int64       { return v.n }
`,
		v + pb + "/types/known/wrapperspb/wrappers.go": `package wrapperspb

type StringValue struct{ v string }

func String(v string) *StringValue      { return &StringValue{} }
func (s *StringValue) GetValue() string { return s.v }
`,
		v + golang + "/proto/proto.go": `package proto

type Message interface{ Raw() []byte }

func Marshal(m Message) ([]byte, error) { return nil, nil }

type Properties struct{ OrigName string }

func (p *Properties) Parse(tag string) {}
`,
		"main.go": main,
		"msg.go":  "package main\n\ntype Msg struct{ Name string }\n\nfunc (m *Msg) Raw() []byte { return []byte(m.Name) }\n",
	})
	return root
}

// The shipped protobuf pack stands for the bodies at the checked versions: a message and its bytes hold one another, two
// messages do not mix, and outside those versions the bodies are read.
func TestProtobufReplacementPacks(t *testing.T) {
	t.Parallel()
	const (
		core   = "go/protobuf-replace"
		pb     = `"google.golang.org/protobuf/proto"`
		golang = `"github.com/golang/protobuf/proto"`
	)
	const roundtrip = `		b, _ := proto.Marshal(&Msg{Name: q})
		var out Msg
		proto.Unmarshal(b, &out)
		exec.Command(out.Name).Run()`
	const unrelated = `		a, _ := proto.Marshal(&Msg{Name: q})
		b, _ := proto.Marshal(&Msg{Name: "ls"})
		_ = a
		exec.Command(string(b)).Run()`
	cases := []struct {
		name, imports, body string
		// whether there is a finding with the pack, and with the bodies read
		rows, bodies bool
		numeric      bool // run with -numeric-taint
		alone        bool
	}{
		// With the bodies read, Marshal of the stub hands the bytes of each call to the others: a case that calls it has a
		// program of its own.
		{name: "a message comes out of its bytes", imports: pb, body: roundtrip, rows: true, alone: true},
		{name: "two messages do not mix", imports: pb, body: unrelated, bodies: true, alone: true},
		{
			name:    "a well known type gives back its value",
			imports: `"google.golang.org/protobuf/types/known/wrapperspb"`,
			body:    `		exec.Command(wrapperspb.String(q).GetValue()).Run()`,
			rows:    true,
		},
		{
			name:    "an extension type converts the value it is given",
			imports: `"google.golang.org/protobuf/reflect/protoreflect"`,
			body: `		x := protoreflect.Extension()
		exec.Command(x.InterfaceOf(x.ValueOf(q)).(string)).Run()`,
			rows: true,
		},
		{
			name:    "a pointer to a number holds it",
			imports: pb + "\n\t\"strconv\"",
			body: `		n, _ := strconv.Atoi(q)
		exec.Command(strconv.Itoa(int(*proto.Int64(int64(n))))).Run()`,
			rows:    true,
			numeric: true,
		},
		{
			name:    "a value of reflection gives back its number",
			imports: `"google.golang.org/protobuf/reflect/protoreflect"` + "\n\t\"strconv\"",
			body: `		n, _ := strconv.Atoi(q)
		exec.Command(strconv.Itoa(int(protoreflect.ValueOfInt64(int64(n)).Int()))).Run()`,
			rows:    true,
			numeric: true,
		},
		{
			name:    "a pointer to a rune holds it",
			imports: pb,
			body:    `		exec.Command(string(*proto.Int32([]rune(q)[0]))).Run()`,
			rows:    true,
		},
		{
			name:    "a parsed tag holds its parts",
			imports: golang,
			body: `		var p proto.Properties
		p.Parse(q)
		exec.Command(p.OrigName).Run()`,
			rows: true,
		},
		{
			name:    "the bytes of github.com/golang/protobuf hold the message",
			imports: golang,
			body: `		b, _ := proto.Marshal(&Msg{Name: q})
		exec.Command(string(b)).Run()`,
			rows: true,
		},
	}
	results := make([]struct{ rows, read caseResult }, len(cases))
	// The pack is loaded for a use of either module: the cases that import only github.com/golang/protobuf have a program
	// without the other, to show that it alone loads the pack.
	for _, group := range []struct{ numeric, golangOnly bool }{{}, {numeric: true}, {golangOnly: true}} {
		var flags []string
		if group.numeric {
			flags = []string{"-numeric-taint"}
		}
		var programs []packCase
		var numbers []int
		for i, c := range cases {
			if c.numeric == group.numeric && (c.imports == golang) == group.golangOnly {
				programs = append(programs, packCase{name: c.name, imports: c.imports, body: c.body, alone: c.alone})
				numbers = append(numbers, i)
			}
		}
		got := analyzeCases(t, func(t *testing.T, main string) string {
			return writeProtobufProject(t, "v1.36.12", "v1.5.4", main)
		}, programs, flags, append([]string{"-rules-exclude", "builtin:protobuf-replace"}, flags...))
		for j, i := range numbers {
			results[i].rows, results[i].read = got[0][j], got[1][j]
		}
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows, read := results[i].rows, results[i].read
			if got := len(rows.findings) > 0; got != c.rows {
				t.Errorf("with the pack: finding = %v, want %v", got, c.rows)
			}
			if l, not := packOf(rows.rep, core); l == nil {
				t.Errorf("%s: not loaded = %+v", core, not)
			}
			if got := len(read.findings) > 0; got != c.bodies {
				t.Errorf("with the bodies read: finding = %v, want %v", got, c.bodies)
			}
		})
	}
	t.Run("a well known type after the last", func(t *testing.T) {
		body := `		exec.Command(wrapperspb.String(q).GetValue()).Run()`
		rep := analyzeAt(t, writeProtobufProject(t, "v1.36.13", "v1.5.4", otelMain(`"google.golang.org/protobuf/types/known/wrapperspb"`, body)))
		if len(rep.Findings) != 0 {
			t.Errorf("findings = %d, want the body that drops the value", len(rep.Findings))
		}
		if l, not := packOf(rep, core); l != nil || not == nil || not.Reason != packs.VersionOutsideVerified {
			t.Errorf("%s: loaded = %+v, not loaded = %+v", core, l, not)
		}
	})
	// Outside the checked versions the bodies are read: what the stubs do is what is found.
	const both = pb + `
	_ ` + golang
	for _, c := range []struct {
		name, version, golangVersion, imports, body string
		finding                                     bool
	}{
		{"protobuf before the first", "v1.24.0", "v1.5.4", pb, unrelated, true},
		{"protobuf after the last", "v1.36.13", "v1.5.4", pb, unrelated, true},
		{"protobuf after the last drops", "v1.36.13", "v1.5.4", pb, roundtrip, false},
		{"golang/protobuf after the last", "v1.36.12", "v1.5.5", both, unrelated, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			rep := analyzeAt(t, writeProtobufProject(t, c.version, c.golangVersion, otelMain(c.imports, c.body)))
			if got := len(rep.Findings) > 0; got != c.finding {
				t.Errorf("finding = %v, want %v", got, c.finding)
			}
			if l, not := packOf(rep, core); l != nil || not == nil || not.Reason != packs.VersionOutsideVerified {
				t.Errorf("%s: loaded = %+v, not loaded = %+v", core, l, not)
			}
		})
	}
}
