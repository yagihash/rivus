//! The name of a definition, the same from every crate that sees it.
//!
//! The name that `rustc_public` gives (`CrateDef::name`) is the path rustc prints, which is the shortest path that the crate being
//! compiled can write: a crate that says `extern crate lib1;` sees `lib1::Req` as `app::lib1::Req`, a dependency that Cargo renames
//! (`l1 = { package = "lib1" }`) is `l1::Req`, and a `pub use` gives a second path. The crate that defines the item names it by
//! its own path (`lib1::Req::url`), so the call and the body did not meet. `def_name` prints the path of the definition itself
//! (`with_no_visible_paths!`: no `extern crate`, no renamed crate, no re-export in the middle), which is the same in every crate.
//!
//! Only the items of a crate that is not the standard library, and only a name that is a plain path: the rules name `std` items by
//! the path that std shows (`std::option::Option`, not `core::option::Option`), and the name of an impl (`<T as Trait>::m`) holds the
//! paths of types and traits that the models of std name in the same way. Those keep the name that rustc prints.

use rustc_middle::ty::print::with_no_visible_paths;
use rustc_public::CrateDef;
use std::collections::HashMap;
use std::sync::OnceLock;

/// The dependencies that Cargo renames (`l1 = { package = "lib1" }`): the name the compiler gives the crate (`l1`) and the name of the
/// crate itself (`lib1`). rustc prints the root of a path of such a crate by the first, and the crate names its own items by the second.
static RENAMED: OnceLock<HashMap<String, String>> = OnceLock::new();

/// Reads the renames from the arguments of the compiler: `--extern l1=/path/liblib1-<hash>.rlib` names the crate `lib1` by its file.
pub(crate) fn read_externs(args: &[String]) {
    let mut map = HashMap::new();
    let mut i = 0;
    while i < args.len() {
        let value = if args[i] == "--extern" {
            i += 1;
            args.get(i).map(String::as_str)
        } else {
            args[i].strip_prefix("--extern=")
        };
        i += 1;
        let Some(value) = value else { continue };
        let Some((name, path)) = value.split_once('=') else { continue };
        // `--extern priv:name=..`, `noprelude:name=..`
        let name = name.rsplit(':').next().unwrap_or(name);
        let file = path.rsplit('/').next().unwrap_or(path);
        let Some(stem) = file.strip_prefix("lib").and_then(|f| f.split_once('.').map(|x| x.0)) else { continue };
        let real = stem.split_once('-').map_or(stem, |x| x.0);
        if !real.is_empty() && real != name {
            map.insert(name.to_string(), real.to_string());
        }
    }
    let _ = RENAMED.set(map);
}

/// The path with the root of a renamed dependency written by the name of the crate.
fn unrename(path: String) -> String {
    let Some(map) = RENAMED.get() else { return path };
    match path.split_once("::") {
        Some((root, rest)) if map.contains_key(root) => format!("{}::{}", map[root], rest),
        // default-ok: not a syntax kind: a path whose root is not a renamed dependency (or has no `::`) is the name already
        _ => path,
    }
}

/// Whether a crate is part of the standard library, whose items keep the name that rustc prints.
pub(crate) fn is_std_crate(name: &str) -> bool {
    matches!(name, "std" | "core" | "alloc" | "proc_macro" | "test")
}

/// The name of the definition `d`: the path of where it is defined when it is a plain path of an item of a crate that is not std.
pub(crate) fn def_name<D: CrateDef>(d: &D) -> String {
    let printed = d.name();
    if printed.starts_with('<') || is_std_crate(&d.krate().name) {
        return printed;
    }
    let own = with_no_visible_paths!(d.name());
    if own.starts_with('<') {
        printed
    } else {
        unrename(own)
    }
}
