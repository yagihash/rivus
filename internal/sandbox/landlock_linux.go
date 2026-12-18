//go:build linux

// The sandbox of Linux: Landlock (the files, and the TCP ports) and seccomp (the sockets, and the system calls that go round Landlock),
// with no new privileges. The types and the supervision are in sandbox.go.
//
// How it is made. Landlock and seccomp apply to the process that asks for them and to what it starts, and they cannot be taken off. So a
// run starts rivus itself again as a helper (argv[0] is helperName; init below takes it before main): the helper reads what is allowed from a
// pipe, closes itself in, and then execs the program. Nothing of the project runs before the helper has closed itself in, and when it could not
// (no Landlock, no seccomp, a kernel too old for what was asked) it says so on a second pipe and the program is not run (ErrUnavailable).
package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// helperName is argv[0] of the helper. A program that is not the helper never has it.
const helperName = "rivus-sandbox-helper"

// the file descriptors that the helper gets: the configuration to read, and the pipe that says why it could not close itself in.
const (
	fdConfig = 3
	fdStatus = 4
	fdNotify = 5 // a socket: the helper sends the descriptor of the notifications over it (or closes it when there is none)
)

// How the network is allowed.
const (
	netNone  = iota // no sockets at all
	netProxy        // TCP to one port
	netOpen         // everything (the fetch stage)
)

// helperConfig is what the helper is told: the paths are real paths (symbolic links resolved) of the caller.
type helperConfig struct {
	// Path is the program (a real path), Argv its arguments (Argv[0] as the caller gave it)
	Path                 string
	Argv, Env            []string
	Read, Exec, Write    []string
	ExecFiles, ReadFiles []string
	// what the system may or may not have (the loaders, /dev, the files of name resolution): a path that cannot be opened is left out, with no word. The
	// paths above are the ones that the caller named: one that is not there is left out (the caller names places that a system may not have), but one that
	// cannot be opened for another reason is an error, and is said.
	SoftRead, SoftWrite, SoftExecFiles, SoftReadFiles []string
	Net                                               int
	ProxyPort                                         int
	// Notify: the calls that change the attributes of files are handed to the parent (notify.go). The limits are the ones of resources (0: none).
	Notify             bool
	NProc, Data, Fsize uint64
}

func init() {
	if len(os.Args) > 0 && os.Args[0] == helperName {
		helperMain()
	}
}

// ----- the parent -----

// Run runs the program under the sandbox and waits for it.
func Run(ctx context.Context, s Spec) (*Result, error) {
	if len(s.Argv) == 0 || !filepath.IsAbs(s.Argv[0]) {
		return nil, fmt.Errorf("sandbox: the program must be an absolute path: %v", s.Argv)
	}
	self, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("%w: cannot find rivus itself to make the helper: %v", ErrUnavailable, err)
	}
	cfg := helperConfig{Path: real(s.Argv[0]), Argv: append([]string(nil), s.Argv...), Env: s.Env, Net: netNone, ProxyPort: s.ProxyPort}
	for _, d := range s.Read {
		cfg.Read = append(cfg.Read, real(d))
	}
	for _, d := range s.Exec {
		cfg.Exec = append(cfg.Exec, real(d))
	}
	for _, d := range s.Write {
		cfg.Write = append(cfg.Write, real(d))
	}
	for _, f := range append(append([]string(nil), s.ExecFiles...), cfg.Path) {
		cfg.ExecFiles = append(cfg.ExecFiles, real(f))
	}
	for _, f := range s.ReadFiles {
		cfg.ReadFiles = append(cfg.ReadFiles, real(f))
	}
	switch {
	case s.Network:
		cfg.Net = netOpen
	case s.ProxyPort != 0:
		cfg.Net = netProxy
	}
	cfg.addBaseline()
	cfg.Notify = !s.Network
	cfg.setLimits()
	data, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	cfgR, cfgW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer cfgR.Close()
	stR, stW, err := os.Pipe()
	if err != nil {
		cfgW.Close()
		return nil, err
	}
	defer stR.Close()
	// the attributes of files are watched when what runs is the code of the project (not the fetch of the dependencies, which writes the CARGO_HOME)
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		cfgW.Close()
		stW.Close()
		return nil, err
	}
	childEnd := os.NewFile(uintptr(pair[1]), "notify")
	cmd := &exec.Cmd{Path: self, Args: []string{helperName}, ExtraFiles: []*os.File{cfgR, stW, childEnd}}
	// the helper itself needs nothing from the environment; the program gets s.Env from the configuration
	var msg bytes.Buffer
	msgDone := make(chan struct{})
	// the places where a change of attributes is done for the program: its work directories, and only them. Not /dev/null, which the baseline lets it write: that is a
	// device of the host, and when rivus is run as root the mode of it could be changed (and every other user of the machine would fail to open it)
	watcher := newAttrWatcher(cfg.Write)
	watched := make(chan struct{})
	finished := make(chan struct{})
	res, err := supervise(ctx, s, cmd, func() {
		childEnd.Close() // only the helper holds that end now
		cfgR.Close()     // and the read end of the configuration: when the helper is gone before it has read it, the write below ends with an error instead of waiting for ever
		go func() { watcher.receive(pair[0], finished); close(watched) }()
		stW.Close() // only the helper holds the write end now (it is closed on exec)
		go func() { io.Copy(&msg, io.LimitReader(stR, 1<<16)); close(msgDone) }()
		go func() { cfgW.Write(data); cfgW.Close() }()
	})
	close(finished)
	if err != nil && res == nil {
		cfgW.Close()
		stW.Close()
		childEnd.Close()
		unix.Close(pair[0])
		return nil, err
	}
	select {
	case <-watched:
	case <-time.After(5 * time.Second):
	}
	// (msg is read only when the copy is over: after the time, the goroutine may still be writing to it, and nothing was said)
	select {
	case <-msgDone:
		if m := strings.TrimSpace(msg.String()); m != "" {
			return nil, helperFailure(m)
		}
	case <-time.After(5 * time.Second):
	}
	if res != nil {
		// (appended: supervise has put its own warnings there, such as the output that was closed while another process held it open)
		_, abiWarnings := abiPolicy(ABI())
		res.Warnings = append(res.Warnings, abiWarnings...)
		res.Warnings = append(res.Warnings, watcher.warnings()...)
		res.AttributeChanges = watcher.changes()
	}
	return res, err
}

