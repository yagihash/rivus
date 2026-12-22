#![feature(rustc_private)]
//! rivus-rust: the Rust extractor of rivus.
//!
//! `rivus-rust [--include-tests] [directory]` writes the neutral IR of the Rust crates of the
//! workspace in the directory (the current one by default) to the standard
//! output, as JSON Lines. It builds the workspace with `cargo check`, running
//! itself in place of rustc for the crates of the workspace: it compiles them
//! as usual, and writes the IR of what rustc made of them (MIR, through
//! rustc_public) on the way.

extern crate rustc_driver;
extern crate rustc_interface;
extern crate rustc_middle;
#[macro_use]
extern crate rustc_public;

mod aliases;
mod callsite;
mod dropvariant;
mod irjson;
mod lower;
mod names;
mod traitdef;

use rustc_public::CrateDef;
use serde_json::{json, Value};
use std::collections::{HashMap, HashSet};
use std::path::{Path, PathBuf};
use std::process::{Command, ExitCode};

/// The `+toolchain` that goes first in the arguments of rustc and cargo (the proxies of rustup pick the toolchain by it).
/// With RIVUS_RUST_DIRECT set, nothing: `rustc` and `cargo` on PATH are the ones of the pinned toolchain itself (the
/// sandbox of macOS runs them so, without rustup: there is nothing to pick, and no proxy has to be allowed).
fn plus() -> Vec<String> {
    if std::env::var_os("RIVUS_RUST_DIRECT").is_some() {
        Vec::new()
    } else {
        vec![format!("+{}", TOOLCHAIN)]
    }
}

/// The toolchain the extractor is built with and runs rustc with.
/// It is read from rust-toolchain.toml by build.rs: the nightly is written in that one place.
const TOOLCHAIN: &str = env!("RIVUS_TOOLCHAIN");

/// The target the workspace is checked for, whatever machine this runs on: the MIR of `#[cfg(target_arch = ...)]` and `#[cfg(target_os = ...)]` code
/// is the one of Linux on x86_64 (what CI measures), so the IR does not depend on the host. Build scripts and proc macros still run on the host.
/// Nothing is linked (`cargo check`), so the `rust-std` of this target is all it needs.
/// `RIVUS_RUST_TARGET` chooses another one (to read code of `cfg(target_os = "macos")`, say).
const DEFAULT_TARGET: &str = "x86_64-unknown-linux-gnu";

/// The command that adds the `rust-std` of `target` to the toolchain in `sysroot`: for a toolchain that rustup made in another RUSTUP_HOME than the
/// default (the one a packaged rivus uses), that home has to be named, or the command adds it to a toolchain of the same name in ~/.rustup.
fn target_add_hint(sysroot: &str, target: &str) -> String {
    let p = std::path::Path::new(sysroot);
    let home = p.parent().filter(|d| d.file_name().map_or(false, |n| n == "toolchains")).and_then(|d| d.parent());
    match home {
        Some(h) => format!("RUSTUP_HOME={} rustup target add {} --toolchain {}", h.display(), target, TOOLCHAIN),
        None => format!("rustup target add {} --toolchain {}", target, TOOLCHAIN),
    }
}

/// The target the workspace is checked for: the one place that decides it. The value of `RIVUS_RUST_TARGET` when it is not empty, else
/// the default. It is checked here, where it comes in, and what is returned is trusted by the pre-check, `cargo check` and the install hint.
fn target_from(value: Option<&std::ffi::OsStr>) -> Result<String, String> {
    let v = match value.filter(|v| !v.is_empty()) {
        // default-ok: not a syntax kind: the variable is not set or empty, so the default target
        None => return Ok(DEFAULT_TARGET.to_string()),
        Some(v) => v,
    };
    let s = v.to_str().ok_or_else(|| "RIVUS_RUST_TARGET is not valid UTF-8".to_string())?;
    // a target triple (or the name of a custom target): letters, digits, `_`, `-` and `.`, not starting with `-` (it would be read as a flag)
    let ok = s.len() <= 100 && !s.starts_with('-') && s.chars().all(|c| c.is_ascii_alphanumeric() || matches!(c, '_' | '-' | '.'));
    if !ok {
        return Err(format!("RIVUS_RUST_TARGET={:?} is not a target triple (letters, digits, `_`, `-` and `.` only, up to 100 characters, not starting with `-`)", s));
    }
    Ok(s.to_string())
}

/// Whether rustc is asked to compile the build script of a package: cargo names its crate `build_script_<the name of its file>`
/// (`build_script_build` for build.rs, `build_script_codegen` for `build = "codegen.rs"`; `_` where the file has `-`) and gives it
/// `--crate-type bin`. A crate of the workspace that only starts with the same words (a binary `build_script_runner`, a library
/// `build_script_build`) is code of the project: the name has to be the one that the source file gives.
fn is_build_script(args: &[String]) -> bool {
    let is_bin = args.windows(2).any(|w| w[0] == "--crate-type" && w[1] == "bin") || args.iter().any(|a| a == "--crate-type=bin");
    let name = args
        .windows(2)
        .find(|w| w[0] == "--crate-name")
        .map(|w| w[1].as_str())
        .or_else(|| args.iter().find_map(|a| a.strip_prefix("--crate-name=")));
    // the source file is the one argument of rustc that ends with .rs (cargo gives it before the other options)
    let source = args.iter().find(|a| a.ends_with(".rs"));
    match (is_bin, name, source) {
        (true, Some(name), Some(source)) => {
            let stem = Path::new(source).file_stem().map(|s| s.to_string_lossy().replace('-', "_")).unwrap_or_default();
            !stem.is_empty() && name == format!("build_script_{}", stem)
        }
        // default-ok: not a syntax kind: the arguments of rustc (no crate type, no name or no source file: not a build script)
        _ => false,
    }
}

/// A directory that only this process can use: made exclusively (making it fails when the name exists, whoever
/// made it), with the mode 0700, under a name that another user cannot wait for, and removed when the value is
/// dropped, whichever way the extraction ends. The build of the project goes into it (CARGO_TARGET_DIR), and so
/// do the fragments of the IR: a directory that someone else made first would be where they replace the build
/// scripts that run, or write the IR.
struct ScratchDir(PathBuf);

impl ScratchDir {
    fn create() -> std::io::Result<ScratchDir> {
        let base = std::env::temp_dir();
        for _ in 0..100 {
            let path = base.join(format!("rivus-rust-{}-{:016x}", std::process::id(), unpredictable()));
            match make_private_dir(&path) {
                Ok(()) => return Ok(ScratchDir(path)),
                Err(e) if e.kind() == std::io::ErrorKind::AlreadyExists => continue,
                Err(e) => return Err(e),
            }
        }
        Err(std::io::Error::new(std::io::ErrorKind::AlreadyExists, "every name that was tried is taken"))
    }

    fn path(&self) -> &Path {
        &self.0
    }
}

impl Drop for ScratchDir {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.0);
    }
}

/// Makes the directory, and fails when it exists (a symbolic link to somewhere included).
#[cfg(unix)]
fn make_private_dir(path: &Path) -> std::io::Result<()> {
    use std::os::unix::fs::DirBuilderExt;
    std::fs::DirBuilder::new().mode(0o700).create(path)
}

#[cfg(not(unix))]
fn make_private_dir(path: &Path) -> std::io::Result<()> {
    std::fs::create_dir(path)
}

/// Eight bytes that are not a function of the process number: from the system, or else from the clock.
fn unpredictable() -> u64 {
    use std::io::Read;
    let mut b = [0u8; 8];
    if std::fs::File::open("/dev/urandom").and_then(|mut f| f.read_exact(&mut b)).is_ok() {
        return u64::from_le_bytes(b);
    }
    let nanos = std::time::SystemTime::now().duration_since(std::time::UNIX_EPOCH).map(|d| d.as_nanos()).unwrap_or(0) as u64;
    nanos ^ ((&b as *const _ as usize) as u64).rotate_left(17)
}

/// The hash of the source of this extractor (internal/extractorhash), given to the build in RIVUS_EXTRACTOR_SRC_HASH (`rivus setup rust` does;
/// build.rs reads it); "unknown" for a build without it.
const SOURCE_HASH: &str = env!("RIVUS_EXTRACTOR_SRC_HASH");

fn main() -> ExitCode {
    // Asked on purpose, by rivus and the tests: the schema of the IR and the hash of the source this extractor was built from. It is
    // answered first and from constants, before the driver mode (`--version` is the driver's: cargo asks it for the compiler's, so it is not
    // used) and before anything of the arguments, cargo or the target is touched: RIVUS_RUST_DRIVER in the environment does not matter.
    if std::env::args().nth(1).as_deref() == Some("--rivus-version") {
        println!("rivus-rust {} source={}", irjson::SCHEMA_VERSION, SOURCE_HASH);
        return ExitCode::SUCCESS;
    }
    if std::env::var_os("RIVUS_RUST_DRIVER").is_some() {
        return driver();
    }
    cli()
}

// --- the driver: runs in place of rustc -------------------------------------

