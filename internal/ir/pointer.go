package ir

import "strings"

// Pointee is the type that a pointer type points to, and false for a type that is not a pointer. A pointer is written "*" and
// the type it points to.
func (t TypeID) Pointee() (TypeID, bool) {
	p, ok := strings.CutPrefix(string(t), "*")
	return TypeID(p), ok
}
