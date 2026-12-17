// Package unreadglobal: a package variable that nothing reads (the shape of internal/abi.escapeSink) is not carried
// in the summary of the function that writes it, and one that some function reads still is.
package unreadglobal

import "example.com/cases/lib"

var unread string // written by Write, read by nobody
var shared string // written by Write, read by Read

// Public is exported: a package outside the analysed code may read it, so it is kept.
var Public string

// taken is read through its address, which Take hands out.
var taken string

// Take hands the address of taken to whoever calls it.
func Take() *string { return &taken }

// Write puts tainted data into all four variables.
func Write() {
	x := lib.Source() // @source(shared)
	unread = x
	shared = x
	Public = x
	taken = x
}

// Read reads the variable that is read: the flow through it stays.
func Read() {
	lib.Sink(shared) // @sink(shared)
}
