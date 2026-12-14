package main

import (
	"os"
	"runtime"
	"syscall"
)

// maxRSSKB is the largest resident set of a finished child process, in KB (Linux counts Maxrss in KB, macOS in bytes).
func maxRSSKB(ps *os.ProcessState) (int64, bool) {
	if ps == nil {
		return 0, false
	}
	ru, ok := ps.SysUsage().(*syscall.Rusage)
	if !ok || ru == nil {
		return 0, false
	}
	if runtime.GOOS == "darwin" {
		return int64(ru.Maxrss) / 1024, true
	}
	return int64(ru.Maxrss), true
}
