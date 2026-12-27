package model

// IdleLine is a line of a user's file that is read and changes nothing.
type IdleLine struct {
	Line     int
	Key, Why string
	// PackNotLoadedFor is the function, type or field of an `extend` that is not applied because the pack that has its row
	// is not loaded, or "". Which packs are loaded is known only once the program is read.
	PackNotLoadedFor string
}
