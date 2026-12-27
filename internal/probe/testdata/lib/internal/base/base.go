// Package base holds what package lib embeds.
package base

// Named is embedded in a type of lib.
type Named struct{ name string }

// SetName writes the receiver.
func (n *Named) SetName(s string) { n.name = s }
