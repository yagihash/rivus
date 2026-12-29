package main

import "testing"

// writeOtelCoreProject is a program that vendors stubs of the root packages of OpenTelemetry Go. The bodies of the stubs drop
// every value and call no function, so a finding comes from the rows of the pack.
func writeOtelCoreProject(t *testing.T, main string) string {
	t.Helper()
	root := t.TempDir()
	const otel = "go.opentelemetry.io/otel"
	v := "vendor/" + otel
	writeTree(t, root, map[string]string{
		"go.mod": "module example.com/app\n\ngo 1.21\n\nrequire " + otel + " v1.48.0\n",
		"vendor/modules.txt": "# " + otel + " v1.48.0\n## explicit; go 1.21\n" +
			otel + "\n" + otel + "/attribute\n" + otel + "/baggage\n" + otel + "/codes\n",
		v + "/otel.go": `package otel

type ErrorHandler interface{ Handle(error) }

type ErrorHandlerFunc func(error)

func (f ErrorHandlerFunc) Handle(err error) {}
`,
		v + "/attribute/attribute.go": `package attribute

type Key string

type Value struct{ S string }

type KeyValue struct {
	Key   Key
	Value Value
}

type Filter func(KeyValue) bool

type Sortable []KeyValue

type Set struct{}

type Distinct struct{ h uint64 }

type Type int

type Iterator struct{}

func (s *Set) Len() int      { return 0 }
func (i *Iterator) Len() int { return 0 }
func (s *Sortable) Len() int { return 0 }

type MergeIterator struct{}

type Encoder interface{ Encode(Iterator) string }

func String(k, v string) KeyValue                        { return KeyValue{} }
func Map(k string, v ...KeyValue) KeyValue               { return KeyValue{} }
func Slice(k string, v ...Value) KeyValue                { return KeyValue{} }
func StringValue(v string) Value                         { return Value{} }
func (k Key) Map(v ...KeyValue) KeyValue                 { return KeyValue{} }
func (v Value) AsMap() []KeyValue                        { return nil }
func (v Value) AsSlice() []Value                         { return nil }
func (v Value) AsString() string                         { return "" }
func (v Value) MarshalJSON() ([]byte, error)             { return nil, nil }
func NewSet(kv ...KeyValue) Set                          { return Set{} }
func NewSetWithSortable(kv []KeyValue, _ *Sortable) Set  { return Set{} }
func NewSetWithFiltered(kv []KeyValue, f Filter) (Set, []KeyValue) { return Set{}, nil }
func NewSetWithSortableFiltered(kv []KeyValue, _ *Sortable, f Filter) (Set, []KeyValue) { return Set{}, nil }
func (s *Set) Get(i int) (KeyValue, bool)                { return KeyValue{}, false }
func (s *Set) Filter(f Filter) (Set, []KeyValue)         { return Set{}, nil }
func (s *Set) ToSlice() []KeyValue                      { return nil }
func (s *Set) Iter() Iterator                            { return Iterator{} }
func (s *Set) Equivalent() Distinct                      { return Distinct{} }
func (t Type) String() string                            { return "" }
func (s *Set) String() string                            { return "" }
func (s *Set) MarshalJSON() ([]byte, error)              { return nil, nil }
func (s Set) MarshalLog() any                            { return nil }
func (s *Set) Encoded(e Encoder) string                  { return "" }
func (i *Iterator) Attribute() KeyValue                  { return KeyValue{} }
func (i *Iterator) IndexedAttribute() (int, KeyValue)    { return 0, KeyValue{} }
func NewMergeIterator(a, b *Set) MergeIterator           { return MergeIterator{} }
func (m *MergeIterator) Attribute() KeyValue             { return KeyValue{} }
`,
		v + "/baggage/baggage.go": `package baggage

type Property struct{}

type Member struct{}

type Baggage struct{}

func NewKeyProperty(k string) (Property, error)         { return Property{}, nil }
func NewKeyValueProperty(k, v string) (Property, error) { return Property{}, nil }
func (p Property) Key() string                          { return "" }
func (p Property) Value() (string, bool)                { return "", false }
func (p Property) String() string                       { return "" }
func (b Baggage) Member(k string) Member                { return Member{} }
func (b Baggage) Len() int                              { return 0 }
func Parse(s string) (Baggage, error)                   { return Baggage{}, nil }
func (m Member) Key() string                            { return "" }
`,
		v + "/codes/codes.go": `package codes

type Code uint32

func (c *Code) UnmarshalJSON(b []byte) error { return nil }
func (c *Code) MarshalJSON() ([]byte, error) { return nil, nil }
`,
		"main.go": main,
	})
	return root
}

