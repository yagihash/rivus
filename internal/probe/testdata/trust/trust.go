// Package trust has functions that hand their work to example.com/trust/keys.
package trust

import "example.com/trust/keys"

// Set sets and returns the key.
func Set(h keys.Header, key, value string) string {
	h.Set(key, value)
	return key
}

// Keep keeps s.
func Keep(s string) string {
	var k keys.Keeper = &keys.Kept{}
	return k.Keep(s)
}

// Give gives s, by one of two implementations.
func Give(s string, other bool) string {
	var g keys.Giver = &keys.Given{}
	if other {
		g = &keys.Other{}
	}
	return g.Give(s)
}

// Pick calls one of two functions as a value.
func Pick(s string, second bool) string {
	f := keys.First
	if second {
		f = keys.Second
	}
	return f(s)
}

// Bound calls a method value.
func Bound(b keys.Box) string {
	f := b.Get
	return f()
}

// Thunk calls a method expression.
func Thunk(b keys.Box) string {
	f := keys.Box.Get
	return f(b)
}

// BoundPut gives s to a method value.
func BoundPut(b *keys.Box, s string) {
	f := b.Put
	f(s)
}

// Show shows n.
func Show(n keys.Name) {
	_ = n.String()
	keys.Show(n)
}
