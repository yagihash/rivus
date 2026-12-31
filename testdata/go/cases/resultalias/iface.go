package resultalias

import "example.com/cases/lib"

// A result of an interface type that was made of a pointer to a struct that holds the object.

type Logs struct{ last string }

type Core interface {
	Write(string)
	Last() string
}

type obs struct{ logs *Logs }

func (c *obs) Write(s string) { c.logs.last = s }

func (c *obs) Last() string { return c.logs.last }

type valObs struct{ logs *Logs }

func (c valObs) Write(s string) { c.logs.last = s }

func (c valObs) Last() string { return c.logs.last }

func observed() (Core, *Logs) {
	o := &Logs{}
	return &obs{logs: o}, o
}

func observedValue() (Core, *Logs) {
	o := &Logs{}
	return valObs{logs: o}, o
}

func observedTwice() (Core, Core) {
	o := &Logs{}
	return &obs{logs: o}, &obs{logs: o}
}

func Observed() {
	c, o := observed()
	c.Write(lib.Source()) // @source(iface)
	lib.Sink(o.last)      // @sink(iface)
}

func OtherObserved() {
	c, _ := observed()
	_, o := observed()
	c.Write(lib.Source())
	lib.Sink(o.last) // @sink(none)
}

func ObservedValue() {
	c, o := observedValue()
	c.Write(lib.Source()) // @source(ifacevalue)
	lib.Sink(o.last)      // @sink(ifacevalue)
}

func ObservedTwice() {
	a, b := observedTwice()
	a.Write(lib.Source()) // @source(ifaces)
	lib.Sink(b.Last())    // @sink(ifaces)
}

// The same written in one function.
func ObservedHere() {
	o := &Logs{}
	var c Core = &obs{logs: o}
	c.Write(lib.Source()) // @source(here)
	lib.Sink(o.last)      // @sink(here)
}

func OtherObservedHere() {
	o, p := &Logs{}, &Logs{}
	var c Core = &obs{logs: o}
	c.Write(lib.Source())
	lib.Sink(p.last) // @sink(none)
}

func use(c Core) { c.Write(lib.Source()) } // @source(ifaceparam)

func WrittenByCallee() {
	c, o := observed()
	use(c)
	lib.Sink(o.last) // @sink(ifaceparam)
}

func ptrAndIface() (*obs, Core) {
	c := &obs{logs: &Logs{}}
	return c, c
}

func SameObject() {
	a, b := ptrAndIface()
	b.Write(lib.Source()) // @source(same)
	lib.Sink(a.logs.last) // @sink(same)
}
