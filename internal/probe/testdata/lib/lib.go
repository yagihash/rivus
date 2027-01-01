// Package lib has one function for each thing that a probe can say.
package lib

import (
	"errors"
	"fmt"
	"os/exec"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	"example.com/lib/internal/base"
)

// Upper does what its row says.
func Upper(s string) string { return strings.ToUpper(s) }

// Join returns both arguments; its row says only the first.
func Join(a, b string) string { return a + b }

// First returns one argument; its row says both.
func First(a, b string) string { return a }

// Wrap passes its argument to a function that has no body.
func Wrap(s string) string { return external(s) }

// Asm is declared here and written elsewhere.
func Asm(s string) string

func external(s string) string

// Apply calls a function that it is given.
func Apply(f func(string) string, s string) string { return f(s) }

// Encoder has an implementation in this package.
type Encoder interface{ Encode(string) string }

type plain struct{}

func (plain) Encode(s string) string { return s }

// Encode calls through an interface that the package implements.
func Encode(s string) string {
	var e Encoder = plain{}
	return e.Encode(s)
}

// Store has no implementation here.
type Store interface{ Put(string) }

// Save calls through an interface that nothing implements.
func Save(st Store, s string) { st.Put(s) }

// Last is what Remember writes.
var Last string

// Remember keeps its argument in a package variable.
func Remember(s string) { Last = s }

// Run starts a program, as its row says.
func Run(name string) error { return exec.Command(name).Run() }

// Safe is said by its row to start a program, and does not.
func Safe(name string) int { return len(name) }

// hook is set by the initializer of the package.
var hook = func(s string) string { return s }

// Hooked calls what the package variable holds.
func Hooked(s string) string { return hook(s) }

// Renumber parses its argument and writes the number out again.
func Renumber(s string) string {
	n, _ := strconv.Atoi(s)
	return strconv.Itoa(n)
}

// RenumberPure does the same; its row says that nothing flows.
func RenumberPure(s string) string { return Renumber(s) }

// RenumberKept does the same through a helper, and also keeps the argument in the receiver.
func (b *Box) RenumberKept(s string) string {
	b.v = s
	return Renumber(s)
}

// Number writes a number that it is given.
func Number(n int) string { return strconv.Itoa(n) }

// Box is a type with methods.
type Box struct{ v string }

// Set writes the receiver.
func (b *Box) Set(s string) { b.v = s }

// Get reads it.
func (b *Box) Get() string { return b.v }

// Exported has no row and is not reached by any other function.
func Exported(s string) string { return s }

// Year reads its argument into a struct and writes a part of that out.
func Year(s string) string {
	d, _ := time.Parse("2006", s)
	return d.String()
}

// Spell writes its argument again, one character at a time.
func Spell(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		out = append(out, s[i])
	}
	return string(out)
}

// Item gets the methods of the types that it embeds.
type Item struct {
	base.Named
	*tag
	strings.Builder
}

type tag struct{ v string }

// Tag writes the receiver.
func (t *tag) Tag(s string) { t.v = s }

// Failure embeds error, whose method belongs to no package.
type Failure struct{ error }

// Queue has a field whose length is given out.
type Queue struct{ items []string }

// Len gives the length of the field; its row says only that it is pure.
func (q *Queue) Len() int { return len(q.items) }

// Count does the same, and its row says so in numeric_moves.
func (q *Queue) Count() int { return len(q.items) }

// TypeName writes a number into a text.
func TypeName(n int) string { return "Type(" + strconv.Itoa(n) + ")" }

// Refuse writes a number into the error; its row says that it goes to the text.
func Refuse(n int) (string, error) { return "", errors.New("bad number " + strconv.Itoa(n)) }

// Version gives a constant.
func Version(s string) string { return "1" }