fn driver() -> ExitCode {
    // Cargo runs a wrapper as `wrapper rustc <arguments>`: the compiler is the
    // program the driver pretends to be.
    let mut args: Vec<String> = std::env::args().skip(1).collect();
    let probing = args.iter().any(|a| a == "-vV" || a == "--version" || a.starts_with("--print"));
    let skipped = is_build_script(&args);
    // The optimizations of MIR change what is read: with `opt-level` above 0 rustc
    // inlines (and the call that a rule names is gone). The level is fixed, whatever
    // profile the workspace builds with.
    if !probing {
        args.push("-Zmir-opt-level=1".to_string());
    }
    let out_dir = std::env::var("RIVUS_IR_DIR").unwrap_or_default();
    let root = std::env::var("RIVUS_ROOT").unwrap_or_default();
    let crate_name = args.iter().position(|a| a == "--crate-name").and_then(|i| args.get(i + 1)).cloned().unwrap_or_default();

    // A crate that is not a member of the workspace is a dependency: cargo
    // says which are members. A proc macro runs in the compiler, not in the
    // program: it is not read.
    let not_member = std::env::var_os("CARGO_PRIMARY_PACKAGE").is_none();
    let proc_macro = args.windows(2).any(|w| w[0] == "--crate-type" && w[1] == "proc-macro");

    // a dependency that a model declares (`--body-replaced`, told by the command in RIVUS_BODY_REPLACED): the body is not read
    let replaced = not_member && body_replaced_crate(&std::env::var("RIVUS_BODY_REPLACED").unwrap_or_default(), &crate_name);

    // A crate that a path dependency names and that lies under the project (`ext = { path = "ext" }` of a package that has no
    // `[workspace]`, so cargo does not make `ext` a member) is code of the project, as a member is: its sources and sinks are
    // listed, and its text is kept. The command tells which (RIVUS_PATH_DEPS: the directories of their manifests).
    let manifest_dir = std::env::var("CARGO_MANIFEST_DIR").unwrap_or_default();
    let dep = not_member && !in_path_deps(&std::env::var("RIVUS_PATH_DEPS").unwrap_or_default(), &manifest_dir);
    // `--own-packages-only`: a crate that is not one of the ones to read (RIVUS_READ_DIRS: the directories of their
    // manifests, members included) is left out as a declared one is; a declaration wins.
    let left_out = !replaced && std::env::var_os("RIVUS_OWN_ONLY").is_some() && !in_path_deps(&std::env::var("RIVUS_READ_DIRS").unwrap_or_default(), &manifest_dir);

    let write_failed = std::sync::atomic::AtomicBool::new(false);
    names::read_externs(&args);
    let result = run_with_tcx!(&args, |tcx| {
        if !probing && !skipped && !proc_macro && !out_dir.is_empty() {
            // a crate that is built to be loaded or linked by another program is called from outside
            let open_crate = args.windows(2).any(|w| w[0] == "--crate-type" && matches!(w[1].as_str(), "cdylib" | "staticlib" | "dylib"))
                || args.iter().any(|a| matches!(a.as_str(), "--crate-type=cdylib" | "--crate-type=staticlib" | "--crate-type=dylib"));
            install_panic_hook();
            let records = extract(tcx, &root, dep, open_crate, &crate_name, replaced, left_out);
            // a test build of a crate (`--test`) is told apart by its name: the merge prefers it to the library build
            let kind = if args.iter().any(|a| a == "--test") { "-test" } else { "" };
            let path = PathBuf::from(&out_dir).join(format!("{}{}-{}.jsonl", crate_name, kind, std::process::id()));
            let mut text = String::new();
            for r in records {
                text.push_str(&r.to_string());
                text.push('\n');
            }
            if let Err(e) = std::fs::write(&path, text) {
                // a crate that is not written is a crate that is gone from the program: not a success
                eprintln!("rivus-rust: cannot write {}: {}", path.display(), e);
                write_failed.store(true, std::sync::atomic::Ordering::SeqCst);
            }
        }
        ControlFlow::<(), ()>::Continue(())
    });
    if (result.is_err() || write_failed.load(std::sync::atomic::Ordering::SeqCst)) && !probing {
        return ExitCode::from(1);
    }
    ExitCode::SUCCESS
}

/// Whether the crate is one of the declared ones (the names are separated by a line break). Cargo reads `-` and `_` of a crate name
/// as the same (`actix-web` of Cargo.lock and a model, `actix_web` of rustc), so the names are compared that way.
fn body_replaced_crate(declared: &str, crate_name: &str) -> bool {
    let norm = |s: &str| s.replace('-', "_");
    !crate_name.is_empty() && declared.lines().any(|d| !d.is_empty() && norm(d) == norm(crate_name))
}

/// Whether the manifest directory of the crate being compiled is one of the declared path dependencies (separated by a line break).
fn in_path_deps(declared: &str, manifest_dir: &str) -> bool {
    if manifest_dir.is_empty() {
        return false;
    }
    let dir = std::fs::canonicalize(manifest_dir).unwrap_or_else(|_| PathBuf::from(manifest_dir));
    declared.lines().any(|d| !d.is_empty() && Path::new(d) == dir.as_path())
}

/// The directories of the manifests of the path dependencies that lie under the project directory and are not members of
/// the workspace (a package without `[workspace]` has none: its `path = "ext"` crate is a dependency to cargo, and
/// to the driver a crate of the project). A crate that is read from a registry or from git has a `source` in
/// `cargo metadata`; a path dependency has none. An empty list when cargo does not say: they are then read as dependencies.
fn path_dependency_dirs(root: &Path, tmp: &Path, flags: &[String]) -> Vec<String> {
    let out = Command::new("cargo")
        .args(plus())
        .args(["metadata", "--format-version", "1"])
        .args(flags)
        .current_dir(root)
        .env("CARGO_TARGET_DIR", tmp.join("target"))
        .output();
    let Ok(out) = out else { return Vec::new() };
    if !out.status.success() {
        return Vec::new();
    }
    let Ok(meta) = serde_json::from_slice::<Value>(&out.stdout) else { return Vec::new() };
    path_dependency_dirs_of(&meta, root)
}

fn path_dependency_dirs_of(meta: &Value, root: &Path) -> Vec<String> {
    let members: HashSet<&str> = meta["workspace_members"].as_array().into_iter().flatten().filter_map(|m| m.as_str()).collect();
    let mut dirs = Vec::new();
    for p in meta["packages"].as_array().into_iter().flatten() {
        if !p["source"].is_null() || p["id"].as_str().map_or(true, |id| members.contains(id)) {
            continue;
        }
        let Some(dir) = p["manifest_path"].as_str().and_then(|m| Path::new(m).parent()) else { continue };
        let Ok(dir) = std::fs::canonicalize(dir) else { continue };
        let Some(text) = dir.to_str() else { continue };
        if dir.starts_with(root) && !text.contains('\n') {
            dirs.push(text.to_string());
        }
    }
    dirs.sort();
    dirs
}

/// The directories of the manifests of the crates that `--own-packages-only` reads.
fn read_dirs(root: &Path, tmp: &Path, flags: &[String], named: &[String], allowed: &[String]) -> Result<Vec<String>, String> {
    let out = Command::new("cargo")
        .args(plus())
        .args(["metadata", "--format-version", "1"])
        .args(flags)
        .current_dir(root)
        .env("CARGO_TARGET_DIR", tmp.join("target"))
        .output()
        .map_err(|e| format!("cannot run cargo metadata: {}", e))?;
    if !out.status.success() {
        return Err(format!("cargo metadata failed, which --own-packages-only needs: {}", String::from_utf8_lossy(&out.stderr).trim()));
    }
    let meta = serde_json::from_slice::<Value>(&out.stdout).map_err(|e| format!("cargo metadata wrote no JSON: {}", e))?;
    let allowed: Vec<PathBuf> = allowed.iter().filter_map(|d| std::fs::canonicalize(d).ok()).collect();
    read_dirs_of(&meta, root, named, &allowed)
}

/// A crate is read when it has no `source` (a member, a path dependency) and lies under the project, when it lies under
/// an allowed directory, or when it is named (by its package name or the name of its library; `-` and `_` are the same).
/// A name that no package has is an error.
fn read_dirs_of(meta: &Value, root: &Path, named: &[String], allowed: &[PathBuf]) -> Result<Vec<String>, String> {
    let norm = |s: &str| s.replace('-', "_");
    let mut found: HashSet<String> = HashSet::new();
    let mut dirs = Vec::new();
    for p in meta["packages"].as_array().into_iter().flatten() {
        let mut names: Vec<String> = p["name"].as_str().map(norm).into_iter().collect();
        names.extend(p["targets"].as_array().into_iter().flatten().filter(|t| t["kind"].as_array().into_iter().flatten().any(|k| k.as_str().is_some_and(|k| k.ends_with("lib")))).filter_map(|t| t["name"].as_str().map(norm)));
        let mut read = false;
        for n in named {
            if names.contains(&norm(n)) {
                found.insert(n.clone());
                read = true;
            }
        }
        let Some(dir) = p["manifest_path"].as_str().and_then(|m| Path::new(m).parent()) else { continue };
        let Ok(dir) = std::fs::canonicalize(dir) else { continue };
        let Some(text) = dir.to_str() else { continue };
        if (read || (p["source"].is_null() && dir.starts_with(root)) || allowed.iter().any(|a| dir.starts_with(a))) && !text.contains('\n') {
            dirs.push(text.to_string());
        }
    }
    if let Some(n) = named.iter().find(|n| !found.contains(*n)) {
        return Err(format!("--read-dep {:?}: cargo metadata has no package of that name", n));
    }
    dirs.sort();
    Ok(dirs)
}

