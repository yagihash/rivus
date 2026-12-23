// Package memguard stops a test process that takes too much memory. A path expansion that never ends can take tens of GB before anything else
// notices: macOS has no memory limit per process, and GOMEMLIMIT is only a target. Only tests use it.
//
// The TestMain of a package whose tests run the analysis calls Start. cmd/rivus also builds it into the rivus its tests run, since most of them
// analyze in that child process.
package memguard

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime"
	"runtime/metrics"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// Env raises or lowers the limit: a number of bytes, or a number with KiB, MiB or GiB. A process started by a test inherits it.
	Env = "RIVUS_TEST_MEMLIMIT"
	// ExitCode is the exit code of a process the guard stopped; rivus itself does not use it.
	ExitCode = 99

	defaultLimit = 6 << 30
	// A look does not stop the world and costs under a microsecond. A process can allocate several GB a second, so this bounds how far past
	// the limit it gets to some hundred MB.
	interval = 10 * time.Millisecond
)

// Start looks at the memory once, then every interval in a goroutine. Over the limit it writes the running tests and the stacks of all
// goroutines to stderr and exits with ExitCode.
func Start() {
	limit := uint64(defaultLimit)
	if v := os.Getenv(Env); v != "" {
		n, err := parseSize(v)
		if err != nil {
			fmt.Fprintf(os.Stderr, "memguard: %s: %v\n", Env, err)
			os.Exit(ExitCode)
		}
		limit = n
	}
	check(limit)
	go func() {
		for range time.Tick(interval) {
			check(limit)
		}
	}()
}

func check(limit uint64) {
	// what the runtime holds and has not given back to the system (what GOMEMLIMIT counts)
	s := []metrics.Sample{{Name: "/memory/classes/total:bytes"}, {Name: "/memory/classes/heap/released:bytes"}}
	metrics.Read(s)
	if used := s[0].Value.Uint64() - s[1].Value.Uint64(); used > limit {
		report(os.Stderr, used, limit)
		os.Exit(ExitCode)
	}
}

func report(w io.Writer, used, limit uint64) {
	stacks := allStacks()
	names := strings.Join(runningTests(stacks), " ")
	if names == "" {
		// a rivus started by a test: the test that started it names itself when it fails
		names = "none in this process"
	}
	head := fmt.Sprintf("memguard: %d MiB in use, over the limit of %d MiB (%s); running tests: %s; command: %q\n",
		used>>20, limit>>20, Env, names, os.Args)
	// before and after the stacks, which can be long
	fmt.Fprintf(w, "%s\n%s\n%s", head, stacks, head)
}

func allStacks() []byte {
	for size := 1 << 20; ; size *= 2 {
		buf := make([]byte, size)
		if n := runtime.Stack(buf, true); n < size || size >= 64<<20 {
			return buf[:n]
		}
	}
}

// testFrame is a frame of a test function or of a closure in it, followed by its file.
var testFrame = regexp.MustCompile(`(?m)^[^()\s]*\.((?:Test|Fuzz|Benchmark)[A-Z0-9_]\w*)(?:\.(?:func)?\d+)*\(.*\n\t.*_test\.go:`)

// runningTests names the tests that have a frame in the stacks, without those that wait in t.Parallel.
func runningTests(stacks []byte) []string {
	var names []string
	for _, g := range bytes.Split(stacks, []byte("\n\n")) {
		if bytes.Contains(g, []byte("testing.(*T).Parallel(")) {
			continue
		}
		for _, m := range testFrame.FindAllSubmatch(g, -1) {
			if n := string(m[1]); n != "TestMain" && !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
	}
	slices.Sort(names)
	return names
}

func parseSize(v string) (uint64, error) {
	num, shift := v, 0
	for suffix, s := range map[string]int{"KiB": 10, "MiB": 20, "GiB": 30} {
		if n, ok := strings.CutSuffix(v, suffix); ok {
			num, shift = n, s
		}
	}
	n, err := strconv.ParseUint(num, 10, 64)
	if err != nil || n == 0 || n > ^uint64(0)>>shift {
		return 0, fmt.Errorf("%q is not a size (a number of bytes, or with KiB, MiB or GiB)", v)
	}
	return n << shift, nil
}