// The rows of the root packages of OpenTelemetry Go carry what the bodies carry, and call what the bodies call.
func TestOtelCoreRows(t *testing.T) {
	t.Parallel()
	const (
		attr = `"go.opentelemetry.io/otel/attribute"`
		bag  = `"go.opentelemetry.io/otel/baggage"`
	)
	cases := []struct {
		name, imports, body string
		want                bool
	}{
		{"an error handler is called with the error", `"errors"
	"go.opentelemetry.io/otel"`,
			`otel.ErrorHandlerFunc(func(err error) { exec.Command(err.Error()).Run() }).Handle(errors.New(q))`, true},
		{"an error handler is called through its interface", `"errors"
	"go.opentelemetry.io/otel"`,
			`var h otel.ErrorHandler = otel.ErrorHandlerFunc(func(err error) { exec.Command(err.Error()).Run() })
		h.Handle(errors.New(q))`, true},
		{"a filter of a set is called", attr,
			`s := attribute.NewSet(attribute.String("k", q))
		s.Filter(func(kv attribute.KeyValue) bool { return exec.Command(kv.Value.AsString()).Run() == nil })`, true},
		{"a filter of a new set is called", attr,
			`s := attribute.NewSet(attribute.String("k", q))
		attribute.NewSetWithFiltered(s.ToSlice(), func(kv attribute.KeyValue) bool {
			return exec.Command(kv.Value.AsString()).Run() == nil
		})`, true},
		{"a filter of a new set is given each element of a literal", attr,
			`attribute.NewSetWithFiltered([]attribute.KeyValue{attribute.String("k", q)}, func(kv attribute.KeyValue) bool {
			return exec.Command(kv.Value.AsString()).Run() == nil
		})`, true},
		{"a filter of a new set is given each element appended", attr,
			`var kvs []attribute.KeyValue
		kvs = append(kvs, attribute.String("k", q))
		attribute.NewSetWithSortableFiltered(kvs, nil, func(kv attribute.KeyValue) bool {
			return exec.Command(kv.Value.AsString()).Run() == nil
		})`, true},
		{"what a filter of a new set dropped", attr,
			`_, dropped := attribute.NewSetWithFiltered([]attribute.KeyValue{attribute.String("k", q)}, nil)
		exec.Command(dropped[0].Value.AsString()).Run()`, true},
		{"the elements of a map value", attr,
			`exec.Command(attribute.Map("k", attribute.String("a", q)).Value.AsMap()[0].Value.AsString()).Run()`, true},
		{"the elements of a map value of a key", attr,
			`exec.Command(attribute.Key("k").Map(attribute.String("a", q)).Value.AsMap()[0].Value.AsString()).Run()`, true},
		{"the elements of a slice value", attr,
			`exec.Command(attribute.Slice("k", attribute.StringValue(q)).Value.AsSlice()[0].AsString()).Run()`, true},
		{"a value written as JSON", attr,
			`b, _ := attribute.StringValue(q).MarshalJSON()
		exec.Command(string(b)).Run()`, true},
		{"an attribute of a set", attr,
			`s := attribute.NewSet(attribute.String("k", q))
		kv, _ := s.Get(0)
		exec.Command(kv.Value.AsString()).Run()`, true},
		{"an attribute of an iterator", attr,
			`s := attribute.NewSet(attribute.String("k", q))
		it := s.Iter()
		exec.Command(it.Attribute().Value.AsString()).Run()`, true},
		{"an indexed attribute of an iterator", attr,
			`s := attribute.NewSet(attribute.String("k", q))
		it := s.Iter()
		_, kv := it.IndexedAttribute()
		exec.Command(kv.Value.AsString()).Run()`, true},
		{"an attribute of a merge iterator", attr,
			`a, b := attribute.NewSet(attribute.String("k", q)), attribute.NewSet()
		m := attribute.NewMergeIterator(&a, &b)
		exec.Command(m.Attribute().Value.AsString()).Run()`, true},
		{"a set written out", attr,
			`s := attribute.NewSet(attribute.String("k", q))
		exec.Command(s.String()).Run()`, true},
		{"a set written as JSON", attr,
			`s := attribute.NewSet(attribute.String("k", q))
		b, _ := s.MarshalJSON()
		exec.Command(string(b)).Run()`, true},
		{"a set for a log", attr,
			`s := attribute.NewSet(attribute.String("k", q))
		exec.Command(s.MarshalLog().(string)).Run()`, true},
		{"a set encoded", attr,
			`s := attribute.NewSet(attribute.String("k", q))
		exec.Command(s.Encoded(nil)).Run()`, true},
		{"a set of attributes given with a sortable", attr,
			`s := attribute.NewSetWithSortable([]attribute.KeyValue{attribute.String("k", q)}, nil)
		exec.Command(s.String()).Run()`, true},
		{"the sortable of a set is not used", attr,
			`so := attribute.Sortable{attribute.String("k", q)}
		s := attribute.NewSetWithSortable(nil, &so)
		exec.Command(s.String()).Run()`, false},
		{"a distinct of a set", `"fmt"
	"go.opentelemetry.io/otel/attribute"`,
			`s := attribute.NewSet(attribute.String("k", q))
		exec.Command(fmt.Sprint(s.Equivalent())).Run()`, true},
		{"the key of a property", bag,
			`p, _ := baggage.NewKeyProperty(q)
		exec.Command(p.Key()).Run()`, true},
		{"the value of a property", bag,
			`p, _ := baggage.NewKeyValueProperty("k", q)
		v, _ := p.Value()
		exec.Command(v).Run()`, true},
		{"a property written out", bag,
			`p, _ := baggage.NewKeyValueProperty(q, "v")
		exec.Command(p.String()).Run()`, true},
		{"the error of a property quotes it", bag,
			`_, err := baggage.NewKeyValueProperty("k", q)
		exec.Command(err.Error()).Run()`, true},
		{"the key that a member is found by", bag,
			`var b baggage.Baggage
		exec.Command(b.Member(q).Key()).Run()`, true},
		{"the error of a code quotes the input", `"go.opentelemetry.io/otel/codes"`,
			`var c codes.Code
		exec.Command(c.UnmarshalJSON([]byte(q)).Error()).Run()`, true},
	}
	programs := make([]packCase, len(cases))
	for i, c := range cases {
		programs[i] = packCase{name: c.name, imports: c.imports, body: "\t\t" + c.body}
	}
	results := analyzeCases(t, writeOtelCoreProject, programs, nil)[0]
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := len(results[i].findings) > 0; got != c.want {
				t.Errorf("finding = %v, want %v", got, c.want)
			}
		})
	}
}

