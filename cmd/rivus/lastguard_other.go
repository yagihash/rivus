//go:build !unix

package main

import "os/exec"

// ownSession does nothing: there are no sessions here.
func ownSession(*exec.Cmd) {}