// helperFailure turns what the helper said into an error: only "the sandbox could not be made" is ErrUnavailable (the caller says that nothing was run
// because there is no sandbox, and points to -unsafe-host-exec); the other two are not that.
func helperFailure(m string) error {
	kind, why, _ := strings.Cut(m, ": ")
	switch kind {
	case failUnavailable:
		return fmt.Errorf("%w: %s", ErrUnavailable, why)
	case failPath:
		return fmt.Errorf("the sandbox was not given a usable path (nothing was run): %s", why)
	case failExec:
		return fmt.Errorf("the program could not be started under the sandbox: %s", why)
	}
	return fmt.Errorf("%w: %s", ErrUnavailable, m)
}

// addBaseline adds what every program needs to start on Linux, with its reason beside it.
func (c *helperConfig) addBaseline() {
	// the libraries of the system: every dynamically linked program reads them. They are READ, not run from: a program may be run only when it is named
	// (the programs of a system can be under /usr/lib too: the Rust coreutils of Ubuntu are in /usr/lib/cargo/bin).
	for _, d := range []string{"/lib", "/lib64", "/usr/lib", "/usr/lib64"} {
		c.SoftRead = append(c.SoftRead, real(d))
	}
	// the dynamic loader is the one thing that the kernel runs for every dynamically linked program: it is run by its path, and only it
	c.SoftExecFiles = append(c.SoftExecFiles, loaders()...)
	// /dev/null and the sources of random numbers: the programs write to the one and read from the others
	c.SoftWrite = append(c.SoftWrite, "/dev/null")
	c.SoftReadFiles = append(c.SoftReadFiles, "/dev/zero", "/dev/urandom", "/dev/random", "/etc/ld.so.cache")
	if c.Net == netOpen {
		// name resolution and TLS of the fetch stage
		for _, f := range []string{"/etc/resolv.conf", "/etc/hosts", "/etc/nsswitch.conf", "/etc/host.conf", "/etc/gai.conf"} {
			c.SoftReadFiles = append(c.SoftReadFiles, real(f))
		}
		for _, d := range []string{"/etc/ssl", "/etc/ca-certificates", "/etc/pki", "/usr/share/ca-certificates"} {
			c.SoftRead = append(c.SoftRead, real(d))
		}
	}
}

