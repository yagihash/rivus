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

type Iterator struct{}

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
func (s *Set) Get(i int) (KeyValue, bool)                { return KeyValue{}, false }
func (s *Set) Filter(f Filter) (Set, []KeyValue)         { return Set{}, nil }
func (s *Set) ToSlice() []KeyValue                      { return nil }
func (s *Set) Iter() Iterator                            { return Iterator{} }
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
func (m Member) Key() string                            { return "" }
`,
		v + "/codes/codes.go": `package codes

type Code uint32

func (c *Code) UnmarshalJSON(b []byte) error { return nil }
`,
		"main.go": main,
	})
	return root
}

// The rows of the root packages of OpenTelemetry Go carry what the bodies carry, and call what the bodies call.
func TestOtelCoreRows(t *testing.T) {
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
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rep := analyzeAt(t, writeOtelCoreProject(t, otelMain(c.imports, "		"+c.body)))
			if got := len(rep.Findings) > 0; got != c.want {
				t.Errorf("finding = %v, want %v", got, c.want)
			}
		})
	}
}

// The filter of a new set is given the slice whole, which does not reach a value put in one element of a literal: the row
// says so on the flow, so that the miss is not silent.
func TestOtelNewSetFilterNotesTheLimit(t *testing.T) {
	rep := analyzeAt(t, writeOtelCoreProject(t, otelMain(`"go.opentelemetry.io/otel/attribute"`,
		`		attribute.NewSetWithFiltered([]attribute.KeyValue{attribute.String("k", q)}, func(kv attribute.KeyValue) bool {
			return exec.Command(kv.Value.AsString()).Run() == nil
		})`)))
	for _, u := range rep.Uncertainties {
		if u.Symbol == "go.opentelemetry.io/otel/attribute.NewSetWithFiltered" && u.Kind == "model_approximation" {
			return
		}
	}
	t.Error("no model_approximation at NewSetWithFiltered")
}
