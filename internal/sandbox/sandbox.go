//go:build darwin || linux

// Package sandbox runs a program under the sandbox of the system: Seatbelt (sandbox-exec) on macOS (seatbelt_darwin.go), Landlock and
// seccomp on Linux (landlock_linux.go). See.
//
// What is not here: nothing is run on the host when the sandbox cannot be made (Run returns ErrUnavailable): there is no
// way to ask for "the sandbox if there is one".
package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"time"
)

// ErrUnavailable says that the sandbox cannot be used on this machine (on macOS: sandbox-exec is not there, or the profile is not
// accepted; on Linux: Landlock or seccomp is not there or is turned off): nothing was run.
var ErrUnavailable = errors.New("the sandbox of this system is not available")

// Spec is a program to run and what it may touch.
type Spec struct {
	// Argv is the program and its arguments (an absolute path for the program).
	Argv []string
	// Dir is the working directory (it must be readable).
	Dir string
	// Env is the whole environment of the program: nothing is taken from the environment of the caller.
	Env []string
	// Read are the directories (subpaths) that may be read, Exec the ones that programs may be run from (they are read too),
	// Write the ones that may be written (and read).
	Read, Exec, Write []string
	// ExecFiles are programs that may be run, each by its path (a file, not a directory): the way to allow the few programs a build
	// needs without allowing everything in /usr/bin (osascript, security, curl, ssh ... are there).
	ExecFiles []string
	// ReadFiles are single files that may be read, each by its path: the manifests above the project (cargo looks for a workspace in
	// every directory above it, and stops with an error when it is not allowed to read one that is there).
	ReadFiles []string
	// Network allows the network (the fetch stage: cargo gets the sources of the dependencies, and resolves names itself): the
	// outgoing connections, and the services of the system that name resolution and TLS need (NetworkMach). The extraction never has it.
	Network bool
	// NetworkMach are the mach services that are allowed with the network (what the spike found that name resolution and TLS need).
	NetworkMach []string
	// ProxyPort, when not 0, is the one TCP port on the loopback that the program may connect to (the proxy of the fetch).
	// 0: no network at all.
	ProxyPort int
	// Timeout stops the program (and its process group) after this time. 0: no limit.
	Timeout time.Duration
	// MaxOutput is the most bytes of standard output that are kept; over it, the program is stopped. 0: no limit.
	MaxOutput int64
	// Stdout, when it is set, gets the standard output as it is written (the limit MaxOutput counts it too), and
	// Result.Stdout is nil: the caller that reads a long output does not have it all in memory.
	Stdout io.Writer
}

// Result is what a run gave.
type Result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
	// TimedOut and OutputTooBig say why the program was stopped.
	TimedOut, OutputTooBig bool
	// Cancelled says that the context of the caller was cancelled (not its deadline: that is TimedOut) and the program was stopped.
	Cancelled bool
	// MayHaveLeftProcesses is always true: a program that starts a process in a session of its own (setsid, a double fork)
	// leaves the process group that is killed at the end, and nothing here looks for it (rivus does not send a signal to a process
	// outside the group it started: the way of finding one that is not a mistake was tried and it killed other processes of the
	// user). The caller says so to the user. A process that is left is still under the sandbox.
	MayHaveLeftProcesses bool
	// Warnings are things that the caller says to the user about this run (a kernel that cannot close something, for example).
	Warnings []string
	// AttributeChanges are the calls that change the mode, owner, times or extended attributes of a file outside the places that the run may write, and that were
	// refused (Linux: Landlock does not stop them, so rivus does them for the program, and only for the files inside): "chmod /home/u/.ssh/id_rsa". More than a few hundred are cut.
	AttributeChanges []string
}

