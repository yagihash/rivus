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
        own
    }
}