/// The records of the crate being compiled: its functions, and the texts.
fn extract(tcx: rustc_middle::ty::TyCtxt<'_>, root: &str, dep: bool, open_crate: bool, crate_name: &str, replaced: bool, left_out: bool) -> Vec<Value> {
    let items: Vec<_> = rustc_public::all_local_items().into_iter().filter(|i| i.has_body()).collect();
    if replaced || left_out {
        // The model stands for this crate, or `--own-packages-only` does not read it: no body is lowered (no MIR is built for it here). cargo has compiled it as it does for
        // any dependency; what is left out is the neutral IR of it, and the analysis of it. The functions are counted from the
        // items that have a body (closures included), so that the report says how many functions the crate declares.
        // The names go with it (`names`, which merge reads and removes): a call through a trait and a drop of a value in another
        // crate are linked to the impls of the whole program (link_across_crates), and the impls of this crate are among them
        // as they are when it is read (the analysis then finds no body for them, as when the filter leaves them out).
        let names: Vec<String> = items.iter().map(|i| names::def_name(i)).collect();
        let mut out = vec![json!({"kind": "body_not_read", "body_not_read": {"unit": crate_name, "functions": items.len(), "names": names, "left_out": left_out}})];
        // the paths that the crate shows for what it defines (aliases.rs): a rule or a model that names the crate's items by the
        // public path meets the calls, which name them where they are defined, whether or not the bodies are read
        for (public, defined) in aliases::reexports(tcx) {
            out.push(json!({"kind": "type_alias", "type_alias": {"name": public, "target": defined}}));
        }
        return out;
    }
    let bodies: HashSet<String> = items.iter().map(|i| names::def_name(i)).collect();
    let mut cx = lower::Ctx::new(root.to_string(), bodies);
    // where the trait of a call through a trait is defined (traitdef.rs, the one place that asks the compiler's own API)
    cx.callee_trait = Box::new(move |def| traitdef::trait_path_of_callee(tcx, def));
    // where a macro of another crate (`assert_eq!`, `dbg!`) was invoked (callsite.rs)
    cx.callsite = Box::new(move |span| callsite::source_callsite(tcx, span));
    // where a macro of the project that collapses its debug information was invoked
    cx.collapsed = Box::new(move |span, body| callsite::collapsed_callsite(tcx, span, body));
    // where a derive was written, for the calls that it makes to the `fmt` of its fields
    cx.derive_site = Box::new(move |span| callsite::derive_callsite(tcx, span));
    // what the crate holds that is not read, said at the end (a load error that names the function)
    let mut unread: Vec<(String, String)> = Vec::new();
    // the functions whose body could not be converted (a panic of the conversion that was caught): name, why
    let mut skipped: Vec<(String, String)> = Vec::new();
    // the promoted constants of the crate: the functions in them are used as values (`&helper`)
    for ldid in tcx.mir_keys(()) {
        let did = ldid.to_def_id();
        if !tcx.is_mir_available(did) {
            // the constants that this function holds and that name a function (`&helper`) are not read: a flow
            // through such a function value is lost. (what input does this: not known; no fixture)
            unread.push((rustc_public::rustc_internal::stable(did).name(), "the MIR of this function is not available: the functions that its constants name as values are not read".to_string()));
            continue;
        }
        let promoted = tcx.promoted_mir(did);
        if promoted.is_empty() {
            continue;
        }
        let owner = rustc_public::rustc_internal::stable(did).name();
        for (i, b) in promoted.iter_enumerated() {
            // the conversion to stable MIR can panic (`unimplemented!` of an async closure): that is a function that is not read, not
            // a crate that is gone (the queries are done, so a caught panic is safe: see `guarded`)
            match guarded(|| lower::fns_named_by(&rustc_public::rustc_internal::stable(b))) {
                Ok(fns) => {
                    if !fns.is_empty() {
                        cx.promoted.insert((owner.clone(), i.as_u32()), fns);
                    }
                }
                Err(why) => unread.push((owner.clone(), format!("a constant of this function could not be converted ({}): the functions that it names as values are not read", why))),
            }
        }
    }
    for t in rustc_public::local_crate().trait_decls() {
        let private = cx.trait_is_private(&t.span());
        cx.traits.insert(t.name(), private);
    }
    for item in &items {
        let name = names::def_name(item);
        if name.contains("{closure#") {
            // a body that cannot be converted is skipped here without a word: the loop below meets the same function and says it
            if let Ok(Some(tys)) = guarded(|| {
                item.body().and_then(|b| {
                    if lower::is_closure_body(&b) {
                        Some(b.arg_locals().iter().skip(1).map(|l| lower::closure_key(&l.ty)).collect::<Vec<_>>())
                    } else {
                        None
                    }
                })
            }) {
                cx.closures.insert(name, tys);
            }
        }
    }
    let mut out = Vec::new();
    // main of a binary crate: where the program starts
    let entry = rustc_public::entry_fn().map(|e| names::def_name(&e));
    // a test build has two items of the same name for each `#[test]` function: the function and the constant that
    // the test harness makes of it (and the closure in that constant, named after it). What the harness makes is
    // not code of the program: the function is
    let mut count: HashMap<String, usize> = HashMap::new();
    for item in &items {
        *count.entry(names::def_name(item)).or_default() += 1;
    }
    for item in &items {
        let name = names::def_name(item);
        // The conversion of a body to stable MIR can panic (`unimplemented!` of rustc_public: async closures are not lowered
        // yet): that function is skipped, and said (fn_skipped), and the others are read
        let f = match guarded(|| item.body().map(|body| lower::Lower::lower(&mut cx, name.clone(), &body, item.span()))) {
            Ok(Some(f)) => f,
            Ok(None) => {
                // an item that has a body and gives none: left out (what input does this: not known; no fixture)
                unread.push((names::def_name(item), "the body of this function could not be read: it is left out".to_string()));
                continue;
            }
            Err(why) => {
                skipped.push((name.clone(), why));
                continue;
            }
        };
        let mut f = f;
        // a static is initialised by the function that its body is: what it returns is the variable's value, which every function that
        // names the variable reads (the address of it, `addr_of`)
        if item.kind() == rustc_public::ItemKind::Static {
            store_static(&mut f, &item.name());
        }
        let mut j = f.to_json();
        if count.get(&name).copied().unwrap_or(0) > 1 {
            let text = j.to_string();
            if text.contains("test::TestDescAndFn") || text.contains("test::assert_test_result") {
                continue;
            }
        }
        if !dep && entry.as_deref() == Some(name.as_str()) {
            j["entry"] = json!(true);
        }
        // an impl of a trait says where the trait is defined: an internal mark, which link_across_crates reads and removes
        if let Some(t) = traitdef::trait_path_of_impl(tcx, item) {
            j[IMPL_TRAIT_MARK] = json!(t);
        }
        // what can be called from outside the program as it is read (a symbol that another program links:
        // `#[no_mangle]`, `#[export_name]`, `extern "C"`, anything of a crate built as a library of C), and
        // what cannot be called from outside its crate (no `pub`): the first is where the program is open
        // to callers that are not read, the second is where the callers are all in the crate
        if open_crate || is_external_entry(item) {
            j["external_entry"] = json!(true);
        } else if cx.item_is_private(&item.span(), &name) {
            j["private"] = json!(true);
        }
        if dep {
            // the texts of a dependency are not wanted: the core keeps only
            // the functions the code reaches
            j["dep"] = json!(true);
        } else {
            let source = cx.expr_text(&item.span());
            cx.texts.func(name.clone(), source.clone(), source);
        }
        out.push(json!({"kind": "func", "func": j}));
    }
    // the other names that the crate shows for what it defines (aliases.rs)
    for (public, defined) in aliases::reexports(tcx) {
        out.push(json!({"kind": "type_alias", "type_alias": {"name": public, "target": defined}}));
    }
    if !dep {
        cx.texts.write(&mut out);
    }
    report_skipped(crate_name, &skipped);
    for (name, why) in &skipped {
        out.push(json!({"kind": "fn_skipped", "fn_skipped": {"unit": crate_name, "func": name, "dependency": dep, "why": why}}));
    }
    for (name, why) in unread {
        out.push(json!({"kind": "load_error", "load_error": {"package": name, "message": why, "unread": true, "func": name}}));
    }
    out
}

/// Writes what the initialiser of the static `global` returns to the variable (a `global_store` before each return).
fn store_static(f: &mut irjson::Func, global: &str) {
    let pos = f.pos.clone();
    for b in &mut f.blocks {
        let ret = b.term.as_ref().filter(|t| t.get("kind").and_then(Value::as_str) == Some("return")).and_then(|t| t.get("values")).and_then(|v| v.get(0)).cloned();
        if let Some(r) = ret {
            let mut ins = json!({"op": "global_store", "args": [r], "global": global});
            if !pos.is_none() {
                ins["pos"] = pos.to_json();
            }
            b.instrs.push(ins);
        }
    }
}

/// Whether the function is one that another program can call by its symbol: its symbol is not the one that
/// rustc makes up (`#[no_mangle]`, `#[export_name]`), or it is not a function of Rust (`extern "C"`).
fn is_external_entry(item: &rustc_public::CrateItem) -> bool {
    use rustc_public::mir::mono::Instance;
    use rustc_public::ty::{RigidTy, TyKind};
    if let TyKind::RigidTy(RigidTy::FnDef(def, _)) = item.ty().kind() {
        if !lower::has_rust_abi(def) {
            return true;
        }
    }
    match Instance::try_from(*item) {
        Ok(inst) => {
            let sym = inst.mangled_name();
            !(sym.starts_with("_ZN") || sym.starts_with("_R") || sym.starts_with("__ZN") || sym.starts_with("__R"))
        }
        Err(_) => false,
    }
}

// --- the command: builds the workspace with the driver in place of rustc ------

