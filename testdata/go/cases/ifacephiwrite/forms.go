package ifacephiwrite

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"example.com/cases/lib"
)

// A writer of an interface type that holds a different object in each branch: what is written through
// the variable is written to each of the objects, and is read back from the one the caller keeps.

func DiscardFprint(c bool) {
	b := &bytes.Buffer{}
	var o io.Writer = b
	if c {
		o = io.Discard
	}
	fmt.Fprint(o, lib.Source()) // @source(discard_fprint)
	lib.Sink(b.String())        // @sink(discard_fprint)
}

func StderrWriteString(c bool) {
	b := &bytes.Buffer{}
	var o io.Writer = b
	if c {
		o = os.Stderr
	}
	_, _ = io.WriteString(o, lib.Source()) // @source(stderr_writestring)
	lib.Sink(b.String())                   // @sink(stderr_writestring)
}

func BuilderWrite(c bool) {
	b := &bytes.Buffer{}
	var o io.Writer = b
	if c {
		o = &strings.Builder{}
	}
	_, _ = o.Write([]byte(lib.Source())) // @source(builder_write)
	lib.Sink(b.String())                 // @sink(builder_write)
}

// both of the objects that the variable may hold are written
func TwoBuffers(c bool) {
	a, b := &bytes.Buffer{}, &bytes.Buffer{}
	var o io.Writer = a
	if c {
		o = b
	}
	fmt.Fprint(o, lib.Source()) // @source(two_buffers)
	lib.Sink(a.String())        // @sink(two_buffers)
	lib.Sink(b.String())        // @sink(two_buffers)
}

type mine struct{ data []byte }

func (m *mine) Write(p []byte) (int, error) {
	m.data = append(m.data, p...)
	return len(p), nil
}

func OwnTypeWrite(c bool) {
	m := &mine{}
	var o io.Writer = m
	if c {
		o = io.Discard
	}
	_, _ = o.Write([]byte(lib.Source())) // @source(own_write)
	lib.Sink(string(m.data))             // @sink(own_write)
}

func OwnTypeFprint(c bool) {
	m := &mine{}
	var o io.Writer = m
	if c {
		o = io.Discard
	}
	fmt.Fprint(o, lib.Source()) // @source(own_fprint)
	lib.Sink(string(m.data))    // @sink(own_fprint)
}

func write(w io.Writer, s string) { fmt.Fprint(w, s) }

func Helper(c bool) {
	b := &bytes.Buffer{}
	var o io.Writer = b
	if c {
		o = io.Discard
	}
	write(o, lib.Source()) // @source(helper)
	lib.Sink(b.String())   // @sink(helper)
}

// the interface is converted to a narrower one (fewer methods) before it is written through
func Narrowed(c bool) {
	b := &bytes.Buffer{}
	var rw io.ReadWriter = b
	var o io.Writer = rw
	if c {
		o = io.Discard
	}
	fmt.Fprint(o, lib.Source()) // @source(narrowed)
	lib.Sink(b.String())        // @sink(narrowed)
}

func Loop(n int) {
	b := &bytes.Buffer{}
	var o io.Writer = io.Discard
	for i := 0; i < n; i++ {
		fmt.Fprint(o, lib.Source()) // @source(loop)
		o = b
	}
	lib.Sink(b.String()) // @sink(loop)
}

func NoBranch() {
	b := &bytes.Buffer{}
	var o io.Writer = b
	fmt.Fprint(o, lib.Source()) // @source(no_branch)
	lib.Sink(b.String())        // @sink(no_branch)
}

func ConcreteType(c bool) {
	b := &bytes.Buffer{}
	o := b
	if c {
		o = &bytes.Buffer{}
	}
	fmt.Fprint(o, lib.Source()) // @source(concrete)
	lib.Sink(b.String())        // @sink(concrete)
}

// a model that fills its argument fills what each branch points to
func Unmarshal(c bool) {
	var a, b string
	var dst any = &a
	if c {
		dst = &b
	}
	_ = json.Unmarshal([]byte(lib.Source()), dst) // @source(unmarshal)
	lib.Sink(a)                                   // @sink(unmarshal)
	lib.Sink(b)                                   // @sink(unmarshal)
}

// a long chain of branches: the first object is as far from the write as there are branches
func Chain(c []bool) {
	b := &bytes.Buffer{}
	var o io.Writer = b
	if c[0] {
		o = io.Discard
	}
	if c[1] {
		o = io.Discard
	}
	if c[2] {
		o = io.Discard
	}
	if c[3] {
		o = io.Discard
	}
	if c[4] {
		o = io.Discard
	}
	if c[5] {
		o = io.Discard
	}
	if c[6] {
		o = io.Discard
	}
	if c[7] {
		o = io.Discard
	}
	if c[8] {
		o = io.Discard
	}
	if c[9] {
		o = io.Discard
	}
	if c[10] {
		o = io.Discard
	}
	if c[11] {
		o = io.Discard
	}
	fmt.Fprint(o, lib.Source()) // @source(chain)
	lib.Sink(b.String())        // @sink(chain)
}

