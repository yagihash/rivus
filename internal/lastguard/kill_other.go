//go:build !darwin && !linux

package lastguard

// killChildren does nothing here: the processes of the system are not listed.
func killChildren() {}
