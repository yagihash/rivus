// Package methodalias: a method makes an object that holds what it was passed, or its receiver, and hands it back by pointer. A write
// that the caller makes through the result is not followed to the argument: the call has a note where the caller then reads what the
// argument holds (the functions named Note*). Where it does not write, does not read that, or the method holds a copy, there is none.
package methodalias

import "example.com/cases/lib"

type F struct{}

type O struct{ name, other string }

type S struct{ o *O }

type M struct{ m map[string]string }

func (*F) New(o *O) *S { return &S{o} }

func (*F) Map(m map[string]string) *M { return &M{m} }

func (*F) Copy(o *O) *S {
	c := *o
	return &S{&c}
}

func (o *O) Begin() *S { return &S{o} }

func (s *S) write(v string) { s.o.name = v }

func use(o *O) { lib.Sink(o.name) }

func NoteDirect(f *F) {
	o := &O{}
	s := f.New(o)
	s.o.name = lib.Source()
	lib.Sink(o.name)
}

func NoteInMethod(f *F) {
	o := &O{}
	f.New(o).write(lib.Source())
	lib.Sink(o.name)
}

func NotePassedOn(f *F) {
	o := &O{}
	f.New(o).write(lib.Source())
	use(o)
}

func NoteMap(f *F) {
	m := map[string]string{}
	f.Map(m).m["k"] = lib.Source()
	lib.Sink(m["k"])
}

func NoteReceiver() {
	o := &O{}
	o.Begin().write(lib.Source())
	lib.Sink(o.name)
}

func NoteLoop(f *F) {
	o := &O{}
	s := f.New(o)
	for range 2 {
		lib.Sink(o.name)
		s.write(lib.Source())
	}
}

func NoWrite(f *F) {
	o := &O{name: lib.Source()}
	s := f.New(o)
	lib.Sink(s.o.name)
	lib.Sink(o.name)
}

func WriteOnly(f *F) {
	o := &O{}
	f.New(o).write(lib.Source())
}

func OtherField(f *F) {
	o := &O{}
	f.New(o).write(lib.Source())
	lib.Sink(o.other)
}

func OtherKey(f *F) {
	m := map[string]string{}
	f.Map(m).m["k"] = lib.Source()
	lib.Sink(m["other"])
}

func OtherObject(f *F) {
	o, p := &O{}, &O{}
	f.New(o).write(lib.Source())
	lib.Sink(p.name)
}

func ReadBefore(f *F) {
	o := &O{}
	lib.Sink(o.name)
	f.New(o).write(lib.Source())
}

func Copied(f *F) {
	o := &O{}
	f.Copy(o).write(lib.Source())
	lib.Sink(o.name)
}

func Constant(f *F) {
	o := &O{}
	f.New(o).write("x")
	lib.Sink(o.name)
}
