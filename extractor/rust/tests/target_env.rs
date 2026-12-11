//! `RIVUS_RUST_TARGET` reaches `rustc --print target-libdir --target` and `cargo check --target`: a stub `rustc` and `cargo` on PATH write down
//! the arguments they were given.
use std::{fs, os::unix::fs::PermissionsExt, path::Path, process::Command};

fn stub(dir: &Path, name: &str, body: &str) {
    let p = dir.join(name);
    fs::write(&p, format!("#!/bin/sh\n{}\n", body)).unwrap();
    fs::set_permissions(&p, fs::Permissions::from_mode(0o755)).unwrap();
}

fn run(tag: &str, target: Option<&str>) -> (String, std::process::Output) {
    let root = std::env::temp_dir().join(format!("rivus-target-env-{}-{}", std::process::id(), tag));
    let _ = fs::remove_dir_all(&root);
    let (bin, ws, lib) = (root.join("bin"), root.join("ws"), root.join("lib"));
    for d in [&bin, &ws, &lib] {
        fs::create_dir_all(d).unwrap();
    }
    fs::write(lib.join("libstd.rlib"), "").unwrap();
    fs::write(ws.join("Cargo.toml"), "[package]\nname=\"x\"\nversion=\"0.0.0\"\n").unwrap();
    let log = root.join("log");
    stub(&bin, "rustc", &format!("echo \"rustc $*\" >> {log}\ncase \"$*\" in *sysroot*) echo {root};; *target-libdir*) echo {lib};; esac", log = log.display(), root = root.display(), lib = lib.display()));
    stub(&bin, "cargo", &format!("echo \"cargo $*\" >> {}\nexit 1", log.display()));
    let path = format!("{}:/usr/bin:/bin", bin.display());
    let mut c = Command::new(env!("CARGO_BIN_EXE_rivus-rust"));
    c.arg(&ws).env_clear().env("PATH", path).env("HOME", &root).env("TMPDIR", &root);
    if let Some(t) = target {
        c.env("RIVUS_RUST_TARGET", t);
    }
    let out = c.output().unwrap();
    let log = fs::read_to_string(&log).unwrap_or_default();
    println!("{}", log);
    let _ = fs::remove_dir_all(&root);
    (log, out)
}

#[test]
fn the_default_target_is_linux() {
    let (log, _) = run("default", None);
    assert!(log.contains("--print target-libdir --target x86_64-unknown-linux-gnu"), "{}", log);
    assert!(log.contains("check --workspace --quiet --target x86_64-unknown-linux-gnu"), "{}", log);
}

#[test]
fn the_chosen_target_goes_to_rustc_and_cargo() {
    let (log, _) = run("chosen", Some("aarch64-apple-darwin"));
    assert!(log.contains("--print target-libdir --target aarch64-apple-darwin"), "{}", log);
    assert!(log.contains("check --workspace --quiet --target aarch64-apple-darwin"), "{}", log);
    assert!(!log.contains("linux"), "{}", log);
}

#[test]
fn a_bad_target_stops_before_anything_runs() {
    let (log, out) = run("bad", Some("a b"));
    assert_eq!(log, "");
    assert_eq!(out.status.code(), Some(1));
    assert!(String::from_utf8_lossy(&out.stderr).contains("RIVUS_RUST_TARGET"));
}
