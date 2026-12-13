// Package constbranch: a branch that a constant decides runs one side only. A function whose name ends in F has a flow, one
// that ends in C has none.
package constbranch

import "example.com/cases/lib"

func FalseC() {
	x := "k"
	if false {
		x = lib.Source()
	}
	lib.SinkAny(x)
}

func FalseElseC() {
	var x string
	if false {
		x = lib.Source()
	} else {
		x = "k"
	}
	lib.SinkAny(x)
}

func TrueF() {
	var x string
	if true {
		x = lib.Source()
	} else {
		x = "k"
	}
	lib.SinkAny(x)
}

func SwitchC() {
	x := "k"
	switch 2 {
	case 1:
		x = lib.Source()
	default:
		x = "k"
	}
	lib.SinkAny(x)
}

func SwitchF() {
	x := "k"
	switch 1 {
	case 1:
		x = lib.Source()
	default:
		x = "k"
	}
	lib.SinkAny(x)
}

// the whole arm is dead: a flow that starts and ends in it is not one
func DeadArmC() {
	if 1 > 2 {
		lib.SinkAny(lib.Source())
	}
}

// the condition is not a constant
func ParamF(c bool) {
	x := "k"
	if c {
		x = lib.Source()
	}
	lib.SinkAny(x)
}

// the condition is a variable that is written again
func VarF() {
	c := false
	c = !c
	x := "k"
	if c {
		x = lib.Source()
	}
	lib.SinkAny(x)
}