// Parsed makes a number of its argument.
func Parsed(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// Kill starts a program named by a number.
func Kill(n int) error { return exec.Command(strconv.Itoa(n)).Run() }

// Zero gives nothing of its argument; its row says in both lists that it does.
func Zero(s string) int { return 0 }

// Spelled writes a number into a text through fmt.
func Spelled(n int) string { return fmt.Sprintf("Type(%d)", n) }

// Same gives back its number.
func Same(n int) int { return n }

// Counted writes out what a function that its row calls pure made of the argument.
func Counted(s string) string { return strconv.Itoa(strings.Count(s, "x")) }

// Waits gives the number that a row with moves to the error only makes of the argument.
func Waits(s string) time.Duration {
	d, _ := time.ParseDuration(s)
	return d
}

// Letter writes out the character that it is given.
func Letter(c rune) string { return string(c) }

// Octet does the same with a byte.
func Octet(c byte) string { return string([]byte{c}) }

// Pair has two fields, for the rows that name one.
type Pair struct{ A, B string }

// MakePair puts its argument in A, as its row says.
func MakePair(s string) Pair { return Pair{A: s} }

// FirstOfPair returns A, as its row says.
func FirstOfPair(p Pair) string { return p.A }

// WholePair is said by one row of the whole and by another of a field.
func WholePair(s string) Pair { return Pair{A: s} }

// EmptyPair is said by its row to put its argument in A, and does not.
func EmptyPair(s string) Pair { return Pair{} }

// Log gives back its argument and also passes it to a function that has no body.
func Log(s string) string {
	external(s)
	return s
}

// Printed does the same, and starts a program too.
func Printed(s string) string {
	external(s)
	_ = exec.Command(s).Run()
	return s
}

// Guessed gets its result only from a function that has no body.
func Guessed(s string) string { return external(s) + "" }

// GuessedSink starts the program that a function with no body names.
func GuessedSink(s string) error { return exec.Command(external(s)).Run() }

// Dropped takes a number and gives a constant; its row says in numeric_moves that the number goes to the result.
func Dropped(n int) string { return "x" }

// Codec has no implementation in this package.
type Codec interface{ Code(string) string }

// Coded calls a method whose body is not known.
func Coded(c Codec, s string) string { return c.Code(s) }

// Reflected reads its argument by reflection.
func Reflected(s string) string { return reflect.ValueOf(s).String() }

type scratchBuf struct{ b []byte }

var scratch = sync.Pool{New: func() any { return new(scratchBuf) }}

// Shared is a pool that whoever imports the package can take from.
var Shared = sync.Pool{New: func() any { return new(scratchBuf) }}

var pools [2]sync.Pool

// Scratch only works in a buffer of a pool of its own.
func Scratch(s string) {
	b := scratch.Get().(*scratchBuf)
	b.b = append(b.b[:0], s...)
	scratch.Put(b)
}

// Classed takes the pool of a size.
func Classed(s string) {
	b := pools[len(s)&1].Get().(*scratchBuf)
	b.b = append(b.b[:0], s...)
	pools[len(s)&1].Put(b)
}

// Share puts its argument where another package can take it.
func Share(s string) {
	b := Shared.Get().(*scratchBuf)
	b.b = append(b.b[:0], s...)
	Shared.Put(b)
}

// Pooled has a pool of its own beside a field that keeps data, and a pool that is exported.
type Pooled struct {
	Open    sync.Pool
	pool    sync.Pool
	scratch *sync.Pool
	kept    []byte
}

// Work only works in the pool of the receiver.
func (p *Pooled) Work(s string) {
	b := p.pool.Get().(*scratchBuf)
	b.b = append(b.b[:0], s...)
	p.pool.Put(b)
}

// Behind only works in a pool behind a pointer.
func (p *Pooled) Behind(s string) {
	b := p.scratch.Get().(*scratchBuf)
	b.b = append(b.b[:0], s...)
	p.scratch.Put(b)
}

// Keep works in the pool and keeps its argument too.
func (p *Pooled) Keep(s string) {
	b := p.pool.Get().(*scratchBuf)
	b.b = append(b.b[:0], s...)
	p.pool.Put(b)
	p.kept = []byte(s)
}

// Lend puts its argument into the exported pool of the receiver.
func (p *Pooled) Lend(s string) {
	b := p.Open.Get().(*scratchBuf)
	b.b = append(b.b[:0], s...)
	p.Open.Put(b)
}

// Said works in the pool of the receiver, and its row says that it writes to the receiver.
func (p *Pooled) Said(s string) {
	b := p.pool.Get().(*scratchBuf)
	b.b = append(b.b[:0], s...)
	p.pool.Put(b)
}

type innerPools struct{ Open2 sync.Pool }

// Embeds promotes an exported pool.
type Embeds struct{ innerPools }

// Promoted puts its argument into the promoted pool, which another package can take from.
func (p *Embeds) Promoted(s string) {
	b := p.Open2.Get().(*scratchBuf)
	b.b = append(b.b[:0], s...)
	p.Open2.Put(b)
}

var sink, looked string

// Sink is written and nothing reads it.
var Sink string

// Discard writes its argument where nothing reads it.
func Discard(s string) { sink = s }

// Publish writes its argument where another package can read it.
func Publish(s string) { Sink = s }

// Stash writes its argument where Looked reads it.
func Stash(s string) { looked = s }

// Looked reads what Stash wrote.
func Looked() string { return looked }
