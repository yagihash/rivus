//! Where a macro of another crate was written in the project.
//!
//! `assert_eq!(a, b)` and `dbg!(x)` are macros of std: the calls that they make to the code of the project (the `eq` and the `fmt` of a
//! derive) have the span of the macro's own body, in a file of the toolchain. The call graph has to say where the project calls, so those calls
//! are put at the invocation (`Span::source_callsite`, which the public MIR interface does not give). Like `traitdef.rs`, this asks the
//! compiler's own API.

extern crate rustc_hir;
extern crate rustc_span;

use rustc_middle::ty::TyCtxt;
use rustc_public::rustc_internal::{internal, stable};
use rustc_public::ty::Span;

/// The outermost invocation of the macro that wrote `span`, or `None` when it is not written by a macro.
pub(crate) fn source_callsite(tcx: TyCtxt<'_>, span: &Span) -> Option<Span> {
    let s: rustc_span::Span = internal(tcx, span);
    let call = s.source_callsite();
    if call == s {
        None
    } else {
        Some(stable(call))
    }
}

/// Where a macro of the project that says `#[collapse_debuginfo(yes)]` was invoked, for the call that it wrote: the outermost such
/// invocation inside the function whose body is `body` (`walk_chain_collapsed`, which the debug information of the compiler uses, and so
/// the place where the program says the call was made). `None` when no macro that collapses wrote the span: a macro without the attribute
/// keeps its calls at the lines of its own body, whether it is of the same crate or of another crate of the workspace (the pinned nightly
/// does not collapse the latter either; a test pins it).
pub(crate) fn collapsed_callsite(tcx: TyCtxt<'_>, span: &Span, body: &Span) -> Option<Span> {
    let s: rustc_span::Span = internal(tcx, span);
    let to: rustc_span::Span = internal(tcx, body);
    let call = rustc_span::hygiene::walk_chain_collapsed(s, to);
    if call == s {
        None
    } else {
        Some(stable(call))
    }
}

/// Whether a macro is defined by the standard library (`core`, `alloc`, `std`: the built-in derives `Debug`, `Clone`, `PartialEq`, ...).
fn is_std_macro(tcx: TyCtxt<'_>, def: Option<rustc_hir::def_id::DefId>) -> bool {
    match def {
        Some(d) => matches!(tcx.crate_name(d.krate).as_str(), "core" | "alloc" | "std"),
        None => false,
    }
}

/// Where a `#[derive(..)]` was written, for a span that the derive wrote (`None` when the span is not from a derive of the standard library: a span that no derive wrote, or one that a proc-macro derive wrote). The code of a derive
/// has the spans of the fields it formats, but the call that it makes to the field's own `fmt` is made by the derive: it is at the derive.
/// Only the derives of the standard library count: the code that a proc-macro derive (`thiserror`'s `Error`) writes is the macro author's,
/// and a call in it keeps the place it has, so it is not moved to the derive.
pub(crate) fn derive_callsite(tcx: TyCtxt<'_>, span: &Span) -> Option<Span> {
    let s: rustc_span::Span = internal(tcx, span);
    let data = s.ctxt().outer_expn_data();
    match data.kind {
        rustc_span::hygiene::ExpnKind::Macro(rustc_span::hygiene::MacroKind::Derive, _) if is_std_macro(tcx, data.macro_def_id) => Some(stable(data.call_site)),
        // default-ok: not a std derive: no derive wrote the span, or a proc-macro derive (its definition is not in core, alloc or std) did
        _ => None,
    }
}
