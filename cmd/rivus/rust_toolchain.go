package main

import (
	"debug/elf"
	"debug/macho"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// The toolchain that reads Rust is the one directory the sandbox lets the extractor see (RIVUS_RUST_TOOLCHAIN_DIR, or the one that rustup
// made), and the extractor is linked to the librustc_driver of one toolchain. Both have to fit before anything runs, and the
// words that say what does not fit name the directory that is used and the way to mend it for that directory: the default rustup
// toolchain is not the one that a packaged rivus (Homebrew) uses.

// defaultRustTarget is the target the extractor reads for when RIVUS_RUST_TARGET is not set (DEFAULT_TARGET of extractor/rust/src/main.rs).
const defaultRustTarget = "x86_64-unknown-linux-gnu"

// toolchainError is a toolchain that cannot read the project as it is, said before the sandbox is started.
type toolchainError struct{ msg string }

func (e *toolchainError) Error() string { return e.msg }

// rustTargetOf is the target the extractor will read for: RIVUS_RUST_TARGET as -isolation-env passes it (the last one wins; empty is the default).
func rustTargetOf(userEnv []string) string {
	v := ""
	for _, e := range userEnv {
		if n, val, ok := strings.Cut(e, "="); ok && n == "RIVUS_RUST_TARGET" {
			v = val
		}
	}
	if v == "" {
		return defaultRustTarget
	}
	return v
}

// toolchainSource says where the directory of the toolchain came from.
func toolchainSource() string {
	if os.Getenv("RIVUS_RUST_TOOLCHAIN_DIR") != "" {
		return "RIVUS_RUST_TOOLCHAIN_DIR"
	}
	return "the toolchain that rustup made"
}

// rustupHomeOf is the RUSTUP_HOME that holds the toolchain directory tc ("" when tc is not under a `toolchains` directory).
func rustupHomeOf(tc string) string {
	parent := filepath.Dir(tc)
	if filepath.Base(parent) == "toolchains" {
		return filepath.Dir(parent)
	}
	return ""
}

// isPinnedToolchainDir says whether the directory tc is a toolchain that rustup knows by the name pinnedToolchain (rustup names the directory
// <name>-<host>). Only to such a toolchain does `rustup target add --toolchain <pinned>` add a target; any other (a linked one, say) is left to
// the tool that made it.
func isPinnedToolchainDir(tc string) bool {
	return strings.HasPrefix(filepath.Base(tc), pinnedToolchain)
}

// rustupTargetAdd says how the rust-std of target is added to the toolchain in tc: a rustup command for the pinned toolchain, and for any other
// directory the sentence that says it has to be added to that one (never a command that would add it to, or install, another toolchain).
func rustupTargetAdd(tc, target string) string {
	if !isPinnedToolchainDir(tc) {
		return fmt.Sprintf("the directory %s is not named like the pinned toolchain %s, so `rustup target add --toolchain %s` would not reach it: install the rust-std of %s into that toolchain with the tool that made it", tc, pinnedToolchain, pinnedToolchain, target)
	}
	cmd := fmt.Sprintf("rustup target add %s --toolchain %s", target, pinnedToolchain)
	if home := rustupHomeOf(tc); home != "" {
		return "RUSTUP_HOME=" + home + " " + cmd
	}
	return cmd
}

// rustupTargetAddCmd is rustupTargetAdd as a command, run with the RUSTUP_HOME of the toolchain; nil when tc is not the pinned toolchain
// (rustupTargetAdd then says what to do instead).
func rustupTargetAddCmd(rustup, tc, target string) *exec.Cmd {
	if !isPinnedToolchainDir(tc) {
		return nil
	}
	cmd := exec.Command(rustup, "target", "add", target, "--toolchain", pinnedToolchain)
	cmd.Env = os.Environ()
	if home := rustupHomeOf(tc); home != "" {
		cmd.Env = append(cmd.Env, "RUSTUP_HOME="+home)
	}
	return cmd
}

// targetsOf lists the targets whose rust-std the toolchain has.
func targetsOf(tc string) []string {
	ents, _ := os.ReadDir(filepath.Join(tc, "lib", "rustlib"))
	var out []string
	for _, e := range ents {
		if ents, err := os.ReadDir(filepath.Join(tc, "lib", "rustlib", e.Name(), "lib")); err == nil && len(ents) > 0 {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// hostRustTarget is the target of this machine, which the toolchain of rustup always has.
func hostRustTarget() string {
	arch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	switch {
	case arch == "":
		return ""
	case runtime.GOOS == "darwin":
		return arch + "-apple-darwin"
	case runtime.GOOS == "linux":
		return arch + "-unknown-linux-gnu"
	}
	return ""
}

// checkToolchainTarget says whether the toolchain in tc has the rust-std that the extraction for target needs.
func checkToolchainTarget(tc, target string) error {
	// the same test as the extractor's (target_ok of extractor/rust/src/main.rs): the directory of the target's libraries is there and not empty
	if ents, err := os.ReadDir(filepath.Join(tc, "lib", "rustlib", target, "lib")); err == nil && len(ents) > 0 {
		return nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "the toolchain %s (%s) has no rust-std of the target %s, which the extraction needs (%s is not there). Add it to this toolchain: %s", tc, toolchainSource(), target, filepath.Join(tc, "lib", "rustlib", target, "lib"), rustupTargetAdd(tc, target))
	if have := targetsOf(tc); len(have) > 0 {
		fmt.Fprintf(&b, "\nOr read for a target that it has (it has %s; the cfg of that target is read, so the findings can differ): RIVUS_RUST_TARGET=<target> and -isolation-env RIVUS_RUST_TARGET=<target>", strings.Join(have, ", "))
	}
	return &toolchainError{b.String()}
}

// driverBinding is what an extractor is linked to: the name of the librustc_driver it needs, and the directories of its run path that are absolute.
func driverBinding(path string) (driver string, rpaths []string) {
	if f, err := macho.Open(path); err == nil {
		defer f.Close()
		libs, _ := f.ImportedLibraries()
		for _, l := range libs {
			if b := filepath.Base(l); strings.HasPrefix(b, "librustc_driver-") {
				driver = b
			}
		}
		for _, l := range f.Loads {
			if r, ok := l.(*macho.Rpath); ok && filepath.IsAbs(r.Path) {
				rpaths = append(rpaths, r.Path)
			}
		}
		return driver, rpaths
	}
	if f, err := elf.Open(path); err == nil {
		defer f.Close()
		libs, _ := f.ImportedLibraries()
		for _, l := range libs {
			if strings.HasPrefix(l, "librustc_driver-") {
				driver = l
			}
		}
		for _, tag := range []elf.DynTag{elf.DT_RUNPATH, elf.DT_RPATH} {
			ss, _ := f.DynString(tag)
			for _, s := range ss {
				for _, p := range strings.Split(s, ":") {
					if filepath.IsAbs(p) {
						rpaths = append(rpaths, p)
					}
				}
			}
		}
		return driver, rpaths
	}
	// default-ok: not a syntax kind: a file that is neither a Mach-O nor an ELF (a script) is not checked; running it says what is wrong
	return "", nil
}

// checkExtractorFitsToolchain says whether the librustc_driver that the extractor is linked to is in the lib of the toolchain tc. The sandbox lets the
// extractor read that toolchain only, so one that is linked to another cannot start (dyld: Library not loaded).
func checkExtractorFitsToolchain(extractor, tc string) error {
	driver, rpaths := driverBinding(extractor)
	if driver == "" {
		return nil
	}
	if _, err := os.Stat(filepath.Join(tc, "lib", driver)); err == nil {
		return nil
	}
	for _, r := range rpaths {
		if _, err := os.Stat(filepath.Join(r, driver)); err != nil {
			continue
		}
		bound := filepath.Dir(r)
		msg := fmt.Sprintf("the extractor %s is linked to %s of the toolchain %s, and the sandbox reads only %s (%s), so it cannot start. Point RIVUS_RUST_TOOLCHAIN_DIR at the toolchain it is linked to: RIVUS_RUST_TOOLCHAIN_DIR=%s", extractor, driver, bound, tc, toolchainSource(), bound)
		if home := rustupHomeOf(bound); home != "" {
			msg += fmt.Sprintf("\nA target is added to that toolchain with RUSTUP_HOME=%s (rustup target add <target> --toolchain %s), not to the one in ~/.rustup", home, pinnedToolchain)
		}
		return &toolchainError{msg}
	}
	return &toolchainError{fmt.Sprintf("the extractor %s is linked to %s, which the toolchain %s (%s) does not have in its lib: it was built with another toolchain. Build it again against this one: %s (or point RIVUS_RUST_TOOLCHAIN_DIR at the toolchain it was built with)", extractor, driver, tc, toolchainSource(), rebuildCommand(langRust))}
}

// checkRustToolchain is what is checked before the extraction: the extractor fits the toolchain, and the toolchain has the rust-std of the target.
func checkRustToolchain(extractor, tc string, userEnv []string) error {
	if err := checkExtractorFitsToolchain(extractor, tc); err != nil {
		return err
	}
	return checkToolchainTarget(tc, rustTargetOf(userEnv))
}

// lockfileHint: `cargo fetch --locked` stops when Cargo.lock does not fit Cargo.toml, which is by design (rivus never writes the lock).
func lockfileHint(stderr string) string {
	if strings.Contains(stderr, "cannot update the lock file") && strings.Contains(stderr, "--locked") {
		return "\nrivus: Cargo.lock does not fit the project (Cargo.toml). Fix it with `cargo update --workspace` or the like; rivus does not rewrite the lock file"
	}
	return ""
}

// oldProcMacro2Hint: proc-macro2 before 1.0.60 uses features that the nightly of the extractor no longer has (E0635). -no-deps does not help
// (a proc macro is compiled all the same), so it is not advised.
func oldProcMacro2Hint(stderr string) string {
	if strings.Contains(stderr, "E0635") && (strings.Contains(stderr, "proc-macro2") || strings.Contains(stderr, "proc_macro_span_shrink")) {
		return "\nrivus: the dependency proc-macro2 is too old to compile with the nightly of rivus (" + pinnedToolchain + "). Raise it to 1.0.60 or later with `cargo update -p proc-macro2` (-no-deps does not help: a proc macro is compiled all the same)"
	}
	return ""
}

// rustFailureHint is what is added to the end of a failed stage when its standard error says a known cause that is not the project's code: "" when
// it does not. Only the extract stage compiles the build scripts for the target (target is the one it read for, rustTargetOf), so a failure of
// another stage (the fetch) has no such hint. host is the target of this machine (hostRustTarget), "" when it has none.
func rustFailureHint(stage, target, host, stderr string) string {
	switch stage {
	case "fetch":
		return lockfileHint(stderr)
	case "extract":
		if h := oldProcMacro2Hint(stderr); h != "" {
			return h
		}
	default:
		return ""
	}
	const marker = "failed to find tool "
	tool := ""
	if i := strings.Index(stderr, marker); i >= 0 {
		if rest, ok := strings.CutPrefix(stderr[i+len(marker):], `"`); ok {
			if j := strings.Index(rest, `"`); j >= 0 && j < 100 {
				tool = rest[:j]
			}
		}
	} else if !strings.Contains(stderr, "ToolNotFound") {
		return ""
	}
	for _, c := range tool { // it comes from the output of the build: only what a program name is made of
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("_.+-", c)) {
			tool = ""
			break
		}
	}
	if host == "" {
		host = "<the target of this machine>"
	}
	what := "a C compiler"
	if tool != "" {
		what = tool
	}
	head := fmt.Sprintf("\nrivus: this is not an error of the code of the project: a build script of a dependency compiles C (cc-rs) for the target that is read (%s) and cannot find %s", target, what)
	if target == host {
		return head + ", which this machine does not have: the target that is read is already the one of this machine, so install that tool on this machine"
	}
	return head + fmt.Sprintf(", which this machine does not have. Read for the target of this machine instead (the cfg of that target is read, so the findings can differ): set RIVUS_RUST_TARGET=%s and pass it with -isolation-env RIVUS_RUST_TARGET=%s (its rust-std has to be in the toolchain)", host, host)
}