// loaders are the dynamic loaders of the system (real paths).
func loaders() []string {
	var out []string
	for _, g := range []string{"/lib64/ld-linux-*.so.*", "/lib/ld-linux-*.so.*", "/lib/*/ld-linux-*.so.*", "/usr/lib/*/ld-linux-*.so.*", "/usr/lib64/ld-linux-*.so.*", "/lib/ld-musl-*.so.*", "/usr/lib/ld-musl-*.so.*"} {
		ms, _ := filepath.Glob(g)
		for _, m := range ms {
			out = append(out, real(m))
		}
	}
	return out
}

// Available says whether the sandbox can be made on this machine: Landlock and seccomp are there and accept what a run asks for (a
// program that does nothing is run under it once). A caller asks before it runs the code of a project, and never takes what
// the project's program writes to its standard error for an answer.
func Available() error {
	truePath, err := exec.LookPath("true")
	if err != nil {
		truePath = "/usr/bin/true"
	}
	truePath, _ = filepath.Abs(truePath)
	res, err := Run(context.Background(), Spec{Argv: []string{truePath}, Dir: "/", Env: []string{"PATH=/usr/bin:/bin"}, Timeout: 30 * time.Second})
	if err != nil {
		return err
	}
	if res.ExitCode != 0 {
		return fmt.Errorf("%w: the sandbox of a run was not accepted (a program that does nothing exited %d): %s", ErrUnavailable, res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	return nil
}

// ABI says which version of Landlock this kernel has (0: none, or it is turned off). In a test binary, RIVUS_SBX_FAKE_ABI=N makes it say N when
// that is less: the sandbox then does not handle the rights that a kernel of that version does not know, which is what an old kernel does (the tests
// of what an old kernel cannot close run on a new one). A program that is not a test binary does not look at it.
func ABI() int {
	v, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, 0, 0, unix.LANDLOCK_CREATE_RULESET_VERSION)
	if errno != 0 {
		return 0
	}
	abi := int(v)
	if testing.Testing() {
		if f, err := strconv.Atoi(os.Getenv("RIVUS_SBX_FAKE_ABI")); err == nil && f >= 0 && f < abi {
			return f
		}
	}
	return abi
}

// ----- the helper -----

// The way that the helper says it did not run the program (on the status pipe; nothing at all is the answer "it did"): the kind, a colon, a reason.
const (
	failUnavailable = "unavailable" // the sandbox could not be made: nothing was run
	failPath        = "path"        // a path that the caller named could not be used: nothing was run
	failExec        = "exec"        // the sandbox was made and the program could not be started (it is not there, it may not be run)
)

// fail says why the program was not run, on the status pipe, and ends. Nothing of the project has run.
func fail(kind, format string, a ...any) {
	st := os.NewFile(fdStatus, "status")
	fmt.Fprintf(st, kind+": "+format, a...)
	st.Close()
	os.Exit(125)
}

func helperMain() {
	// the state of Landlock and seccomp belongs to the thread: the thread that closes itself in is the one that execs
	runtime.LockOSThread()
	unix.CloseOnExec(fdConfig)
	unix.CloseOnExec(fdStatus)
	unix.CloseOnExec(fdNotify)
	var cfg helperConfig
	cf := os.NewFile(fdConfig, "config")
	if err := json.NewDecoder(cf).Decode(&cfg); err != nil {
		fail(failUnavailable, "reading what the sandbox is to allow: %v", err)
	}
	cf.Close()
	if err := closeIn(&cfg); err != nil {
		if pe, ok := err.(*pathError); ok {
			fail(failPath, "%v", pe)
		}
		fail(failUnavailable, "%v", err)
	}
	// What the process that started rivus left open is not for the program: Landlock and seccomp do not stop the use of a descriptor that is already open (a
	// socket, a file opened for writing). The descriptors from 6 on are marked close-on-exec (not closed: the runtime of this helper has some of its own, which it still
	// uses until the exec). 0, 1 and 2 are the program's; 3, 4 and 5 are ours and are close-on-exec already.
	if err := unix.CloseRange(6, ^uint(0), unix.CLOSE_RANGE_CLOEXEC); err != nil {
		fail(failUnavailable, "the descriptors that the process which started rivus left open cannot be marked close-on-exec (close_range: %v)", err)
	}
	// from here on, the program is what runs; the status pipe is closed by the exec (it was made CLOEXEC), which is the answer "all well"
	if err := syscall.Exec(cfg.Path, cfg.Argv, cfg.Env); err != nil {
		fail(failExec, "%s: %v", cfg.Path, err)
	}
}

// closeIn makes this thread unable to do what the sandbox forbids.
func closeIn(cfg *helperConfig) error {
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return fmt.Errorf("no_new_privs: %v", err)
	}
	if err := dropCapabilities(); err != nil {
		return err
	}
	if err := cfg.limit(); err != nil {
		return err
	}
	if err := landlock(cfg); err != nil {
		return err
	}
	fd, err := seccomp(cfg)
	if err != nil {
		return err
	}
	// the descriptor of the notifications goes to the parent (which watches the calls that change attributes); with none, the socket is closed, and that says so
	if fd >= 0 {
		unix.CloseOnExec(fd)
		if err := unix.Sendmsg(fdNotify, []byte{0}, unix.UnixRights(fd), nil, 0); err != nil {
			return fmt.Errorf("sending the descriptor of the notifications: %v", err)
		}
		unix.Close(fd)
	}
	unix.Close(fdNotify)
	return nil
}

