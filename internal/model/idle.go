package model

// IdleLine is a line of a user's file that is read and changes nothing.
type IdleLine struct {
	Line     int
	Key, Why string
}
