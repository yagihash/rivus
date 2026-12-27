// Package depcall calls the function values it is given, in the forms that TestDepCalledCapture asks about. Each form that
// is told apart has a function of its own, as the note on a dependency's function is one for all the places that call it.
package depcall

// Called where it is given.

func DirectSrc(fn func() string) string   { return fn() }
func DirectConst(fn func() string) string { return fn() }
func DirectNone(fn func() string) string  { return fn() }
func DirectParam(fn func() string) string { return fn() }
func DirectDrop(fn func() string) string  { return fn() }

// Passed to another function, which calls it.

func PassedSrc(fn func() string) string   { return call(fn) }
func PassedConst(fn func() string) string { return call(fn) }
func PassedNone(fn func() string) string  { return call(fn) }

func call(f func() string) string { return f() }

// Captured by a closure that is passed on.

func WrappedSrc(fn func() string) string   { return call(func() string { return fn() }) }
func WrappedConst(fn func() string) string { return call(func() string { return fn() }) }
func WrappedNone(fn func() string) string  { return call(func() string { return fn() }) }

// Captured by a closure that is stored: nothing here calls it.

var kept func() string

func KeptSrc(fn func() string) { kept = func() string { return fn() } }

// Fill takes the value out through a pointer.
func Fill(fn func(*string)) string {
	var s string
	fn(&s)
	return s
}

// Each takes nothing out of what it calls.
func Each(fn func() string) { fn() }

// Hooks holds what Held is given beside the function it calls.
type Hooks struct {
	Name string
	Run  func() string
}

// Held calls a function held beside a value that is in no closure.
func Held(h Hooks) string { return h.Run() }

// Rowed has a row of the model, which answers for it.
func Rowed(fn func() string) string { return fn() }

// An option that the library makes and reads.

type Cfg struct{ V string }
type Opt func(*Cfg)

func With(s string) Opt { return func(c *Cfg) { c.V = s } }

func New(opts ...Opt) *Cfg {
	c := &Cfg{}
	for _, o := range opts {
		o(c)
	}
	return c
}
