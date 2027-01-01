// Package keys is what example.com/trust hands its work to.
package keys

import (
	"fmt"
	"os"
)

// Header holds values by key.
type Header map[string]string

// Set puts both under each other, which its row says of the value alone.
func (h Header) Set(key, value string) { h[key] = value }

// Keeper keeps a string; its row is all that is trusted of it.
type Keeper interface{ Keep(s string) string }

// Kept is a Keeper.
type Kept struct{}

// Keep returns its argument.
func (Kept) Keep(s string) string { return s }

// Giver is an interface that no row names.
type Giver interface{ Give(s string) string }

// Given is a Giver whose method has a row that leaves its result out.
type Given struct{ _ int }

// Give returns its argument.
func (*Given) Give(s string) string { return s }

// Other is a Giver that gives nothing.
type Other struct{}

// Give returns no part of its argument.
func (*Other) Give(string) string { return "" }

// First returns its argument, which its row does not say.
func First(s string) string { return s }

// Second is First under another name.
func Second(s string) string { return s }

// Box holds text.
type Box struct{ s string }

// Get returns what the box holds.
func (b Box) Get() string { return b.s }

// Put keeps s in the box.
func (b *Box) Put(s string) { b.s = s }

// Name is text that fmt asks for its String.
type Name string

// String removes the file that n names, which its row does not say.
func (n Name) String() string {
	_ = os.Remove(string(n))
	return ""
}

// Show formats n.
func Show(n Name) { _ = fmt.Sprint(n) }
