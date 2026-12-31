// Package getteralias: a function that returns a pointer held in a field of its parameter hands back that object, not a copy: what is
// written through the result is read by the next call. A call of more than one implementation is
// not followed (a parameter returned as it is: the case retparam; more shapes of an element: the case elemret).
package getteralias

import "example.com/cases/lib"

type leaf struct{ v string }

type mid struct{ l, r *leaf }

type reg struct {
	m    *mid
	l, r *leaf
	in   leaf
	list []*leaf
}

func (g *reg) left() *leaf { return g.l }

func (g *reg) right() *leaf { return g.r }

func (g *reg) inner() *leaf { return &g.in }

func (g *reg) middle() *mid { return g.m }

func (m *mid) left() *leaf { return m.l }

func (m *mid) right() *leaf { return m.r }

func (g *reg) deep() *leaf { return g.middle().left() }

func (g *reg) first() *leaf { return g.list[0] }

func leftOf(g *reg) *leaf { return g.l }

func newReg() *reg {
	return &reg{m: &mid{l: &leaf{}, r: &leaf{}}, l: &leaf{}, r: &leaf{}, list: []*leaf{{}}}
}

var (
	one, two, three, four, five, six = newReg(), newReg(), newReg(), newReg(), newReg(), newReg()

	seven = &reg{l: &leaf{}, r: &leaf{}}
)

func get() *reg { return seven }

func Method() {
	one.left().v = lib.Source() // @source(method)
	lib.Sink(one.left().v)      // @sink(method)
	lib.Sink(one.right().v)     // @sink(none)
}

func Function() {
	leftOf(two).v = lib.Source() // @source(func)
	lib.Sink(two.l.v)            // @sink(func)
	lib.Sink(two.r.v)            // @sink(none)
}

func Address() {
	three.inner().v = lib.Source() // @source(address)
	lib.Sink(three.in.v)           // @sink(address)
}

func TwoLevels() {
	four.middle().left().v = lib.Source() // @source(levels)
	lib.Sink(four.m.l.v)                  // @sink(levels)
	lib.Sink(four.middle().right().v)     // @sink(none)
}

func Deep() {
	five.deep().v = lib.Source() // @source(deep)
	lib.Sink(five.m.l.v)         // @sink(deep)
	lib.Sink(five.m.r.v)         // @sink(none)
}

func Local() {
	g := newReg()
	g.left().v = lib.Source() // @source(local)
	lib.Sink(g.left().v)      // @sink(local)
	lib.Sink(g.right().v)     // @sink(none)
}

// The object is made in the initializer of the global, and another function returns the global.
func Initialized() {
	get().left().v = lib.Source() // @source(init)
	lib.Sink(get().left().v)      // @sink(init)
	lib.Sink(get().right().v)     // @sink(none)
}

func second(x, y *mid) *leaf { return y.l }

// Through a function value the field is of the argument, not of the one before it.
func FuncValue() {
	x, y := &mid{l: &leaf{}}, &mid{l: &leaf{}}
	f := second
	f(x, y).v = lib.Source() // @source(funcvalue)
	lib.Sink(y.l.v)          // @sink(funcvalue)
	lib.Sink(x.l.v)          // @sink(none)
}

func Element() {
	six.first().v = lib.Source() // @source(element)
	lib.Sink(six.list[0].v)      // @sink(element)
	lib.Sink(six.l.v)            // @sink(none)
}
