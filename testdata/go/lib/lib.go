// Package lib provides the sources, sinks and sanitizers used by the test
// cases. The functions are modeled by testdata/go/rules.yaml; the bodies are
// never analysed because lib is not part of the loaded patterns.
package lib

// Source returns attacker controlled data.
func Source() string { return "tainted" }

// SourceBytes returns attacker controlled bytes.
func SourceBytes() []byte { return []byte("tainted") }

// Sink must not receive attacker controlled data.
func Sink(s string) {}

// SinkBytes must not receive attacker controlled data.
func SinkBytes(b []byte) {}

// SinkAny must not receive attacker controlled data.
func SinkAny(v any) {}

// Sanitize removes the taint.
func Sanitize(s string) string { return s }

// Pair is a struct with two fields.
type Pair struct {
	A string
	B string
}

// Runner is an interface used for dispatch tests.
type Runner interface {
	Run(s string)
}

// Cleaner is an interface whose method is a sanitizer by the rules: the result is clean.
type Cleaner interface {
	Clean(s string) string
}

// Fill writes attacker controlled data through the pointer, as a database read
// does (rows.Scan(&x)).
func Fill(dst *string) error { return nil }

// FillAny is Fill for a destination given as any (db.Find(&rows)).
func FillAny(dst any) error { return nil }

// StoreRead reads from the data store; nothing is followed through it.
func StoreRead() string { return "" }

// Open is a sink of its argument that returns a value built from it (os.Open,
// http.Get): the rules say where the argument must not arrive, not what the
// result holds.
func Open(path string) string { return path }

// DB has a method that is a sink and returns a value (the (*sql.DB).Prepare shape).
type DB struct{}

// Prepare is a sink of the query; the statement it returns holds it.
func (*DB) Prepare(query string) string { return query }

// External stands for the output of an external program: the model says that the argument may come out, as a guess.
func External(s string) string { return s }

// Exact is the same with a flow that is not a guess.
func Exact(s string) string { return s }

// Apply calls f with s and returns what it returns (the model has calls).
func Apply(s string, f func(string) string) string { return f(s) }

// Thunk calls f and returns what it returns: the model has no row for it (the rules do not name it), and the body is not
// read, as the body of a function of the standard library is not.
func Thunk(f func() string) string { return f() }

// With calls f with a value it makes of v: the model has no row for it, and the body is not read.
func With[T any](v T, f func(T)) {}

// Visit hands what it is given to f and returns nothing (no row for it, and its body is not read).
func Visit(prefix string, items []string, f func(string)) {}

// VisitN is Visit for a function that takes a number.
func VisitN(items []string, f func(int)) {}

// Each calls f with every element of xs (the model has calls, and nothing flows).
func Each(xs []string, f func(string)) {
	for _, x := range xs {
		f(x)
	}
}

// Pick returns what f returns for an element of xs.
func Pick(xs []any, f func(any) string) string { return "" }

// EachElem calls f with each element of xs.
func EachElem(xs []any, f func(any)) {}

// EachOf calls f with each element of xs (the model has calls, with the cell of the elements: `with: ["arg0[]"]`).
func EachOf[E any](xs []E, f func(E)) {}

// EachValue calls f with every value of m (the model has calls, with the cell of the values: `with: ["arg0[]"]`).
func EachValue(m map[string]string, f func(string)) {
	for _, v := range m {
		f(v)
	}
}

// Later runs f on its own (calls with mode go).
func Later(f func()) { go f() }

// Req is a request with a text that is dangerous (Q) and one that is not (Meta): the shape of the
// requests of a generated API (testdata/go/cases/fieldsink).
type Req struct {
	Q    string
	Meta string
}

// Wrap holds a request, and a text beside it.
type Wrap struct {
	Req *Req
	N   string
}

// SinkReq runs the request: the Q of it is the sink.
func SinkReq(r *Req) {}

// SinkWrap runs the request of the wrapper: the Q of the Req is the sink.
func SinkWrap(w *Wrap) {}

// SinkReqTypo is a sink of a field that Req does not have (a misspelling in the rule).
func SinkReqTypo(r *Req) {}

// NewReq makes a request of a text (the model says the whole request holds it).
func NewReq(q string) *Req { return nil }

// Opaque is a function that has no model: the analysis does not know what it does to the request.
func Opaque(r *Req) {}

// Store runs requests: the Q of the request is the sink.
type Store struct{}

// Run runs the request.
func (*Store) Run(r *Req) {}