fn cli() -> ExitCode {
    // `--include-tests` also builds the tests, examples and benchmarks (what
    // `cargo check --all-targets` builds). Without it only the library and the
    // binaries are built: the code that is shipped, and nothing else, by
    // construction (a `#[cfg(test)]` item is not compiled at all).
    let mut include_tests = false;
    let mut deps = true;
    let mut cargo_flags: Vec<&str> = Vec::new();
    let mut dir = None;
    let mut body_replaced: Vec<String> = Vec::new();
    let mut own_only = false;
    let mut read_deps: Vec<String> = Vec::new();
    let mut allowed: Vec<String> = Vec::new();
    let mut args = std::env::args().skip(1);
    while let Some(a) = args.next() {
        match a.as_str() {
            "--include-tests" | "--tests" | "-tests" => include_tests = true,
            "--no-deps" => deps = false,
            // the crates that a model declares: their bodies are not read (the crate name, with `-` or `_`: cargo reads them alike)
            "--body-replaced" => match args.next() {
                Some(c) if !c.is_empty() => body_replaced.push(c),
                // default-ok: not a syntax kind: argument parsing
                _ => {
                    eprintln!("rivus-rust: --body-replaced needs the name of a crate");
                    return ExitCode::from(2);
                }
            },
            "--own-packages-only" => own_only = true,
            "--read-dep" | "--allow-deps-under" => match args.next() {
                Some(v) if !v.is_empty() => {
                    if a == "--read-dep" {
                        read_deps.push(v);
                    } else {
                        allowed.push(v);
                    }
                }
                // default-ok: not a syntax kind: argument parsing
                _ => {
                    eprintln!("rivus-rust: {} needs a value", a);
                    return ExitCode::from(2);
                }
            },
            // what the isolated run asks: the lock file is not written, and nothing is fetched
            "--locked" => cargo_flags.push("--locked"),
            "--offline" => cargo_flags.push("--offline"),
            // default-ok: not a syntax kind: argument parsing
            _ => dir = Some(a),
        }
    }
    let dir = dir.unwrap_or_else(|| ".".into());
    let root = match std::fs::canonicalize(&dir) {
        Ok(p) => p,
        Err(e) => {
            eprintln!("rivus-rust: {}: {}", dir, e);
            return ExitCode::from(2);
        }
    };
    // A directory only this process can use (see ScratchDir); it is removed on every way out of this function.
    let scratch = match ScratchDir::create() {
        Ok(d) => d,
        Err(e) => {
            eprintln!("rivus-rust: cannot make a directory to work in: {}", e);
            return ExitCode::from(1);
        }
    };
    let tmp = scratch.path().to_path_buf();
    let frags = tmp.join("fragments");
    if let Err(e) = std::fs::create_dir_all(&frags) {
        eprintln!("rivus-rust: cannot make {}: {}", frags.display(), e);
        return ExitCode::from(1);
    }
    let exe = std::env::current_exe().expect("the path of the extractor");
    let target = match target_from(std::env::var_os("RIVUS_RUST_TARGET").as_deref()) {
        Ok(t) => t,
        Err(e) => {
            eprintln!("rivus-rust: {}", e);
            return ExitCode::from(1);
        }
    };
    let target = target.as_str();
    // The toolchain has to be there: a missing one is said as that, not as code that does not compile.
    let sysroot = match Command::new("rustc").args(plus().iter().map(String::as_str).chain(["--print", "sysroot"])).output() {
        Ok(o) if o.status.success() => String::from_utf8_lossy(&o.stdout).trim().to_string(),
        r => {
            let why = match r {
                Ok(o) => String::from_utf8_lossy(&o.stderr).trim().to_string(),
                Err(e) => format!("cannot run rustc: {}", e),
            };
            eprintln!("rivus-rust: the toolchain {} is needed ({}); install it:", TOOLCHAIN, why);
            eprintln!("  rustup toolchain install {} --profile minimal -c rustc-dev -c llvm-tools -c rust-src -t {}", TOOLCHAIN, target);
            return ExitCode::from(1);
        }
    };
    // The `rust-std` of the target has to be there: a missing one is said as that, not as an error of the code (and not by falling back to the host).
    let target_ok = match Command::new("rustc").args(plus().iter().map(String::as_str).chain(["--print", "target-libdir", "--target", target])).output() {
        Ok(o) if o.status.success() => {
            let dir = String::from_utf8_lossy(&o.stdout).trim().to_string();
            std::fs::read_dir(&dir).map(|mut d| d.next().is_some()).unwrap_or(false)
        }
        // default-ok: not a syntax kind: rustc could not say where the library of the target is (the check below then fails the same way)
        _ => false,
    };
    if !target_ok {
        eprintln!("rivus-rust: the standard library of the target {} is needed (rust-std of the toolchain {}, which is {}); install it:", target, TOOLCHAIN, sysroot);
        eprintln!("  {}", target_add_hint(&sysroot, target));
        return ExitCode::from(1);
    }
    // the library path of the compiler goes in front of what the environment has, which stays
    let with_lib = |var: &str| -> String {
        let lib = format!("{}/lib", sysroot);
        match std::env::var(var) {
            Ok(old) if !old.is_empty() => format!("{}:{}", lib, old),
            // default-ok: not a syntax kind: the environment variable is not set
            _ => lib,
        }
    };

    let mut check = vec!["check", "--workspace", "--quiet", "--target", target];
    if include_tests {
        check.push("--all-targets");
    }
    let extra_flags: Vec<String> = cargo_flags.iter().map(|f| f.to_string()).collect();
    check.extend(cargo_flags);
    // With the dependencies, the driver stands in for rustc for every crate (cargo
    // tells the members of the workspace apart); without, for the members only.
    let wrapper = if deps { "RUSTC_WRAPPER" } else { "RUSTC_WORKSPACE_WRAPPER" };
    // without the dependencies the driver stands in for the members only, so there is no crate to tell apart
    let path_deps = if deps { path_dependency_dirs(&root, &tmp, &extra_flags) } else { Vec::new() };
    let read_dirs = if own_only {
        // without the metadata nothing can say which crates are the project's: reading all of them, or none, would be a
        // result of other code than was asked for
        match read_dirs(&root, &tmp, &extra_flags, &read_deps, &allowed) {
            Ok(d) => d,
            Err(e) => {
                eprintln!("rivus-rust: {}", e);
                return ExitCode::from(1);
            }
        }
    } else {
        Vec::new()
    };
    // cargo's own messages go to the standard error as they are; they are also kept, to name the crate that did not compile
    let mut cmd = Command::new("cargo");
    cmd.args(plus())
        .args(&check)
        .current_dir(&root)
        .env("CARGO_TARGET_DIR", tmp.join("target"))
        .env(wrapper, &exe)
        .env("RIVUS_RUST_DRIVER", "1")
        .env("RIVUS_IR_DIR", &frags)
        .env("RIVUS_ROOT", &root)
        .env("RIVUS_BODY_REPLACED", body_replaced.join("\n"))
        .env("RIVUS_PATH_DEPS", path_deps.join("\n"))
        .env("RIVUS_READ_DIRS", read_dirs.join("\n"))
        .env("DYLD_FALLBACK_LIBRARY_PATH", with_lib("DYLD_FALLBACK_LIBRARY_PATH"))
        .env("LD_LIBRARY_PATH", with_lib("LD_LIBRARY_PATH"))
        // The standard output of this process is the stream of the IR, and cargo passes on what the code of the project prints while it
        // is compiled (a `println!` in a proc macro runs in the compiler, whose output cargo forwards): it goes to the standard error,
        // so that a line that is not ours never gets into the stream.
        .stdout(std::process::Stdio::from(std::io::stderr()))
        .stderr(std::process::Stdio::piped());
    if own_only {
        cmd.env("RIVUS_OWN_ONLY", "1");
    } else {
        cmd.env_remove("RIVUS_OWN_ONLY");
    }
    let started = std::time::Instant::now();
    let status = run_tee_stderr(&mut cmd);
    let cargo_check = started.elapsed();
    match status {
        Ok((s, _)) if s.success() => {}
        Ok((s, errs)) => {
            let msg = match failed_crate(&errs) {
                Some(name) => {
                    let known = crate_versions(&root, &tmp, &name, &extra_flags);
                    compile_failure_message(&s.to_string(), &name, &known, deps && !nightly_feature_error(&errs))
                }
                None => format!("rivus-rust: cargo check failed ({}): the code has to compile", s),
            };
            eprintln!("{}", msg);
            return ExitCode::from(1);
        }
        Err(e) => {
            eprintln!("rivus-rust: cannot run cargo: {}", e);
            return ExitCode::from(1);
        }
    }
    // a fragments directory that cannot be listed is a program that is gone: the stream would be the header alone
    let files = match fragment_files(&frags) {
        Ok(f) => f,
        Err(e) => {
            eprintln!("rivus-rust: cannot read the extracted code in {}: {}", frags.display(), e);
            return ExitCode::from(1);
        }
    };
    let started = std::time::Instant::now();
    let packages = merge(files);
    let merged = started.elapsed();
    // this extractor marks what only its crate can call (`private`) and what another program can call (`external_entry`)
    println!("{}", json!({"kind": "caller_marks", "caller_marks": true}));
    if !include_tests {
        // What is not built: the tests, examples and benchmarks of the workspace, and the dependencies declared for
        // development only (cargo check does not compile them without --all-targets). The build scripts are not
        // extracted either (is_build_script), and the crates they need only run at build time.
        if let Some(v) = tests_skipped(&root, &tmp) {
            println!("{}", json!({"kind": "tests_skipped", "tests_skipped": v}));
        }
    }
    // What the extraction cost, for the core (stats.extract): the last line of the standard error that starts so.
    eprintln!(
        "rivus-extract-stats: {}",
        json!({"stage_ms": {"cargo_check": cargo_check.as_millis() as u64, "merge": merged.as_millis() as u64}, "packages": packages})
    );
    ExitCode::SUCCESS
}

thread_local! {
    /// Set while a conversion runs under `guarded`: the hook of panics keeps the message and says nothing.
    static GUARDED: std::cell::Cell<bool> = const { std::cell::Cell::new(false) };
    /// The message (first line) and the place of the last panic under `guarded`.
    static LAST_PANIC: std::cell::RefCell<String> = const { std::cell::RefCell::new(String::new()) };
}

/// Puts a hook of panics in (once): a panic under `guarded` is not written (its first line and place are kept for the
/// summary line and for fn_skipped; RIVUS_RUST_PANIC_VERBOSE=1 writes it as it is); a panic anywhere else goes to the hook
/// that was there.
fn install_panic_hook() {
    static ONCE: std::sync::Once = std::sync::Once::new();
    ONCE.call_once(|| {
        let prev = std::panic::take_hook();
        std::panic::set_hook(Box::new(move |info| {
            if GUARDED.with(|g| g.get()) {
                LAST_PANIC.with(|m| *m.borrow_mut() = panic_summary(info));
                if std::env::var_os("RIVUS_RUST_PANIC_VERBOSE").is_none() {
                    return;
                }
            }
            prev(info);
        }));
    });
}

fn panic_summary(info: &std::panic::PanicHookInfo<'_>) -> String {
    let payload = info.payload();
    let msg = payload.downcast_ref::<&str>().map(|s| s.to_string()).or_else(|| payload.downcast_ref::<String>().cloned()).unwrap_or_else(|| "a panic".to_string());
    let first = msg.lines().next().unwrap_or("").to_string();
    match info.location() {
        // the place in the source of the compiler, without the directory of the toolchain: `rustc_public/src/.../ty.rs:484`
        Some(l) => format!("{} (at {}:{})", first, l.file().rsplit("/compiler/").next().unwrap_or(l.file()), l.line()),
        None => first,
    }
}

/// Runs `f`; a panic in it is caught, and the first line of its message is the error. Only for what is read from rustc
/// after the queries are done (the conversion of a body to stable MIR and the lowering of it): a panic inside a query
/// leaves the query active, and the compiler aborts later (lower.rs, `resolve`). If it aborts, the crate fails as before.
fn guarded<T>(f: impl FnOnce() -> T) -> Result<T, String> {
    GUARDED.with(|g| g.set(true));
    let r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(f));
    GUARDED.with(|g| g.set(false));
    r.map_err(|_| LAST_PANIC.with(|m| std::mem::take(&mut *m.borrow_mut())))
}

/// How many skipped functions of a crate are said one by one on the standard error; the rest is counted in one line.
const SKIPPED_SAID: usize = 5;