// more objects than a few: each of them is written
func ManyBranches(n int) {
	b0 := &bytes.Buffer{}
	b1 := &bytes.Buffer{}
	b2 := &bytes.Buffer{}
	b3 := &bytes.Buffer{}
	b4 := &bytes.Buffer{}
	b5 := &bytes.Buffer{}
	b6 := &bytes.Buffer{}
	b7 := &bytes.Buffer{}
	b8 := &bytes.Buffer{}
	b9 := &bytes.Buffer{}
	b10 := &bytes.Buffer{}
	b11 := &bytes.Buffer{}
	b12 := &bytes.Buffer{}
	b13 := &bytes.Buffer{}
	b14 := &bytes.Buffer{}
	b15 := &bytes.Buffer{}
	b16 := &bytes.Buffer{}
	b17 := &bytes.Buffer{}
	b18 := &bytes.Buffer{}
	b19 := &bytes.Buffer{}
	var o io.Writer
	switch n {
	case 0:
		o = b0
	case 1:
		o = b1
	case 2:
		o = b2
	case 3:
		o = b3
	case 4:
		o = b4
	case 5:
		o = b5
	case 6:
		o = b6
	case 7:
		o = b7
	case 8:
		o = b8
	case 9:
		o = b9
	case 10:
		o = b10
	case 11:
		o = b11
	case 12:
		o = b12
	case 13:
		o = b13
	case 14:
		o = b14
	case 15:
		o = b15
	case 16:
		o = b16
	case 17:
		o = b17
	case 18:
		o = b18
	default:
		o = b19
	}
	fmt.Fprint(o, lib.Source()) // @source(many)
	lib.Sink(b0.String())       // @sink(many)
	lib.Sink(b19.String())      // @sink(many)
}

type target struct{ n string }

func (*target) M0() {}
func (*target) M1() {}
func (*target) M2() {}
func (*target) M3() {}
func (*target) M4() {}
func (*target) M5() {}
func (*target) M6() {}
func (*target) M7() {}
func (*target) M8() {}

type I0 interface {
	M0()
	M1()
	M2()
	M3()
	M4()
	M5()
	M6()
	M7()
	M8()
}

type I1 interface {
	M0()
	M1()
	M2()
	M3()
	M4()
	M5()
	M6()
	M7()
}

type I2 interface {
	M0()
	M1()
	M2()
	M3()
	M4()
	M5()
	M6()
}

type I3 interface {
	M0()
	M1()
	M2()
	M3()
	M4()
	M5()
}

type I4 interface {
	M0()
	M1()
	M2()
	M3()
	M4()
}

type I5 interface {
	M0()
	M1()
	M2()
	M3()
}

type I6 interface {
	M0()
	M1()
	M2()
}

type I7 interface {
	M0()
	M1()
}

type I8 interface {
	M0()
}

func fill(v any, s string) { v.(*target).n = s }

// however many times the interface is converted, the object stays the one that is written
func ManyConversions() {
	x, y := &target{}, &target{}
	var i0 I0 = x
	var i1 I1 = i0
	var i2 I2 = i1
	var i3 I3 = i2
	var i4 I4 = i3
	var i5 I5 = i4
	var i6 I6 = i5
	var i7 I7 = i6
	var i8 I8 = i7
	_ = json.Unmarshal([]byte(lib.Source()), i8) // @source(converted_model)
	lib.Sink(x.n)                                // @sink(converted_model)
	var j0 I0 = y
	var j1 I1 = j0
	var j2 I2 = j1
	var j3 I3 = j2
	var j4 I4 = j3
	var j5 I5 = j4
	var j6 I6 = j5
	var j7 I7 = j6
	var j8 I8 = j7
	fill(j8, lib.Source()) // @source(converted_callee)
	lib.Sink(y.n)          // @sink(converted_callee)
}

// no finding: only the object of the other branch is written, directly. Nothing is written through the
// variable here: such a write carries what one of its objects holds to the others, as it does through a
// variable of the type *bytes.Buffer.
func OtherBranchOnly(c bool) io.Writer {
	b, other := &bytes.Buffer{}, &bytes.Buffer{}
	var o io.Writer = b
	if c {
		o = other
	}
	fmt.Fprint(other, lib.Source())
	lib.Sink(b.String())
	return o
}

// no finding: what is written is a constant
func Constant(c bool) {
	b := &bytes.Buffer{}
	var o io.Writer = b
	if c {
		o = io.Discard
	}
	fmt.Fprint(o, "fixed")
	_, _ = o.Write([]byte("fixed"))
	write(o, "fixed")
	lib.Sink(b.String())
}

// no finding: the buffer that is read is not one that the variable holds
func UnwrittenBuffer(c bool) {
	b, unwritten := &bytes.Buffer{}, &bytes.Buffer{}
	var o io.Writer = b
	if c {
		o = io.Discard
	}
	fmt.Fprint(o, lib.Source())
	write(o, lib.Source())
	lib.Sink(unwritten.String())
}
