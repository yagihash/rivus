// Package lib has a type error: nothing in it is built.
package lib

func Broken() int {
	return "not an int"
}