// The filter of a new set is given the elements, and nothing of what another set holds: of two filters in one program, only
// the one over a value from outside has a finding.
func TestOtelNewSetFilterOfCleanElements(t *testing.T) {
	t.Parallel()
	rep := analyzeAt(t, writeOtelCoreProject(t, otelMain(`"go.opentelemetry.io/otel/attribute"`,
		`		attribute.NewSetWithFiltered([]attribute.KeyValue{attribute.String("k", "v")}, func(kv attribute.KeyValue) bool {
			return exec.Command(kv.Value.AsString()).Run() == nil
		})
		attribute.NewSetWithFiltered([]attribute.KeyValue{attribute.String("k", q)}, func(kv attribute.KeyValue) bool {
			return exec.Command(kv.Value.AsString()).Run() == nil
		})`)))
	if got := len(rep.Findings); got != 1 {
		t.Errorf("findings = %d, want 1", got)
	}
}

// With -numeric-taint, a number comes out only where the body writes it: into the name of an unknown kind, and into the
// error of a code, not into its bytes.
func TestOtelCoreNumericRows(t *testing.T) {
	t.Parallel()
	const codes = `"strconv"
	"go.opentelemetry.io/otel/codes"`
	cases := []struct {
		name, imports, body string
		want                bool
	}{
		{"the name of an unknown kind", `"strconv"
	"go.opentelemetry.io/otel/attribute"`,
			`n, _ := strconv.Atoi(q)
		exec.Command(attribute.Type(n).String()).Run()`, true},
		{"the length of a set", `"fmt"
	"go.opentelemetry.io/otel/attribute"`,
			`s := attribute.NewSet(attribute.String("k", q))
		exec.Command(fmt.Sprint(s.Len())).Run()`, true},
		{"the length of an iterator", `"fmt"
	"go.opentelemetry.io/otel/attribute"`,
			`s := attribute.NewSet(attribute.String("k", q))
		it := s.Iter()
		exec.Command(fmt.Sprint(it.Len())).Run()`, true},
		{"the length of a sortable", `"fmt"
	"go.opentelemetry.io/otel/attribute"`,
			`so := attribute.Sortable{attribute.String("k", q)}
		exec.Command(fmt.Sprint(so.Len())).Run()`, true},
		{"the length of a baggage", `"fmt"
	"go.opentelemetry.io/otel/baggage"`,
			`b, _ := baggage.Parse(q)
		exec.Command(fmt.Sprint(b.Len())).Run()`, true},
		{"the error of a code says its number", codes,
			`n, _ := strconv.Atoi(q)
		c := codes.Code(n)
		_, err := c.MarshalJSON()
		exec.Command(err.Error()).Run()`, true},
		{"the bytes of a code are a fixed word", codes,
			`n, _ := strconv.Atoi(q)
		c := codes.Code(n)
		b, _ := c.MarshalJSON()
		exec.Command(string(b)).Run()`, false},
	}
	programs := make([]packCase, len(cases))
	for i, c := range cases {
		programs[i] = packCase{name: c.name, imports: c.imports, body: "\t\t" + c.body}
	}
	results := analyzeCases(t, writeOtelCoreProject, programs, []string{"-numeric-taint"})[0]
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := len(results[i].findings) > 0; got != c.want {
				t.Errorf("finding = %v, want %v", got, c.want)
			}
		})
	}
}