// SinkReqVal runs the request that it is given by value: the Q of it is the sink (the shape of every Cloud Spanner
// call, which takes the Statement by value).
func SinkReqVal(r Req) {}

// OpaqueRewrite is a function that has no model and takes the request by value and returns it.
func OpaqueRewrite(r Req) Req { return r }

// ReadInto reads into the variables that it is given (the model sends the first argument to them).
func ReadInto(src string, dst ...*string) {}

// ORM has a finder whose first variadic argument is the condition and the later ones are its bound values, as
// First of gorm (testdata/go/cases/varargs).
type ORM struct{}

// First finds the first row that matches.
func (*ORM) First(dest any, conds ...any) {}

// PickSecond returns the second of its variadic arguments, JoinAll all of them, and FillSecond writes src into the
// second destination.
func PickSecond(args ...string) string      { return "" }
func JoinAll(args ...string) string         { return "" }
func FillSecond(src string, dst ...*string) {}

// GetAll requests url and each of more.
func GetAll(url string, more ...string) {}

// Subscribe calls f with a context and a message (the model has calls, the message is the second position).
func Subscribe(ctx, msg string, f func(ctx, m string)) { f(ctx, msg) }

// Keep returns the function it is given: the model has no row for it, and the body is not read (as Thunk).
func Keep(f func() string) func() string { return f }

// CopyMap returns a copy of m (maps.Clone): the keys of m are the keys of the copy, and its values the values.
func CopyMap(m map[string]string) map[string]string { return m }

// ValuesAsKeys returns a map whose keys are the values of m.
func ValuesAsKeys(m map[string]string) map[string]string { return m }

// WrapInMap returns a map that holds s as a value.
func WrapInMap(s string) map[string]string { return nil }

// Wrapped is an error whose Unwrap method has a body that is never read (lib is not loaded).
type Wrapped struct{ Err error }

func (Wrapped) Error() string   { return "" }
func (w Wrapped) Unwrap() error { return w.Err }

// PutCell, PutCellPtr and PutCellMap write v into a cell of the container they are given (a model with `to: arg0[]`).
func PutCell(m []string, v string)                 {}
func PutCellPtr(m *[]string, v string)             {}
func PutCellMap(m map[string]string, v string)     {}
func PutCellMapPtr(m *map[string]string, v string) {}

// CellView is a view of the cells of the slice it is given (a model with `alias` from `arg0[]`): the result is the same storage as
// the cells, not as the slice (testdata/go/cases/aliascellslice).
func CellView(s []string) []string { return s }

// PartErr holds a value that it does not print: a model writes it as the part `value` (a model with `to: arg0.value`,
// `to: result.value`), and only Value reads that part (`from: recv.value`).
type PartErr struct{}

func SetPart(e *PartErr, v string) {}
func MakePart(v string) PartErr    { return PartErr{} }
func MakeParts(v string) []PartErr { return nil }
func (PartErr) Value() string      { return "" }
func (PartErr) Text() string       { return "" }
func (*PartErr) PtrValue() string  { return "" }

// Msg does not read the named parts (`bare: true`), Whole reads them (testdata/go/cases/modelbare).
func (PartErr) Msg() string   { return "" }
func (PartErr) Whole() string { return "" }

// ApplyAny is Apply for a function given as any, as runtime.SetFinalizer takes it (the model has calls).
func ApplyAny(s string, f any) string {
	if g, ok := f.(func(string) string); ok {
		return g(s)
	}
	return ""
}

// PartErrs is an error that is a slice of PartErr (the shape of the ValidationErrors of validator).
type PartErrs []PartErr

func (PartErrs) Error() string { return "" }

// Check returns an error that holds v as the part `value` of its elements (a model with `to: result[].value`).
func Check(v string) error { return nil }

// Pocket, Keeper and KeeperI are what the models with `alias` on a method name (testdata/go/cases/aliasmethod): the result is the
// same storage as the argument or the receiver that the row says, not what the body says.
type Pocket struct{ V string }

type Keeper struct{ Own Pocket }

func (k *Keeper) Keep(p *Pocket) *Pocket                     { return nil }
func (k *Keeper) Second(a, b *Pocket) *Pocket                { return nil }
func (k *Keeper) View(m map[string]string) map[string]string { return nil }
func (p *Pocket) Self() *Pocket                              { return nil }
func KeepPocket(p *Pocket) *Pocket                           { return nil }

type KeeperI interface{ KeepI(p *Pocket) *Pocket }

func NewKeeperI() KeeperI { return nil }
