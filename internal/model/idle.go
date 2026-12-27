package model

// IdleLine is a line of a user's file that is read and changes nothing.
type IdleLine struct {
	Line     int
	Key, Why string
	// UnusedLibraryOf is the function, type or field of an `extend` that is not applied because the program does not use
	// its library, or "". It is known only once the program is read.
	UnusedLibraryOf string
}