// dropCapabilities takes every capability away from what is run (it matters when rivus is run as root, or with capabilities: no_new_privs does not
// take them away, and root gets all of them again at an exec). The bounding set is emptied, the "root has them" rule of exec is turned off (and
// locked), the ambient and inheritable sets are cleared. A process that has no capability has nothing to drop, and the steps that need one (CAP_SETPCAP) are
// refused for it: so the steps are tried, and then it is LOOKED AT whether the program will have capabilities (capabilityProblem), and if it will the run does not
// begin (rivus run as root in a container whose root has no CAP_SETPCAP: the program would get the bounding set of the container at the exec).
func dropCapabilities() error {
	unix.Prctl(unix.PR_CAP_AMBIENT, unix.PR_CAP_AMBIENT_CLEAR_ALL, 0, 0, 0)
	last := 0
	for c := 0; c < 64; c++ {
		if err := unix.Prctl(unix.PR_CAPBSET_DROP, uintptr(c), 0, 0, 0); err == unix.EINVAL {
			break // past the last capability that this kernel has
		}
		last = c
	}
	// SECBIT_NOROOT | SECBIT_NOROOT_LOCKED | SECBIT_NO_CAP_AMBIENT_RAISE | SECBIT_NO_CAP_AMBIENT_RAISE_LOCKED
	unix.Prctl(unix.PR_SET_SECUREBITS, 0x1|0x2|0x40|0x80, 0, 0, 0)
	hdr := unix.CapUserHeader{Version: unix.LINUX_CAPABILITY_VERSION_3}
	var data [2]unix.CapUserData
	if err := unix.Capset(&hdr, &data[0]); err != nil {
		return fmt.Errorf("capabilities cannot be taken away (capset: %v)", err)
	}
	// what the program will have: look
	var got [2]unix.CapUserData
	hdr = unix.CapUserHeader{Version: unix.LINUX_CAPABILITY_VERSION_3}
	if err := unix.Capget(&hdr, &got[0]); err != nil || got != data {
		return fmt.Errorf("capabilities were not taken away (capget: %v, %+v)", err, got)
	}
	ruid, euid, suid := os.Getuid(), os.Geteuid(), -1
	if b, err := os.ReadFile("/proc/self/status"); err == nil { // the saved user: the third number of "Uid:"
		for _, l := range strings.Split(string(b), "\n") {
			if f := strings.Fields(l); len(f) >= 4 && f[0] == "Uid:" {
				suid, _ = strconv.Atoi(f[3])
			}
		}
	}
	secbits, _ := unix.PrctlRetInt(unix.PR_GET_SECUREBITS, 0, 0, 0, 0)
	left := false
	for c := 0; c <= last; c++ {
		if v, err := unix.PrctlRetInt(unix.PR_CAPBSET_READ, uintptr(c), 0, 0, 0); err == nil && v == 1 {
			left = true
		}
	}
	if why := capabilityProblem(ruid == 0 || euid == 0 || suid == 0, secbits, left); why != "" {
		return fmt.Errorf("%s", why)
	}
	return nil
}

// capabilityProblem says why a program that is run would have capabilities, or "". A process that is not root gets none at an exec (no_new_privs, and the ambient
// set is clear). Root gets the whole bounding set, unless the rule of root (SECBIT_NOROOT) is off; and the bounding set is what is left of it.
func capabilityProblem(root bool, secbits int, boundingLeft bool) string {
	if root && secbits&0x1 == 0 && boundingLeft {
		return "capabilities cannot be taken away: rivus is run as root, and this process may neither empty the bounding set nor turn off the rule of root at an exec (it has no CAP_SETPCAP), so the program would get capabilities. Run rivus as a user that is not root, or with CAP_SETPCAP"
	}
	return ""
}

