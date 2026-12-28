// Package varargtype holds sinks whose condition is the type of a variadic argument (of: varargN), as
// First(dst, conds...) of an ORM: a string at conds[0] is SQL, a number is a key.
package varargtype

import (
	"example.com/cases/cases/varargtype/kind"
	"example.com/cases/lib"
)

type DB struct{}

//go:noinline
func (DB) First(dst any, conds ...any) {}

//go:noinline
func (DB) Second(conds ...any) {}

//go:noinline
func (DB) Named(conds ...any) {}

//go:noinline
func (DB) Look(v any, conds ...any) {}

//go:noinline
func (DB) Texts(conds ...string) {}

var db DB

var x int

func Str() {
	q := lib.Source() // @source(str)
	db.First(&x, q)   // @sink(str)
}

// A value that is not a string: data of it reaches the plain sink, and this one is not the SQL of it.
func Bytes() {
	q := []byte(lib.Source())
	db.First(&x, q) // @sink(none)
}

func OtherPlace() {
	q := lib.Source()
	db.First(&x, "id = ?", q) // @sink(none)
}

func Vararg1() {
	q := lib.Source() // @source(second)
	db.Second(1, q)   // @sink(second)
}

func Vararg1Number() {
	q := []byte(lib.Source())
	db.Second("a", q) // @sink(none)
}

func TooFew() {
	q := lib.Source()
	db.Second(q) // @sink(none)
	db.First(q)  // @sink(none)
}

func AnyVariable() {
	var v any = lib.Source() // @source(anyvar)
	db.First(&x, v)          // @sink(anyvar)
}

// --- an any that a parameter holds: the callers say ---

func anyParam(v any) {
	db.First(&x, v) // @sink(anyparam)
}

func AnyParamString() {
	anyParam(lib.Source()) // @source(anyparam)
}

func AnyParamBytes() {
	anyParam([]byte(lib.Source()))
}

// --- a slice that is passed on: the callers say ---

func pass(conds ...any) {
	db.First(&x, conds...) // @sink(pass)
}

func pass2(conds ...any) {
	pass(conds...)
}

func PassString() {
	pass(lib.Source()) // @source(pass)
}

func PassBytes() {
	pass([]byte(lib.Source()))
}

func PassTwice() {
	pass2(lib.Source()) // @source(pass)
}

func PassTwiceBytes() {
	pass2([]byte(lib.Source()))
}

type holder struct{ v any }

func PassField(h *holder) {
	h.v = lib.Source() // @source(pass) the type is not told
	pass(h.v)
}

//go:noinline
func build(s string) []any { return []any{s} }

func PassMade() {
	pass(build(lib.Source())...) // @source(pass) the type is not told
}

func MadeHere() {
	conds := append([]any{}, lib.Source()) // @source(made-here) the type is not told
	db.First(&x, conds...)                 // @sink(made-here)
}

// The function puts a value of its own into the slice: what a caller gave is not there any more.
func overwrite(conds ...any) {
	conds[0] = lib.Source() // @source(overwrite) the type is not told
	db.First(&x, conds...)  // @sink(overwrite)
}

func Overwrite() {
	overwrite(1)
}

// --- a named type of another package ---

func NamedType() {
	q := kind.Query(lib.Source()) // @source(named)
	db.Named(q)                   // @sink(named)
}

func NamedOther() {
	db.Named(lib.Source()) // @sink(none)
}

// --- the elements of the slice have one type ---

func texts(conds ...string) {
	db.Texts(conds...) // @sink(texts)
}

func Texts() {
	texts(lib.Source()) // @source(texts)
}

// --- the data comes from a caller and the slice cannot be told here ---

func grown(v any) {
	conds := []any{v}
	conds = append(conds, 2)
	db.First(&x, conds...) // @sink(grown)
}

func Grown() {
	grown(lib.Source()) // @source(grown) the type is not told
}

// The data that the function puts into the slice is not what a caller's argument says it is.
func put(v any, conds ...any) {
	conds[0] = v
	db.First(&x, conds...) // @sink(put)
}

func Put() {
	put(lib.Source(), 1) // @source(put) the type is not told
}

// A helper writes into the slice that was passed on: the data is here, and nothing says what the argument is.
func fill(conds []any) {
	conds[0] = lib.Source() // @source(filled) the type is not told
}

func filled(conds ...any) {
	fill(conds)
	db.First(&x, conds...) // @sink(filled)
}

func Filled() {
	filled(1)
}

// Each of the ways below writes what a caller gave into the slice, past the number that the caller put there.

func set(conds []any, v any) { conds[0] = v }

func putHelper(v any, conds ...any) {
	set(conds, v)
	db.First(&x, conds...) // @sink(puthelper)
}

func PutHelper() {
	putHelper(lib.Source(), 1) // @source(puthelper) the type is not told
}

func putView(v any, conds ...any) {
	t := conds[:]
	t[0] = v
	db.First(&x, conds...) // @sink(putview)
}

func PutView() {
	putView(lib.Source(), 1) // @source(putview) the type is not told
}

func putPartView(v any, conds ...any) {
	t := conds[0:1]
	t[0] = v
	db.First(&x, conds...) // @sink(putpart)
}

func PutPartView() {
	putPartView(lib.Source(), 1) // @source(putpart) the type is not told
}

func putCopy(v any, conds ...any) {
	copy(conds, []any{v})
	db.First(&x, conds...) // @sink(putcopy)
}

func PutCopy() {
	putCopy(lib.Source(), 1) // @source(putcopy) the type is not told
}

func putElem(v any, conds ...any) {
	p := &conds[0]
	*p = v
	db.First(&x, conds...) // @sink(putelem)
}

func PutElem() {
	putElem(lib.Source(), 1) // @source(putelem) the type is not told
}

func putLoop(v any, conds ...any) {
	for i := range conds {
		conds[i] = v
	}
	db.First(&x, conds...) // @sink(putloop)
}

func PutLoop() {
	putLoop(lib.Source(), 1) // @source(putloop) the type is not told
}

func putClosure(v any, conds ...any) {
	func() { conds[0] = v }()
	db.First(&x, conds...) // @sink(putclosure)
}

func PutClosure() {
	putClosure(lib.Source(), 1) // @source(putclosure) the type is not told
}

// A slice that is only read is still the caller's: the number that the caller put there keeps the sink off.
func look(v any, conds ...any) {
	if conds == nil || len(conds) == 0 {
		return
	}
	for _, c := range conds {
		_ = c
	}
	_ = conds[0]
	db.Look(v, conds...) // @sink(look)
}

func LookString() {
	look(lib.Source(), "a") // @source(look)
}

func LookNumber() {
	look(lib.Source(), 1)
}

// One slice given twice to a call: the function writes through the one and reads the other.
func setFirst(v any, other []any, conds ...any) {
	other[0] = v
	db.First(&x, conds...) // @sink(puttwice)
}

func putTwice(v any, conds ...any) {
	setFirst(v, conds, conds...)
}

func PutTwice() {
	putTwice(lib.Source(), 1) // @source(puttwice) the type is not told
}