// real resolves the symbolic links of a path: the sandbox matches the real path (/tmp is /private/tmp).
func real(p string) string {
	// a relative path is relative to the directory of the caller: the program runs in another one (Spec.Dir), and the paths are opened there
	if !filepath.IsAbs(p) {
		if a, err := filepath.Abs(p); err == nil {
			p = a
		}
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

// limitWriter keeps at most left bytes; at the first byte over, it closes over (and drops the rest).
type limitWriter struct {
	w    io.Writer
	left int64 // 0: no limit
	over chan struct{}
	n    int64
	done bool

	mu     sync.Mutex
	err    error         // the first error of w: the output could not be kept
	failed chan struct{} // closed at the first error of w (supervise stops the program: one that ignores SIGPIPE would go on)
}

// writeErr is the first error that the writer that keeps the output gave (nil: none).
func (l *limitWriter) writeErr() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

// write passes p on to the writer, and keeps its error: os/exec stops the copy at the first one, the program ends by SIGPIPE and Wait says how it
// ended, not why, so the error would be lost.
func (l *limitWriter) write(p []byte) (int, error) {
	n, err := l.w.Write(p)
	if err != nil {
		l.mu.Lock()
		if l.err == nil {
			l.err = err
			close(l.failed)
		}
		l.mu.Unlock()
	}
	return n, err
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.left == 0 {
		return l.write(p)
	}
	if l.n+int64(len(p)) > l.left {
		if !l.done {
			l.done = true
			close(l.over)
		}
		return len(p), nil
	}
	l.n += int64(len(p))
	return l.write(p)
}

// stderrKept is how much of the start and how much of the end of the standard error of a run is kept.
const stderrKept = 1 << 20

// endsWriter keeps the first and the last max bytes of what is written, and counts what it leaves out between them. The
// end is what a program says last (the error of a build, the line of stats of an extractor).
type endsWriter struct {
	max        int
	head, tail []byte
	left       int64
}

func (w *endsWriter) Write(p []byte) (int, error) {
	n := len(p)
	k := min(w.max-len(w.head), len(p))
	w.head = append(w.head, p[:k]...)
	w.tail = append(w.tail, p[k:]...)
	// cut only when it has grown to twice its size, so that the bytes are not moved on every write
	if len(w.tail) > 2*w.max {
		w.cut()
	}
	return n, nil
}

func (w *endsWriter) cut() {
	if over := len(w.tail) - w.max; over > 0 {
		w.left += int64(over)
		w.tail = w.tail[:copy(w.tail, w.tail[over:])]
	}
}

// Bytes is all that was written when it fits, or else the two ends with a line between them that says what is not there.
func (w *endsWriter) Bytes() []byte {
	w.cut()
	out := slices.Clone(w.head)
	if w.left > 0 {
		out = fmt.Appendf(out, "\n[rivus: %d bytes of the standard error are left out]\n", w.left)
	}
	return append(out, w.tail...)
}

// waitDelay is how long the output of a program that has ended is read while another process holds it open.
const waitDelay = time.Second

// supervise runs cmd (its path and arguments are the caller's: the program, or the helper that makes the sandbox and then runs the program) in a
// session and a process group of its own, with the limits of s, and says how it ended. afterStart, when it is not nil, is called once the process
// has started. Only the group that this run started is killed: nothing is looked for outside it.
func supervise(ctx context.Context, s Spec, cmd *exec.Cmd, afterStart func()) (*Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var cancel context.CancelFunc
	if s.Timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, s.Timeout)
		defer cancel()
	}
	cmd.Dir = s.Dir
	cmd.Env = s.Env
	cmd.Stdin = nil // /dev/null
	// a session of its own: no controlling terminal, and the group is the program and what it starts
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	var stdout bytes.Buffer
	stderr := &endsWriter{max: stderrKept}
	var out io.Writer = &stdout
	if s.Stdout != nil {
		out = s.Stdout
	}
	lw := &limitWriter{w: out, left: s.MaxOutput, over: make(chan struct{}), failed: make(chan struct{})}
	cmd.Stdout = lw
	cmd.Stderr = stderr
	// a process that left the group (setsid) and keeps the output open must not hold Wait for ever: after the program has ended, the
	// pipes are closed after this time (the output may be cut: Wait says exec.ErrWaitDelay)
	cmd.WaitDelay = waitDelay
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	if afterStart != nil {
		afterStart()
	}
	pgid := cmd.Process.Pid
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	res := &Result{}
	var werr error
	select {
	case werr = <-done:
	case <-ctx.Done():
		select {
		case werr = <-done:
			// the program had ended already: its group is not signalled twice, and it is not said to have been stopped
		default:
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				res.TimedOut = true
			} else {
				res.Cancelled = true
			}
			// before Wait returns: the leader is not reaped yet (or only just), so that the group id is still ours
			syscall.Kill(-pgid, syscall.SIGKILL)
			werr = <-done
		}
	case <-lw.over:
		res.OutputTooBig = true
		syscall.Kill(-pgid, syscall.SIGKILL)
		werr = <-done
	case <-lw.failed:
		syscall.Kill(-pgid, syscall.SIGKILL)
		werr = <-done
	}
	// what is left of the group is killed whatever the way the program ended.
	syscall.Kill(-pgid, syscall.SIGKILL)
	res.MayHaveLeftProcesses = true
	// The output was over the limit, also when the program ended at the same moment (select took the end): the output is cut, and is said so.
	select {
	case <-lw.over:
		res.OutputTooBig = true
	default:
	}
	res.Stderr = stderr.Bytes()
	if s.Stdout == nil {
		res.Stdout = stdout.Bytes()
	}
	if errors.Is(werr, exec.ErrWaitDelay) {
		res.Warnings = append(res.Warnings, "a process that the program started kept its output open after the program ended, and the output was closed: it may be cut")
		werr = nil
	}
	if err := lw.writeErr(); err != nil {
		// the output could not be kept (a spill that is full): the program ended by SIGPIPE or was stopped, and what it wrote is cut
		return res, fmt.Errorf("sandbox: the output of the program could not be written: %w", err)
	}
	if ee, ok := werr.(*exec.ExitError); ok {
		res.ExitCode = ee.ExitCode()
	} else if werr != nil {
		return res, werr
	}
	return res, nil
}