/// One line for each of the first functions that were skipped, and one for the rest.
fn report_skipped(crate_name: &str, skipped: &[(String, String)]) {
    for (name, why) in skipped.iter().take(SKIPPED_SAID) {
        eprintln!("rivus-rust: skipped {} ({}): {}", name, crate_name, why);
    }
    if skipped.len() > SKIPPED_SAID {
        eprintln!("rivus-rust: ... and {} more functions skipped in {}", skipped.len() - SKIPPED_SAID, crate_name);
    }
}

/// Runs the command (its standard error piped) and passes its standard error on to ours line by line; returns the status and
/// the text of the standard error.
fn run_tee_stderr(cmd: &mut Command) -> std::io::Result<(std::process::ExitStatus, String)> {
    use std::io::{BufRead, Write};
    let mut child = cmd.spawn()?;
    let mut all = String::new();
    if let Some(e) = child.stderr.take() {
        let mut r = std::io::BufReader::new(e);
        let mut line = Vec::new();
        loop {
            line.clear();
            match r.read_until(b'\n', &mut line) {
                Ok(0) | Err(_) => break,
                Ok(_) => {
                    let _ = std::io::stderr().write_all(&line);
                    all.push_str(&String::from_utf8_lossy(&line));
                }
            }
        }
    }
    Ok((child.wait()?, all))
}

/// The name of the crate that cargo says it could not compile: "error: could not compile `NAME` (lib)" (the first one).
fn failed_crate(stderr: &str) -> Option<String> {
    for l in stderr.lines() {
        if let Some(rest) = l.trim_start().strip_prefix("error: could not compile `") {
            if let Some(end) = rest.find('`') {
                return Some(rest[..end].to_string());
            }
        }
    }
    None
}

/// What `cargo metadata` knows of the packages with this name: (version, is a member of the workspace).
fn crate_versions(root: &Path, tmp: &Path, name: &str, flags: &[String]) -> Vec<(String, bool)> {
    let out = Command::new("cargo")
        .args(plus())
        .args(["metadata", "--format-version", "1"])
        .args(flags)
        .current_dir(root)
        .env("CARGO_TARGET_DIR", tmp.join("target"))
        .output();
    let Ok(out) = out else { return Vec::new() };
    if !out.status.success() {
        return Vec::new();
    }
    let Ok(meta) = serde_json::from_slice::<Value>(&out.stdout) else { return Vec::new() };
    let members: HashSet<&str> = meta["workspace_members"].as_array().into_iter().flatten().filter_map(|m| m.as_str()).collect();
    let mut found = Vec::new();
    for p in meta["packages"].as_array().into_iter().flatten() {
        if p["name"].as_str() == Some(name) {
            let version = p["version"].as_str().unwrap_or("").to_string();
            let member = p["id"].as_str().map_or(false, |id| members.contains(id));
            found.push((version, member));
        }
    }
    found
}

/// A dependency that uses a feature the nightly of the extractor no longer has (E0635, as an old proc-macro2 does): reading
/// without the dependencies does not help, because a proc macro is compiled all the same.
fn nightly_feature_error(stderr: &str) -> bool {
    stderr.contains("E0635")
}

/// The last message when cargo check fails and the crate that did not compile is known: a crate of the workspace is the
/// code of the user; a dependency is not (it is the extractor, or the compiler under it, that stopped on it).
fn compile_failure_message(status: &str, name: &str, known: &[(String, bool)], deps: bool) -> String {
    if known.iter().any(|(_, member)| *member) {
        return format!("rivus-rust: cargo check failed ({}): the crate {} of the project does not compile; the code has to compile", status, name);
    }
    let versions: Vec<&str> = known.iter().map(|(v, _)| v.as_str()).collect();
    let what = if versions.is_empty() { name.to_string() } else { format!("{} {}", name, versions.join(", ")) };
    let hint = if deps { " The project can be read without its dependencies: -no-deps." } else { "" };
    format!(
        "rivus-rust: cargo check failed ({}): the dependency {} did not compile under the extractor. This is not a fault of the code of the project: the extractor (or the compiler it uses, {}) stops on that crate; the lines above say how.{}",
        status, what, TOOLCHAIN, hint
    )
}

/// The targets that `cargo check` leaves out without `--include-tests` (kind test, example, bench), and the
/// dependencies declared under `[dev-dependencies]` only, read from `cargo metadata --no-deps`. None when
/// cargo does not say.
fn tests_skipped(root: &Path, tmp: &Path) -> Option<serde_json::Value> {
    let out = Command::new("cargo")
        .args(plus())
        .args(["metadata", "--no-deps", "--format-version", "1"])
        .current_dir(root)
        .env("CARGO_TARGET_DIR", tmp.join("target"))
        .output()
        .ok()?;
    if !out.status.success() {
        return None;
    }
    let meta: serde_json::Value = serde_json::from_slice(&out.stdout).ok()?;
    let mut targets = 0;
    let mut dev: std::collections::BTreeSet<String> = Default::default();
    let mut prod: std::collections::BTreeSet<String> = Default::default();
    for p in meta["packages"].as_array()? {
        if let Some(a) = p["name"].as_str() {
            prod.insert(a.to_string());
        }
        for t in p["targets"].as_array().into_iter().flatten() {
            if t["kind"].as_array().into_iter().flatten().any(|k| matches!(k.as_str(), Some("test") | Some("example") | Some("bench"))) {
                targets += 1;
            }
        }
        for d in p["dependencies"].as_array().into_iter().flatten() {
            let name = d["name"].as_str().unwrap_or("").to_string();
            if d["kind"].as_str() == Some("dev") {
                dev.insert(name);
            } else {
                prod.insert(name);
            }
        }
    }
    let names: Vec<String> = dev.difference(&prod).cloned().collect();
    if targets == 0 && names.is_empty() {
        return None;
    }
    Some(json!({"files": 0, "targets": targets, "dev_dependencies": names.len(), "dev_dependency_names": names.iter().take(50).collect::<Vec<_>>()}))
}

/// The files the driver wrote, in name order. A directory that cannot be read, or an entry that cannot be
/// read, is an error: nothing of the program may go missing without a trace.
fn fragment_files(frags: &Path) -> std::io::Result<Vec<PathBuf>> {
    let mut files = Vec::new();
    for e in std::fs::read_dir(frags)? {
        files.push(e?.path());
    }
    files.sort();
    Ok(files)
}

/// The crate a fragment is of, and whether it is the test build of it (`<crate>-test-<pid>.jsonl`).
fn fragment_origin(path: &Path) -> (String, bool) {
    let stem = path.file_stem().map(|s| s.to_string_lossy().to_string()).unwrap_or_default();
    let name = match stem.rsplit_once('-') {
        Some((n, _pid)) => n.to_string(),
        None => stem,
    };
    match name.strip_suffix("-test") {
        Some(c) => (c.to_string(), true),
        None => (name, false),
    }
}

/// Writes the stream: the header, the functions (a function the workspace
/// compiled twice, as a library and as a test, once), and the rest.
/// Returns what each crate has in the stream (the records of `stats.extract`): its files, functions and bytes of IR.
fn merge(files: Vec<PathBuf>) -> Vec<Value> {
    println!("{}", json!({"schema_version": irjson::SCHEMA_VERSION}));
    // One function per name. Two crates that have a function of the same name (the same crate in two
    // versions that do not agree, or the library and its tests) cannot both be the program: the choice is
    // by the content, not by the order the compiler processes (a process number in a file name), and it is said.
    let mut funcs: std::collections::BTreeMap<String, String> = std::collections::BTreeMap::new();
    // where each function came from: the crate, and whether it is a test build of it
    let mut origin: std::collections::HashMap<String, (String, bool)> = std::collections::HashMap::new();
    // whether each kept function is of a dependency, and its file
    let mut heads: std::collections::HashMap<String, (bool, String)> = std::collections::HashMap::new();
    let mut conflicts: Vec<String> = Vec::new();
    let mut rest = Vec::new();
    // the functions of the crates that are not read (body_not_read): their names take part in the linking, and nothing else of them
    // (a crate can be built twice, with other features or for another target: the unit is one, and its functions are counted by name)
    let mut unread: std::collections::BTreeMap<String, std::collections::BTreeSet<String>> = std::collections::BTreeMap::new();
    // of those, the ones that `--own-packages-only` left out: they are said by name (dep_not_read), not as declared ones
    let mut left_out: std::collections::BTreeSet<String> = std::collections::BTreeSet::new();
    for f in files {
        let from = fragment_origin(&f);
        let text = match std::fs::read_to_string(&f) {
            Ok(t) => t,
            Err(e) => {
                // a crate that is not read is a crate that is gone from the program: the core records it
                eprintln!("rivus-rust: cannot read {}: {}", f.display(), e);
                rest.push(json!({"kind": "load_error", "load_error": {"package": f.display().to_string(), "message": format!("the extracted code of a crate could not be read: {}", e)}}).to_string());
                continue;
            }
        };
        for line in text.lines() {
            let Ok(v) = serde_json::from_str::<Value>(line) else {
                // a line that is cut (the driver was killed while it wrote)
                rest.push(json!({"kind": "load_error", "load_error": {"package": f.display().to_string(), "message": "a line of the extracted code is broken (a driver that was stopped?)"}}).to_string());
                continue;
            };
            if v["kind"] == "func" {
                let id = v["func"]["id"].as_str().unwrap_or("").to_string();
                let head = (v["func"]["dep"] == true, v["func"]["file"].as_str().unwrap_or("").to_string());
                match funcs.get(&id) {
                    None => {
                        origin.insert(id.clone(), from.clone());
                        heads.insert(id.clone(), head);
                        funcs.insert(id, line.to_string());
                    }
                    Some(old) if old == line => {}
                    Some(old) => {
                        let was = origin.get(&id).cloned().unwrap_or_default();
                        if was.0 == from.0 && was.1 != from.1 {
                            // the library and its tests are one crate, built twice: the test build has the code of
                            // the library and what the tests add (the closures and impls the calls may reach), so it stays
                            if from.1 {
                                origin.insert(id.clone(), from.clone());
                                heads.insert(id.clone(), head);
                                funcs.insert(id, line.to_string());
                            }
                        } else {
                            // not the same function: the smaller line stays, whichever came first
                            conflicts.push(id.clone());
                            if line < old.as_str() {
                                origin.insert(id.clone(), from.clone());
                                heads.insert(id.clone(), head);
                                funcs.insert(id, line.to_string());
                            }
                        }
                    }
                }
            } else if v["kind"] == "body_not_read" {
                let unit = v["body_not_read"]["unit"].as_str().unwrap_or("").to_string();
                let names = v["body_not_read"]["names"].as_array().into_iter().flatten().filter_map(|n| n.as_str().map(String::from));
                if v["body_not_read"]["left_out"] == true {
                    left_out.insert(unit.clone());
                }
                unread.entry(unit).or_default().extend(names);
            } else {
                rest.push(line.to_string());
            }
        }
    }
    for (unit, names) in &unread {
        if left_out.contains(unit) {
            rest.push(json!({"kind": "dep_not_read", "dep_not_read": unit}).to_string());
            continue;
        }
        rest.push(json!({"kind": "body_not_read", "body_not_read": {"unit": unit, "functions": names.len()}}).to_string());
    }
    rest.extend(link_across_crates(&mut funcs, unread.into_values().flatten().collect()));
    // by crate and whether it is a dependency: the files, the number of functions and the bytes of their lines
    let mut packages: std::collections::BTreeMap<(String, bool), (std::collections::BTreeSet<&str>, u64, u64)> = std::collections::BTreeMap::new();
    for (id, l) in &funcs {
        println!("{}", l);
        let krate = origin.get(id).map(|o| o.0.clone()).unwrap_or_default();
        let (dep, file) = heads.get(id).map(|h| (h.0, h.1.as_str())).unwrap_or((false, ""));
        let p = packages.entry((krate, dep)).or_default();
        if !file.is_empty() {
            p.0.insert(file);
        }
        p.1 += 1;
        p.2 += l.len() as u64 + 1;
    }
    // the first twenty are named; the total is said, so that the size of it is known
    let total = conflicts.len();
    for id in conflicts.into_iter().take(20) {
        println!(
            "{}",
            json!({"kind": "load_error", "load_error": {"package": id, "message": format!("two crates have a function of this name and they differ (a crate in two versions?): one of them is in the program ({} such functions in all)", total)}})
        );
    }
    if total > 20 {
        println!(
            "{}",
            json!({"kind": "load_error", "load_error": {"package": "(crates in two versions)", "message": format!("{} functions have a name that two crates share and they differ; only the first 20 are named", total)}})
        );
    }
    // The records are alone (the reader takes each by its kind): they are written in the order of their text, not in the
    // order of the fragments. A package with a library and a binary of one name has two fragments of that name, and which
    // comes first is by the number of the process (and `999` is after `1000`), so the stream would differ from run to run.
    rest.sort();
    for l in rest {
        println!("{}", l);
    }
    packages
        .into_iter()
        .map(|((krate, dep), (files, functions, bytes))| json!({"package": krate, "dep": dep, "files": files.len(), "functions": functions, "ir_bytes": bytes}))
        .collect()
}

