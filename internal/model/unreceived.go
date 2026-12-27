package model

// UnreceivedLabel is a label of a `used_as` in a user's file that no rule takes, so that the use makes no sink.
type UnreceivedLabel struct {
	Label string
	Line  int
}
