package main

import (
	"os"
	"runtime"
	"strconv"
)

// rivusProcs is the GOMAXPROCS that every rivus child gets (0: it keeps the one of the environment). A measurement analyses `workers` fixtures at once and
// rivus itself starts one thread per CPU for its garbage collector and its own workers: with 4 workers on 4 CPUs that is 16 busy threads on 4 CPUs, and
// the measured time was spent in the spinning of the scheduler and in the collector (nest, Go: 51 s of CPU against 31 s for the same rows with one thread
// each, the rows byte for byte the same). Each child gets its share of the CPUs; the result does not depend on it.
var rivusProcs int

// shareCPUs sets rivusProcs for a measurement that analyses workers fixtures at once. A GOMAXPROCS in the environment wins, and so does a single worker
// (it may use all the CPUs).
func shareCPUs(workers int) {
	rivusProcs = 0
	if _, set := os.LookupEnv("GOMAXPROCS"); set || workers <= 1 {
		return
	}
	rivusProcs = max(1, runtime.NumCPU()/workers)
}

// rivusEnv is the environment of a rivus child: the one of this process, with the share of the CPUs when there is one.
func rivusEnv() []string {
	if rivusProcs <= 0 {
		return nil // nil: the child inherits the environment
	}
	return append(os.Environ(), "GOMAXPROCS="+strconv.Itoa(rivusProcs))
}