/// The internal marks of the trait that a function or a call is of, by where the trait is defined (`traitdef.rs`). The
/// one on a function (an impl of a trait) is at the top of its record; the one on a call is in its `callee`, next to
/// `by_trait`. `link_across_crates` reads and removes them: they are not fields of the stream that is written (the
/// reader of the core stops on a field that it does not know).
const IMPL_TRAIT_MARK: &str = "impl_trait_def";
const CALL_TRAIT_MARK: &str = "by_trait_def";

/// Where the first string field `key` is in a line of JSON: the range of the field (with one comma next to it) and its value.
/// The line is not parsed: the field is searched by its text, which cannot be inside a string of the line (a quote in a
/// string is written `\"`, so the text `"key":"` does not occur in one).
fn find_mark(line: &str, key: &str) -> Option<(usize, usize, String)> {
    let pat = format!("\"{}\":\"", key);
    let start = line.find(&pat)?;
    let value_start = start + pat.len() - 1;
    let bytes = line.as_bytes();
    let mut i = value_start + 1;
    while i < bytes.len() && bytes[i] != b'"' {
        i += if bytes[i] == b'\\' { 2 } else { 1 };
    }
    if i >= bytes.len() {
        return None;
    }
    let value: String = serde_json::from_str(&line[value_start..=i]).ok()?;
    let end = i + 1;
    Some(if line[..start].ends_with(',') {
        (start - 1, end, value)
    } else if line[end..].starts_with(',') {
        (start, end + 1, value)
    } else {
        (start, end, value)
    })
}

/// The line without any field `key`.
fn strip_marks(line: &str, key: &str) -> String {
    let mut out = line.to_string();
    while let Some((a, b, _)) = find_mark(&out, key) {
        out.replace_range(a..b, "");
    }
    out
}

/// Whether the impl `name` (`<T as path::Trait>::method`) is of the trait that the call names. When the call says where its trait is
/// defined and the impl says where its trait is, those are compared (the same crate and path, whatever name each of them uses for
/// the trait); when either could not be told, the names are compared as before (`same_trait`).
fn impl_is_of_trait(called_def: Option<&str>, impl_def: Option<&str>, name: &str, suffix: &str, trait_path: &str) -> bool {
    if let (Some(c), Some(i)) = (called_def, impl_def) {
        return c == i;
    }
    lower::impl_of_trait(name, suffix).map_or(false, |t| lower::same_trait(t, trait_path))
}

/// The calls through a trait (`dyn Trait`, a type parameter) and the drops of values of another crate, which
/// one crate cannot resolve: it knows the impls of its own functions only. Here every crate is in, so the
/// candidates are the impls of the whole program, and the marks the lowering left are removed.
fn link_across_crates(funcs: &mut std::collections::BTreeMap<String, String>, unread: Vec<String>) -> Vec<String> {
    let mut unlinked: Vec<String> = Vec::new();
    let mut by_method: std::collections::HashMap<String, Vec<String>> = std::collections::HashMap::new();
    let mut drops: std::collections::HashMap<String, Vec<String>> = std::collections::HashMap::new();
    const DROP_TAIL: &str = " as std::ops::Drop>::drop";
    // the names of the functions that are read and of the ones that are not (in one order: the first impl of a drop is the same
    // with and without the crate being read)
    // where the trait of each impl is defined (the mark on the function, removed here from every line, one that cannot be read too).
    // The line is searched by its text, as `by_trait` and `drop_of` are: the lines of the functions are not parsed for this
    let mut impl_def: std::collections::HashMap<String, String> = std::collections::HashMap::new();
    for (id, line) in funcs.iter_mut() {
        if let Some((a, b, v)) = find_mark(line, IMPL_TRAIT_MARK) {
            line.replace_range(a..b, "");
            impl_def.insert(id.clone(), v);
        }
    }
    let mut all: Vec<&String> = funcs.keys().chain(unread.iter()).collect();
    all.sort();
    all.dedup();
    for id in all {
        if !id.starts_with('<') {
            continue;
        }
        if let Some((_, method)) = id.rsplit_once(">::") {
            by_method.entry(method.to_string()).or_default().push(id.clone());
        }
        if id.ends_with(DROP_TAIL) {
            let inner = &id[1..id.len() - DROP_TAIL.len()];
            drops.entry(lower::type_head(inner).to_string()).or_default().push(id.clone());
        }
    }
    let ids: HashSet<String> = funcs.keys().cloned().chain(unread).collect();
    for (id, line) in funcs.iter_mut() {
        if !line.contains("\"by_trait\"") && !line.contains("\"drop_of\"") {
            continue;
        }
        let Ok(mut v) = serde_json::from_str::<Value>(line) else {
            // the line stays as it is (reported as unread), without the marks of its calls: they are not fields of the stream
            *line = strip_marks(line, CALL_TRAIT_MARK);
            unlinked.push(json!({"kind": "load_error", "load_error": {"package": id, "message": "the calls through a trait and the drops of this function could not be linked across the crates: its stream line is not readable", "unread": true, "func": id}}).to_string());
            continue;
        };
        let Some(blocks) = v["func"]["blocks"].as_array_mut() else { continue };
        for b in blocks {
            let Some(instrs) = b["instrs"].as_array_mut() else { continue };
            for in_ in instrs {
                let Some(callee) = in_.get_mut("callee").and_then(|c| c.as_object_mut()) else { continue };
                let called_def = callee.remove(CALL_TRAIT_MARK).and_then(|d| d.as_str().map(String::from));
                if callee.remove("by_trait").is_some() {
                    let sym = callee.get("symbol").and_then(|s| s.as_str()).unwrap_or("").to_string();
                    let mut cands: Vec<String> = callee.get("candidates").and_then(|c| c.as_array()).map(|a| a.iter().filter_map(|x| x.as_str().map(String::from)).collect()).unwrap_or_default();
                    if let Some((trait_path, method)) = sym.rsplit_once("::") {
                        let suffix = format!(">::{}", method);
                        for n in by_method.get(method).map(|v| v.as_slice()).unwrap_or(&[]) {
                            if impl_is_of_trait(called_def.as_deref(), impl_def.get(n).map(|s| s.as_str()), n, &suffix, trait_path) {
                                cands.push(n.clone());
                            }
                        }
                    }
                    // the default body of the method, which an impl that does not override it uses
                    if ids.contains(&sym) {
                        cands.push(sym.clone());
                    }
                    cands.sort();
                    cands.dedup();
                    callee.insert("candidates".into(), json!(cands));
                }
                if let Some(want) = callee.remove("drop_of") {
                    let found = want.as_str().and_then(|w| drops.get(w)).cloned().unwrap_or_default();
                    match found.first() {
                        Some(name) => {
                            callee.clear();
                            callee.insert("kind".into(), json!("static"));
                            callee.insert("func".into(), json!(name));
                            callee.insert("symbol".into(), json!("std::ops::Drop::drop"));
                        }
                        None => {
                            // no impl: the call is not made (a value that nothing runs a destructor for)
                            let pos = in_["pos"].clone();
                            let dst = in_["dsts"].clone();
                            *in_ = json!({"op": "const", "dsts": dst, "const": {"kind": "nil"}, "pos": pos});
                        }
                    }
                }
            }
        }
        *line = v.to_string();
    }
    unlinked
}

#[cfg(test)]
mod tests {
    use super::*;

    fn args(v: &[&str]) -> Vec<String> {
        v.iter().map(|s| s.to_string()).collect()
    }

