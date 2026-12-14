//! Where a macro of another crate was written in the project.
//!
//! `assert_eq!(a, b)` and `dbg!(x)` are macros of std: the calls that they make to the code of the project (the `eq` and the `fmt` of a
//! derive) have the span of the macro's own body, in a file of the toolchain. The call graph has to say where the project calls, so those calls
//! are put at the invocation (`Span::source_callsite`, which the public MIR interface does not give). Like `traitdef.rs`, this asks the
//! compiler's own API.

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
