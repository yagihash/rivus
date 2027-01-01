// Package heavy has functions that reach few functions and one that reaches many.
package heavy

// Light reaches one function besides itself.
func Light(a, b string) string { return shared(a) }

// Keep writes its argument into the receiver.
func (h *Holder) Keep(s string) { h.v = s }

// Holder holds a string.
type Holder struct{ v string }

// Heavy reaches a chain of functions.
func Heavy(s string) string { return one(s) }

func one(s string) string   { return two(s) }
func two(s string) string   { return three(s) }
func three(s string) string { return four(s) }
func four(s string) string  { return shared(s) }

func shared(s string) string { return s }
