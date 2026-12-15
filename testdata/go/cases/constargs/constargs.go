// Package constargs: a function that uses a parameter as the key of a map is analysed with the constant that a call gives it, so
// that `c.Set("tok", x)` and `c.Get("user")` do not meet (internal/taint/funcspec_const.go). A key that is not a constant, or a
// call with no constant, is any key as before.
package constargs

import "example.com/cases/lib"

type Ctx struct{ m map[string]string }

func (c *Ctx) Set(k, v string)     { c.m[k] = v }
func (c *Ctx) Get(k string) string { return c.m[k] }

// A write under one constant and a read under another: no flow.
func OtherKey() {
	c := &Ctx{m: map[string]string{}}
	c.Set("tok", lib.Source())
	lib.Sink(c.Get("user")) // @sink(none)
}

// The same constant: a flow.
func SameKey() {
	c := &Ctx{m: map[string]string{}}
	c.Set("tok", lib.Source()) // @source(same)
	lib.Sink(c.Get("tok"))     // @sink(same)
}

// The key goes through another function before it is the key of the map.
func (c *Ctx) SetVia(k, v string)     { c.Set(k, v) }
func (c *Ctx) GetVia(k string) string { return c.Get(k) }

func ViaOtherKey() {
	c := &Ctx{m: map[string]string{}}
	c.SetVia("tok", lib.Source())
	lib.Sink(c.GetVia("user")) // @sink(none)
}

func ViaSameKey() {
	c := &Ctx{m: map[string]string{}}
	c.SetVia("tok", lib.Source()) // @source(via)
	lib.Sink(c.GetVia("tok"))     // @sink(via)
}

// A key that is not a constant is any key.
func DynamicKey(k string) {
	c := &Ctx{m: map[string]string{}}
	c.Set(k, lib.Source())  // @source(dyn)
	lib.Sink(c.Get("user")) // @sink(dyn)
}

func DynamicRead(k string) {
	c := &Ctx{m: map[string]string{}}
	c.Set("tok", lib.Source()) // @source(dynr)
	lib.Sink(c.Get(k))         // @sink(dynr)
}
