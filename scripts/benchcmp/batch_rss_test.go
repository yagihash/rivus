package main

import (
	"os/exec"
	"testing"
)

func TestMaxRSSKB(t *testing.T) {
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	kb, ok := maxRSSKB(cmd.ProcessState)
	if !ok || kb <= 0 {
		t.Errorf("maxRSSKB of a finished child = %d, %v; want a positive value and true", kb, ok)
	}
	if kb, ok := maxRSSKB(nil); ok || kb != 0 {
		t.Errorf("maxRSSKB(nil) = %d, %v; want 0, false", kb, ok)
	}
}