// ----- Landlock -----

const (
	ruleTypePath = 1 // LANDLOCK_RULE_PATH_BENEATH
	ruleTypeNet  = 2 // LANDLOCK_RULE_NET_PORT
)

type rulesetAttr struct {
	fs, net, scoped uint64
}

type pathBeneath struct {
	allowed uint64
	fd      int32
	_       int32
}

type netPort struct {
	allowed, port uint64
}

// the access rights of a directory and of a file (the rights of a directory that a file cannot have are refused by the kernel)
const (
	fsDirOnly = unix.LANDLOCK_ACCESS_FS_READ_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_FILE |
		unix.LANDLOCK_ACCESS_FS_MAKE_CHAR | unix.LANDLOCK_ACCESS_FS_MAKE_DIR | unix.LANDLOCK_ACCESS_FS_MAKE_REG |
		unix.LANDLOCK_ACCESS_FS_MAKE_SOCK | unix.LANDLOCK_ACCESS_FS_MAKE_FIFO | unix.LANDLOCK_ACCESS_FS_MAKE_BLOCK |
		unix.LANDLOCK_ACCESS_FS_MAKE_SYM | unix.LANDLOCK_ACCESS_FS_REFER
	fsRead  = unix.LANDLOCK_ACCESS_FS_READ_FILE | unix.LANDLOCK_ACCESS_FS_READ_DIR
	fsExec  = fsRead | unix.LANDLOCK_ACCESS_FS_EXECUTE
	fsWrite = fsExec | unix.LANDLOCK_ACCESS_FS_WRITE_FILE | unix.LANDLOCK_ACCESS_FS_REMOVE_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_FILE |
		unix.LANDLOCK_ACCESS_FS_MAKE_CHAR | unix.LANDLOCK_ACCESS_FS_MAKE_DIR | unix.LANDLOCK_ACCESS_FS_MAKE_REG |
		unix.LANDLOCK_ACCESS_FS_MAKE_SOCK | unix.LANDLOCK_ACCESS_FS_MAKE_FIFO | unix.LANDLOCK_ACCESS_FS_MAKE_SYM |
		unix.LANDLOCK_ACCESS_FS_REFER | unix.LANDLOCK_ACCESS_FS_TRUNCATE
)

// handledFS are the rights of files that this kernel knows (every one of them is denied unless a rule gives it).
func handledFS(abi int) uint64 {
	h := uint64(unix.LANDLOCK_ACCESS_FS_EXECUTE | unix.LANDLOCK_ACCESS_FS_WRITE_FILE | unix.LANDLOCK_ACCESS_FS_READ_FILE |
		unix.LANDLOCK_ACCESS_FS_READ_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_FILE |
		unix.LANDLOCK_ACCESS_FS_MAKE_CHAR | unix.LANDLOCK_ACCESS_FS_MAKE_DIR | unix.LANDLOCK_ACCESS_FS_MAKE_REG |
		unix.LANDLOCK_ACCESS_FS_MAKE_SOCK | unix.LANDLOCK_ACCESS_FS_MAKE_FIFO | unix.LANDLOCK_ACCESS_FS_MAKE_BLOCK |
		unix.LANDLOCK_ACCESS_FS_MAKE_SYM)
	if abi >= 2 {
		h |= unix.LANDLOCK_ACCESS_FS_REFER
	}
	if abi >= 3 {
		h |= unix.LANDLOCK_ACCESS_FS_TRUNCATE
	}
	return h
}

