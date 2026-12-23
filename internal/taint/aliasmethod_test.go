package taint

import "testing"

// The alias flow of a model of a method counts argN without the receiver (testdata/go/cases/aliasmethod).
func TestAliasOfMethodArgument(t *testing.T) { checkCase(t, "aliasmethod") }
