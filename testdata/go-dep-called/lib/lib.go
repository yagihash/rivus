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

// Given by the project to a function of its own, which passes it here.

func ForwardSrc(fn func() string) string   { return fn() }
func ForwardConst(fn func() string) string { return fn() }

// Called in a closure of the library: on another goroutine, deferred, or where it is made.

func GoSrc(fn func() string) string {
	ch := make(chan string)
	go func() { ch <- fn() }()
	return <-ch
}

func DeferSrc(fn func() string) (s string) {
	defer func() { s = fn() }()
	return
}

func InnerSrc(fn func() string) (s string) {
	func() { s = fn() }()
	return
}

func InnerConst(fn func() string) (s string) {
	func() { s = fn() }()
	return
}

// Held by a closure of the library that does not call it.
func InnerIdle(fn func() string) (ok bool) {
	func() { ok = fn != nil }()
	return
}

// An option that keeps a function, which the constructor calls.

type Hooked struct {
	hook, idle func() string
}
type HookOpt func(*Hooked)

func WithHook(f func() string) HookOpt      { return func(h *Hooked) { h.hook = f } }
func WithHookConst(f func() string) HookOpt { return func(h *Hooked) { h.hook = f } }

// WithIdle keeps a function that nothing calls.
func WithIdle(f func() string) HookOpt { return func(h *Hooked) { h.idle = f } }

func NewHooked(opts ...HookOpt) string {
	h := &Hooked{}
	for _, o := range opts {
		o(h)
	}
	return h.hook()
}

// Kept in a variable of the package, and called by another function.

var registry []func() string

func Register(f func() string) { registry = append(registry, f) }

func Fire() (s string) {
	for _, f := range registry {
		s += f()
	}
	return s
}

var byName = map[string]func() string{}

func Name(n string, f func() string) { byName[n] = f }

func Call(n string) string { return byName[n]() }

// A struct that holds functions, kept in a field whose value is called from.

type Data struct{ Run func() string }

type box struct{ data *Data }

var shared = &box{}

func Put(d *Data) { shared.data = d }

func FirePut() string { return shared.data.Run() }
