package main

import (
	"os"
	"runtime"
	"slices"
	"strconv"
	"testing"
)

func TestShareCPUs(t *testing.T) {
	t.Cleanup(func() { rivusProcs = 0 })
	os.Unsetenv("GOMAXPROCS")
	t.Setenv("GOMAXPROCS", "") // restored at the end; unset again below for the cases that need none
	os.Unsetenv("GOMAXPROCS")

	shareCPUs(1)
	if rivusEnv() != nil {
		t.Errorf("one worker: the child keeps the environment, got %v", rivusEnv())
	}
	shareCPUs(runtime.NumCPU() * 2)
	if !slices.Contains(rivusEnv(), "GOMAXPROCS=1") {
		t.Errorf("more workers than CPUs: one thread each, got no GOMAXPROCS=1")
	}
	shareCPUs(1 << 20)
	if rivusProcs != 1 {
		t.Errorf("rivusProcs = %d, want 1 (never 0)", rivusProcs)
	}
	if w := 2; runtime.NumCPU() >= 4 {
		shareCPUs(w)
		if want := "GOMAXPROCS=" + strconv.Itoa(runtime.NumCPU()/w); !slices.Contains(rivusEnv(), want) {
			t.Errorf("want %s in the environment of the child", want)
		}
	}
	t.Setenv("GOMAXPROCS", "7")
	shareCPUs(4)
	if rivusEnv() != nil {
		t.Errorf("a GOMAXPROCS of the environment wins, got %v", rivusEnv())
	}
}