    #[test]
    fn the_target_is_the_default_unless_a_valid_one_is_chosen() {
        use std::ffi::OsStr;
        assert_eq!(target_from(None).unwrap(), "x86_64-unknown-linux-gnu");
        assert_eq!(target_from(Some(OsStr::new(""))).unwrap(), "x86_64-unknown-linux-gnu");
        assert_eq!(target_from(Some(OsStr::new("aarch64-apple-darwin"))).unwrap(), "aarch64-apple-darwin");
        for bad in ["a b", "x86_64\n", "-C", "a;b", "a\u{1b}[0m", "../x", &"a".repeat(101)] {
            assert!(target_from(Some(OsStr::new(bad))).is_err(), "{:?}", bad);
        }
    }

    #[test]
    fn the_install_hint_names_the_rustup_home_of_the_toolchain() {
        let h = target_add_hint("/opt/homebrew/var/rivus/rustup/toolchains/nightly-x-aarch64-apple-darwin", "x86_64-unknown-linux-gnu");
        assert!(h.starts_with("RUSTUP_HOME=/opt/homebrew/var/rivus/rustup rustup target add x86_64-unknown-linux-gnu --toolchain "), "{}", h);
        let h = target_add_hint("/somewhere/else", "x86_64-unknown-linux-gnu");
        assert!(h.starts_with("rustup target add x86_64-unknown-linux-gnu --toolchain "), "{}", h);
    }

    // the library and its test build are one crate, told apart by the name of the fragment
    #[test]
    fn a_fragment_says_its_crate_and_whether_it_is_a_test_build() {
        assert_eq!(fragment_origin(Path::new("/t/frags/app-1234.jsonl")), ("app".to_string(), false));
        assert_eq!(fragment_origin(Path::new("/t/frags/app-test-1234.jsonl")), ("app".to_string(), true));
        assert_eq!(fragment_origin(Path::new("/t/frags/my_crate-test-7.jsonl")), ("my_crate".to_string(), true));
    }