func landlock(cfg *helperConfig) error {
	abi := ABI()
	if abi < 1 {
		//lint:ignore ST1005 Landlock is the name of the kernel feature
		return fmt.Errorf("Landlock is not there: the kernel has none, or it is turned off (it is in the kernel since 5.13; `cat /sys/kernel/security/lsm` should list it)")
	}
	if err, _ := abiPolicy(abi); err != nil {
		return err
	}
	if cfg.Net == netProxy && abi < 4 {
		return fmt.Errorf("the TCP port of the proxy can be the only one to connect to only with Landlock ABI 4 (Linux 6.7); this kernel has ABI %d", abi)
	}
	at := rulesetAttr{fs: handledFS(abi)}
	if cfg.Net != netOpen && abi >= 4 {
		// belt and braces for what seccomp does: no bind, and no connect except to the port that a rule names
		at.net = unix.LANDLOCK_ACCESS_NET_BIND_TCP | unix.LANDLOCK_ACCESS_NET_CONNECT_TCP
	}
	if abi >= 6 {
		// no signal to a process outside, and no abstract UNIX socket of one outside
		at.scoped = unix.LANDLOCK_SCOPE_ABSTRACT_UNIX_SOCKET | unix.LANDLOCK_SCOPE_SIGNAL
	}
	rfd, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, uintptr(unsafe.Pointer(&at)), unsafe.Sizeof(at), 0)
	if errno != 0 {
		//lint:ignore ST1005 Landlock is the name of the kernel feature
		return fmt.Errorf("Landlock: creating the rules: %v", errno)
	}
	defer unix.Close(int(rfd))
	handled := at.fs
	add := func(paths []string, access uint64, soft bool) error {
		for _, p := range paths {
			if err := addPath(int(rfd), p, access&handled, soft); err != nil {
				return err
			}
		}
		return nil
	}
	for _, r := range []struct {
		paths  []string
		access uint64
		soft   bool
	}{
		{cfg.Read, fsRead, false}, {cfg.SoftRead, fsRead, true},
		{cfg.Exec, fsExec, false},
		{cfg.ExecFiles, fsExec, false}, {cfg.SoftExecFiles, fsExec, true},
		{cfg.ReadFiles, fsRead, false}, {cfg.SoftReadFiles, fsRead, true},
		// the working directory of the run: written, and programs run from it (the build scripts and the proc macros that the build makes there)
		{cfg.Write, fsWrite, false}, {cfg.SoftWrite, fsWrite, true},
	} {
		if err := add(r.paths, r.access, r.soft); err != nil {
			return err
		}
	}
	if cfg.Net == netProxy {
		np := netPort{allowed: unix.LANDLOCK_ACCESS_NET_CONNECT_TCP, port: uint64(cfg.ProxyPort)}
		if _, _, errno := unix.Syscall6(unix.SYS_LANDLOCK_ADD_RULE, rfd, ruleTypeNet, uintptr(unsafe.Pointer(&np)), 0, 0, 0); errno != 0 {
			//lint:ignore ST1005 Landlock is the name of the kernel feature
			return fmt.Errorf("Landlock: the port %d: %v", cfg.ProxyPort, errno)
		}
	}
	if _, _, errno := unix.Syscall(unix.SYS_LANDLOCK_RESTRICT_SELF, rfd, 0, 0); errno != 0 {
		//lint:ignore ST1005 Landlock is the name of the kernel feature
		return fmt.Errorf("Landlock: closing in: %v", errno)
	}
	return nil
}

