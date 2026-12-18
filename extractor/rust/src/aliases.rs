//! The other names of the items that a crate shows: where a `pub use` (or a `pub mod` that re-exports a module) gives an item a path
//! that is not the path of its definition.
//!
//! The rules of a crate are written with the paths that the crate shows (`axum::extract::Query`, defined at
//! `axum::extract::query::Query`), and the extractor names an item by where it is defined (`names.rs`). Each of these is a
//! `type_alias` record of the stream (public path → definition), which the core reads to rename what the rules name. The walk
//! follows the public items of the crate's modules, and does not enter a module of another crate: the alias of that module
//! (`lib::http` → `http`) renames every path below it. An item of the standard library keeps the name that rustc prints
//! (`names.rs`), so it has no alias.
//!
//! Like `traitdef.rs`, this asks the compiler's own API (`TyCtxt::module_children`); when the pinned nightly is moved, this file is
//! what may not build any more.

extern crate rustc_hir;

use rustc_hir::def::{DefKind, Res};
use rustc_hir::def_id::{LocalDefId, CRATE_DEF_ID, LOCAL_CRATE};
use rustc_middle::ty::TyCtxt;
use std::collections::HashSet;

/// The public paths of this crate that name an item defined at another path: `(public path, path of the definition)`.
pub(crate) fn reexports(tcx: TyCtxt<'_>) -> Vec<(String, String)> {
    let mut out = Vec::new();
    let mut seen = HashSet::new();
    walk(tcx, CRATE_DEF_ID, tcx.crate_name(LOCAL_CRATE).to_string(), &mut seen, &mut out);
    out.sort();
    out.dedup();
    out
}

fn walk(tcx: TyCtxt<'_>, module: LocalDefId, path: String, seen: &mut HashSet<LocalDefId>, out: &mut Vec<(String, String)>) {
    if !seen.insert(module) {
        return;
    }
    for child in tcx.module_children_local(module) {
        if !child.vis.is_public() {
            continue;
        }
        let Res::Def(kind, did) = child.res else { continue };
        // the constructor of a struct or a variant is named by the type
        if matches!(kind, DefKind::Ctor(..)) {
            continue;
        }
        let public = format!("{}::{}", path, child.ident);
        if !matches!(tcx.crate_name(did.krate).as_str(), "std" | "core" | "alloc") {
            let defined = crate::traitdef::def_path(tcx, did);
            if public != defined {
                out.push((public.clone(), defined));
            }
        }
        if let (DefKind::Mod, Some(local)) = (kind, did.as_local()) {
            walk(tcx, local, public, seen, out);
        }
    }
}