    #[test]
    fn the_scratch_directory_is_private_exclusive_and_removed() {
        let (a, b) = (ScratchDir::create().unwrap(), ScratchDir::create().unwrap());
        assert_ne!(a.path(), b.path());
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            assert_eq!(std::fs::metadata(a.path()).unwrap().permissions().mode() & 0o777, 0o700);
        }
        // a directory that exists is not taken over, and neither is a link
        assert_eq!(make_private_dir(a.path()).unwrap_err().kind(), std::io::ErrorKind::AlreadyExists);
        #[cfg(unix)]
        {
            let link = std::env::temp_dir().join(format!("rivus-rust-test-link-{}", unpredictable()));
            std::os::unix::fs::symlink(a.path(), &link).unwrap();
            assert!(make_private_dir(&link).is_err());
            std::fs::remove_file(&link).unwrap();
        }
        let path = a.path().to_path_buf();
        drop(a);
        assert!(!path.exists(), "the directory is left behind");
    }

    // a directory that cannot be listed gave a stream of the header alone and the exit code 0
    #[test]
    fn a_fragment_directory_that_cannot_be_read_is_an_error() {
        let dir = ScratchDir::create().unwrap();
        std::fs::write(dir.path().join("b"), "").unwrap();
        std::fs::write(dir.path().join("a"), "").unwrap();
        let names: Vec<_> = fragment_files(dir.path()).unwrap().iter().map(|p| p.file_name().unwrap().to_string_lossy().to_string()).collect();
        assert_eq!(names, ["a", "b"]);
        assert!(fragment_files(&dir.path().join("gone")).is_err());
    }

    // a build script of another name was read as shipped code, and its main became an entry
    #[test]
    fn a_build_script_of_any_name_is_one() {
        // (cargo gives `--crate-type bin` to the build script of any name: `build = "codegen.rs"` gives `--crate-name build_script_codegen`)
        assert!(is_build_script(&args(&["rustc", "--crate-name", "build_script_build", "build.rs", "--crate-type", "bin"])));
        assert!(is_build_script(&args(&["rustc", "--crate-name", "build_script_codegen", "codegen.rs", "--crate-type", "bin"])));
        assert!(!is_build_script(&args(&["rustc", "--crate-name", "mylib", "src/lib.rs"])));
    }

    // a library of the workspace that is named like a build script is code of the program (it was not read, and nothing said so)
    #[test]
    fn a_crate_that_is_named_like_a_build_script_and_is_not_a_program_is_not_one() {
        assert!(is_build_script(&args(&["rustc", "--crate-name", "build_script_build", "build.rs", "--crate-type", "bin"])));
        assert!(is_build_script(&args(&["rustc", "--crate-name", "build_script_build", "build.rs", "--crate-type=bin"])));
        assert!(!is_build_script(&args(&["rustc", "--crate-name", "build_script_utils", "src/lib.rs", "--crate-type", "lib"])));
        assert!(!is_build_script(&args(&["rustc", "--crate-name", "build_script_utils", "src/lib.rs", "--crate-type", "rlib"])));
    }

    // cargo names the crate of a build script `build_script_<the name of its file>` and gives it `--crate-type bin`; the crate of a package or a
    // target of the workspace has the name that was written in its Cargo.toml: a program that only starts with the same words is code of the
    // project (it was not read, and nothing said so)
    #[test]
    fn a_program_or_a_library_that_is_named_like_a_build_script_is_not_one() {
        // an ordinary binary of the workspace
        assert!(!is_build_script(&args(&["rustc", "--crate-name", "build_script_runner", "src/main.rs", "--crate-type", "bin"])));
        // a library whose name is exactly the name of the build script (the words alone were enough before)
        assert!(!is_build_script(&args(&["rustc", "--crate-name", "build_script_build", "src/lib.rs", "--crate-type", "lib"])));
        assert!(!is_build_script(&args(&["rustc", "--crate-name", "build_script_main", "src/lib.rs", "--crate-type", "rlib"])));
        // a binary under src/bin whose file name is not the one the name says
        assert!(!is_build_script(&args(&["rustc", "--crate-name", "build_script_x", "src/bin/build_script_x.rs", "--crate-type", "bin"])));
    }

    #[test]
    fn a_build_script_is_found_by_the_name_that_its_file_gives_it() {
        assert!(is_build_script(&args(&["rustc", "--crate-name", "build_script_build", "--edition=2021", "build.rs", "--crate-type", "bin"])));
        assert!(is_build_script(&args(&["rustc", "--crate-name=build_script_build", "build.rs", "--crate-type=bin"])));
        // `build = "build/main.rs"`
        assert!(is_build_script(&args(&["rustc", "--crate-name", "build_script_main", "build/main.rs", "--crate-type", "bin"])));
        // the name of a crate has `_` where the file has `-`
        assert!(is_build_script(&args(&["rustc", "--crate-name", "build_script_build_gen", "build-gen.rs", "--crate-type", "bin"])));
        // no source file, or no name: not one
        assert!(!is_build_script(&args(&["rustc", "--crate-name", "build_script_build", "--crate-type", "bin"])));
        assert!(!is_build_script(&args(&["rustc", "build.rs", "--crate-type", "bin"])));
    }

    #[test]
    fn a_panic_under_guarded_is_caught_with_its_first_line_and_place_and_the_next_call_goes_on() {
        install_panic_hook();
        let e = guarded(|| -> u32 { unimplemented!("FIXME(x): lower\nmore") }).unwrap_err();
        assert!(e.starts_with("not implemented: FIXME(x): lower (at "), "{e}");
        assert!(!e.contains("more"), "{e}");
        assert_eq!(guarded(|| 7).unwrap(), 7);
    }

    const GOOGLE_AUTH: &str = "thread 'rustc' panicked at /rustc-dev/x/ty.rs:484:17:\nnot implemented: FIXME(async_closures): Lower these to SMIR\nerror: could not compile `google-cloud-auth` (lib)\n\nCaused by:\n  process didn't exit successfully: `rivus-rust rustc --crate-name google_cloud_auth` (exit status: 101)\n";

    // --own-packages-only: the project's crates, the allowed ones and the named ones; a name that no package has stops the run
    #[test]
    fn the_crates_to_read_are_the_projects_own_and_the_named_ones() {
        let tmp = std::env::temp_dir().join(format!("rivus-ownonly-{}", std::process::id()));
        let _ = std::fs::remove_dir_all(&tmp);
        for d in ["app/member", "outside", "allowed/x", "registry/serde-json"] {
            std::fs::create_dir_all(tmp.join(d)).unwrap();
        }
        let tmp = std::fs::canonicalize(&tmp).unwrap();
        let root = tmp.join("app");
        let package = |name: &str, lib: &str, dir: &str, source: Value| {
            json!({"name": name, "source": source, "manifest_path": tmp.join(dir).join("Cargo.toml"), "targets": [{"kind": ["lib"], "name": lib}]})
        };
        let meta = json!({"packages": [
            package("member", "member", "app/member", Value::Null),
            package("out", "out", "outside", Value::Null),
            package("x", "x", "allowed/x", Value::Null),
            package("serde-json", "json_lib", "registry/serde-json", json!("registry+x")),
        ]});
        let dirs = |named: &[&str], allowed: &[PathBuf]| read_dirs_of(&meta, &root, &args(named), allowed);
        let at = |d: &[&str]| d.iter().map(|d| tmp.join(d).to_string_lossy().to_string()).collect::<Vec<_>>();
        assert_eq!(dirs(&[], &[]).unwrap(), at(&["app/member"]));
        assert_eq!(dirs(&["serde_json"], &[tmp.join("allowed")]).unwrap(), at(&["allowed/x", "app/member", "registry/serde-json"]));
        assert_eq!(dirs(&["json-lib"], &[]).unwrap(), at(&["app/member", "registry/serde-json"]));
        assert!(dirs(&["no_such"], &[]).is_err());
        let _ = std::fs::remove_dir_all(&tmp);
    }

    // `ext = { path = "ext" }` of a package that has no `[workspace]` is not a member: it is told apart by cargo metadata (no `source`), and
    // only what lies under the project counts (a path outside it, a crate of a registry and a member do not)
    #[test]
    fn a_path_dependency_under_the_project_is_told_apart() {
        let tmp = std::env::temp_dir().join(format!("rivus-pathdep-{}", std::process::id()));
        let _ = std::fs::remove_dir_all(&tmp);
        let root = tmp.join("app");
        for d in ["app", "app/ext", "app/member", "outside", "app/vendored"] {
            std::fs::create_dir_all(tmp.join(d)).unwrap();
        }
        let root = std::fs::canonicalize(&root).unwrap();
        let at = |d: &str| std::fs::canonicalize(tmp.join(d)).unwrap().join("Cargo.toml").to_string_lossy().to_string();
        let meta = json!({
            "workspace_members": ["path+file:///app#app@0.0.0"],
            "packages": [
                {"id": "path+file:///app#app@0.0.0", "source": null, "manifest_path": at("app")},
                {"id": "path+file:///app/ext#ext@0.0.0", "source": null, "manifest_path": at("app/ext")},
                {"id": "path+file:///outside#out@0.0.0", "source": null, "manifest_path": at("outside")},
                {"id": "registry+x#serde@1.0.0", "source": "registry+https://github.com/rust-lang/crates.io-index", "manifest_path": at("app/vendored")},
            ],
        });
        let dirs = path_dependency_dirs_of(&meta, &root);
        let ext = std::fs::canonicalize(tmp.join("app/ext")).unwrap().to_string_lossy().to_string();
        assert_eq!(dirs, vec![ext.clone()]);
        let declared = dirs.join("\n");
        assert!(in_path_deps(&declared, &ext));
        assert!(!in_path_deps(&declared, &root.to_string_lossy()));
        assert!(!in_path_deps("", &ext));
        assert!(!in_path_deps(&declared, ""));
        let _ = std::fs::remove_dir_all(&tmp);
    }

    #[test]
    fn a_declared_crate_is_found_with_either_spelling_of_its_name() {
        assert!(body_replaced_crate("actix-web", "actix_web"));
        assert!(body_replaced_crate("serde\nactix_web", "actix_web"));
        assert!(body_replaced_crate("actix_web", "actix-web"));
        assert!(!body_replaced_crate("actix-web", "actix_web_codegen"));
        assert!(!body_replaced_crate("", ""));
        assert!(!body_replaced_crate("actix", "actix_web"));
    }

    #[test]
    fn the_failed_crate_is_the_one_cargo_names() {
        assert_eq!(failed_crate(GOOGLE_AUTH).as_deref(), Some("google-cloud-auth"));
        assert_eq!(failed_crate("error[E0433]: cannot find x\nerror: could not compile `f` (lib) due to 1 previous error\n").as_deref(), Some("f"));
        assert_eq!(failed_crate("warning: unused\n"), None);
    }

    #[test]
    fn a_dependency_that_does_not_compile_is_said_as_not_the_code_of_the_project() {
        let m = compile_failure_message("exit status: 101", "google-cloud-auth", &[("1.19.0".into(), false)], true);
        assert!(m.contains("the dependency google-cloud-auth 1.19.0"), "{m}");
        assert!(m.contains("not a fault of the code of the project"), "{m}");
        assert!(m.contains("-no-deps"), "{m}");
        assert!(!m.contains("the code has to compile"), "{m}");
        // already without the dependencies: no advice to leave them out
        assert!(!compile_failure_message("exit status: 101", "x", &[("1.0.0".into(), false)], false).contains("-no-deps"));
        assert!(nightly_feature_error("error[E0635]: unknown feature `proc_macro_span_shrink`"));
        assert!(!nightly_feature_error("error[E0308]: mismatched types"));
    }

    #[test]
    fn a_crate_of_the_project_is_still_the_code_that_has_to_compile() {
        let m = compile_failure_message("exit status: 101", "mine", &[("0.1.0".into(), true)], true);
        assert!(m.contains("the code has to compile"), "{m}");
        assert!(!m.contains("-no-deps"), "{m}");
    }

    // the marks of the trait that a function or a call is of (traitdef.rs): read from the text of a line, and removed from it
    #[test]
    fn a_mark_is_found_in_the_text_of_a_line_and_removed_with_one_comma() {
        let line = r#"{"func":{"blocks":[],"id":"<A as t::Tr>::m","impl_trait_def":"zoo_web::service::Tr","pos":{}}}"#;
        let (a, b, v) = find_mark(line, IMPL_TRAIT_MARK).unwrap();
        assert_eq!(v, "zoo_web::service::Tr");
        let mut out = line.to_string();
        out.replace_range(a..b, "");
        assert_eq!(out, r#"{"func":{"blocks":[],"id":"<A as t::Tr>::m","pos":{}}}"#);
        // the last field of the object, and the first
        assert_eq!(strip_marks(r#"{"a":1,"impl_trait_def":"x::T"}"#, IMPL_TRAIT_MARK), r#"{"a":1}"#);
        assert_eq!(strip_marks(r#"{"impl_trait_def":"x::T","a":1}"#, IMPL_TRAIT_MARK), r#"{"a":1}"#);
        // every one of a line (a call each), and none in a string that has the text in it
        assert_eq!(strip_marks(r#"{"c":[{"by_trait_def":"a::T","k":1},{"k":2,"by_trait_def":"b::T"}]}"#, CALL_TRAIT_MARK), r#"{"c":[{"k":1},{"k":2}]}"#);
        let quoted = r#"{"s":"\"impl_trait_def\":\"x\""}"#;
        assert!(find_mark(quoted, IMPL_TRAIT_MARK).is_none(), "{quoted}");
        assert!(find_mark(r#"{"a":1}"#, IMPL_TRAIT_MARK).is_none());
        // a line that is cut inside the value has no mark
        assert!(find_mark(r#"{"impl_trait_def":"x::T"#, IMPL_TRAIT_MARK).is_none());
    }

    // the marks decide when both are there; when either is not, the names are compared as before (same_trait)
    #[test]
    fn a_trait_is_told_by_where_it_is_defined_and_by_its_name_when_that_is_not_known() {
        let (suffix, called) = (">::register", "zoo_web::service::Tr");
        let imp = "<h as zoo_web::dev::Tr>::register";
        // a re-export in the middle: the names differ, the definition is one
        assert!(!lower::same_trait("zoo_web::dev::Tr", called));
        assert!(impl_is_of_trait(Some("zoo_web::service::Tr"), Some("zoo_web::service::Tr"), imp, suffix, called));
        // the same name, another definition
        assert!(!impl_is_of_trait(Some("zoo_web::service::Tr"), Some("app::other::Tr"), "<l as zoo_web::service::Tr>::register", suffix, called));
        // a mark that could not be made on either side: the names (the root re-export and the traits told apart by their path)
        assert!(!impl_is_of_trait(None, Some("zoo_web::service::Tr"), imp, suffix, called));
        assert!(!impl_is_of_trait(Some("zoo_web::service::Tr"), None, imp, suffix, called));
        assert!(impl_is_of_trait(None, None, "<S as parseable::handlers::http::modal::ParseableServer>::init", ">::init", "parseable::ParseableServer"));
        assert!(impl_is_of_trait(Some("parseable::ParseableServer"), None, "<S as parseable::handlers::http::modal::ParseableServer>::init", ">::init", "parseable::ParseableServer"));
        assert!(!impl_is_of_trait(None, None, "<S as app::http::Server>::run", ">::run", "app::Handler::run"));
    }

    // link_across_crates: the impls whose mark is the call's get into the candidates, a lookalike does not, one with no mark is taken by
    // its name, and no mark is left in any line
    #[test]
    fn linking_compares_the_marks_and_leaves_none() {
        let call = |sym: &str, mark: Option<&str>| {
            let mut callee = json!({"kind": "dynamic", "symbol": sym, "candidates": [], "by_trait": true});
            if let Some(m) = mark {
                callee["by_trait_def"] = json!(m);
            }
            json!({"func": {"id": "caller", "blocks": [{"instrs": [{"op": "call", "callee": callee}]}]}}).to_string()
        };
        let imp = |id: &str, mark: Option<&str>| {
            let mut f = json!({"id": id, "blocks": []});
            if let Some(m) = mark {
                f["impl_trait_def"] = json!(m);
            }
            json!({"func": f}).to_string()
        };
        let mut funcs = std::collections::BTreeMap::new();
        funcs.insert("caller".to_string(), call("zoo_web::service::Tr::register", Some("zoo_web::service::Tr")));
        funcs.insert("<h as zoo_web::dev::Tr>::register".to_string(), imp("<h as zoo_web::dev::Tr>::register", Some("zoo_web::service::Tr")));
        funcs.insert("<l as app::other::Tr>::register".to_string(), imp("<l as app::other::Tr>::register", Some("app::other::Tr")));
        // no mark: the names are compared, and the names of these two are not the call's
        funcs.insert("<n as zoo_web::dev::Tr>::register".to_string(), imp("<n as zoo_web::dev::Tr>::register", None));
        funcs.insert("<m as zoo_web::service::Tr>::register".to_string(), imp("<m as zoo_web::service::Tr>::register", None));
        // a call with no mark: the names (a root re-export is the same trait)
        funcs.insert("caller2".to_string(), call("zoo_web::Tr::register", None).replace("caller", "caller2"));
        funcs.insert("<r as zoo_web::service::Tr>::register".to_string(), imp("<r as zoo_web::service::Tr>::register", Some("zoo_web::service::Tr")));
        // a line that cannot be read keeps nothing of the marks
        funcs.insert("<broken as t::T>::x".to_string(), r#"{"func":{"by_trait":true,"callee":{"by_trait_def":"a::T"},"id":"<broken as t::T>::x","impl_trait_def":"a::T""#.to_string());
        let unlinked = link_across_crates(&mut funcs, vec![]);
        assert_eq!(unlinked.len(), 1);
        for (id, line) in &funcs {
            assert!(!line.contains("impl_trait_def") && !line.contains("by_trait_def"), "{id}: {line}");
        }
        let cands = |id: &str| -> Vec<String> {
            let v: Value = serde_json::from_str(&funcs[id]).unwrap();
            v["func"]["blocks"][0]["instrs"][0]["callee"]["candidates"].as_array().unwrap().iter().map(|c| c.as_str().unwrap().to_string()).collect()
        };
        assert_eq!(cands("caller"), vec!["<h as zoo_web::dev::Tr>::register", "<m as zoo_web::service::Tr>::register", "<r as zoo_web::service::Tr>::register"]);
        // (m has no mark and its name is the call's: by name; n has no mark and another name: left out, as before)
        // the root path (zoo_web::Tr) is the same trait as the other two paths, by name
        assert_eq!(cands("caller2").len(), 4);
        assert!(!cands("caller2").iter().any(|c| c.contains("app::other")));
    }
}