// addPath gives the rights to the path and what is below it. A path that is not there is left out (the caller names places that a system may or may not
// have): what is not allowed is denied. A path that is there and cannot be opened (a directory above it that this user may not enter) is an error, and the
// caller hears of it, since the program would meet it as "permission denied" from the build, with nothing to say that it was left out here; only the paths
// that are soft (the ones of the system, that the caller did not name) are left out in that case too.
func addPath(rfd int, p string, access uint64, soft bool) error {
	if access == 0 {
		return nil
	}
	fd, err := unix.Open(p, unix.O_PATH|unix.O_CLOEXEC, 0)
	if err != nil {
		if err == unix.ENOENT || err == unix.ENOTDIR || (soft && err == unix.EACCES) {
			return nil
		}
		return &pathError{fmt.Sprintf("%s cannot be opened to be allowed: %v", p, err)}
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return &pathError{fmt.Sprintf("%s: %v", p, err)}
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR {
		access &^= fsDirOnly
	}
	pb := pathBeneath{allowed: access, fd: int32(fd)}
	if _, _, errno := unix.Syscall6(unix.SYS_LANDLOCK_ADD_RULE, uintptr(rfd), ruleTypePath, uintptr(unsafe.Pointer(&pb)), 0, 0, 0); errno != 0 {
		//lint:ignore ST1005 Landlock is the name of the kernel feature
		return fmt.Errorf("Landlock: %s: %v", p, errno)
	}
	return nil
}

// pathError is a path that the caller named and that the helper could not use: the sandbox is there, and the request is what is wrong.
type pathError struct{ msg string }

func (e *pathError) Error() string { return e.msg }

// abiPolicy says what a Landlock ABI is not enough for. Less than 3 (Linux 6.2) cannot stop `truncate` of the files of the same user, and the run is
// refused. Less than 6 (Linux 6.12) cannot stop signals to other processes of the same user: the run goes on and the caller says so.
//
//lint:ignore ST1008 the error comes first in the callers' reading of this function: it is the refusal, and the list is what is given up
func abiPolicy(abi int) (error, []string) {
	if abi >= 1 && abi < 3 {
		//lint:ignore ST1005 Landlock is the name of the kernel feature
		return fmt.Errorf("Landlock ABI %d is too old (Linux 6.2 has ABI 3): without it a program under the sandbox can empty the files of the same user (truncate)", abi), nil
	}
	if abi >= 3 && abi < 6 {
		return nil, []string{fmt.Sprintf("this kernel has Landlock ABI %d (Linux 6.12 has ABI 6): the sandbox cannot stop the program from sending signals to other processes of the same user (kill -9 -1 would reach them)", abi)}
	}
	return nil, nil
}

// setLimits chooses the limits of resources of the program: loose ones, which a build of a large project does not reach and a fork bomb or a program
// that eats the memory does. (They are limits of the process and of what it starts, not of the machine; the strong ones are the cgroups, which a user
// cannot count on.)
func (c *helperConfig) setLimits() {
	// RLIMIT_NPROC counts the tasks (threads too) of the user, and is checked when this program forks: it is the number that there are now, and room
	c.NProc = uint64(tasksNow()) + 20000
	// RLIMIT_DATA counts the memory that the program writes (the heap and the private mappings), not the files that it maps: as much as the machine has
	c.Data = memTotal()
	c.Fsize = 32 << 30
}

// lowered is the limit that a program gets: the smaller of the one that the sandbox wants and the one that the caller had, for the soft limit and for the
// hard limit each. A limit that the caller set is never loosened (a rivus that is run with `ulimit -S -f 1024` keeps its 1 MiB for what it runs).
func lowered(cur unix.Rlimit, v uint64) unix.Rlimit {
	out := unix.Rlimit{Cur: v, Max: v}
	if cur.Cur < out.Cur {
		out.Cur = cur.Cur
	}
	if cur.Max < out.Max {
		out.Max = cur.Max
	}
	if out.Cur > out.Max {
		out.Cur = out.Max
	}
	return out
}

// limit sets the limits in the helper (they stay with what it runs). A limit that cannot be set is an error: the program would have none.
func (c *helperConfig) limit() error {
	set := func(res int, name string, v uint64) error {
		if v == 0 {
			return nil
		}
		var cur unix.Rlimit
		if err := unix.Getrlimit(res, &cur); err != nil {
			return fmt.Errorf("the limit %s cannot be read: %v", name, err)
		}
		l := lowered(cur, v)
		if err := unix.Setrlimit(res, &l); err != nil {
			return fmt.Errorf("the limit %s cannot be set: %v", name, err)
		}
		return nil
	}
	for _, r := range []struct {
		res  int
		name string
		v    uint64
	}{{unix.RLIMIT_NPROC, "NPROC", c.NProc}, {unix.RLIMIT_DATA, "DATA", c.Data}, {unix.RLIMIT_FSIZE, "FSIZE", c.Fsize}} {
		if err := set(r.res, r.name, r.v); err != nil {
			return err
		}
	}
	if err := unix.Setrlimit(unix.RLIMIT_CORE, &unix.Rlimit{}); err != nil {
		return fmt.Errorf("the limit CORE cannot be set: %v", err)
	}
	return nil
}

// tasksNow is the number of tasks (processes and threads) of the machine: the last number of the fourth field of /proc/loadavg.
func tasksNow() int {
	b, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0
	}
	f := strings.Fields(string(b))
	if len(f) < 4 {
		return 0
	}
	_, total, ok := strings.Cut(f[3], "/")
	if !ok {
		return 0
	}
	n, _ := strconv.Atoi(total)
	return n
}

// memTotal is the memory of the machine in bytes (0 when it cannot be read).
func memTotal() uint64 {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, l := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(l, "MemTotal:"); ok {
			f := strings.Fields(rest)
			if len(f) > 0 {
				kb, _ := strconv.ParseUint(f[0], 10, 64)
				return kb * 1024
			}
		}
	}
	return 0
}
