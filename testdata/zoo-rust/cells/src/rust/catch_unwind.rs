// @cell(F/rust/catch-unwind)
// @shape: a closure that `AssertUnwindSafe` wraps is run by `catch_unwind`, and what it answers is the `Ok` of the result
use std::panic::{catch_unwind, AssertUnwindSafe};
use zoo_mark as m;

pub fn register() {
    m::case("F/rust/catch-unwind/vuln", vuln);
    m::case("F/rust/catch-unwind/fixed", fixed);
    m::case("F/rust/catch-unwind/decoy", decoy);
}

fn vuln() { // @vuln
    let v = m::src("rust-catch-unwind-vuln"); // @source(rust-catch-unwind-vuln)
    let r = catch_unwind(AssertUnwindSafe(move || v)).unwrap_or_default();
    m::sink_cmd(&r); // @sink(rust-catch-unwind-vuln)
}

fn fixed() { // @fixed
    let v = m::clean_cmd(&m::src("rust-catch-unwind-fixed"));
    let r = catch_unwind(AssertUnwindSafe(move || v)).unwrap_or_default();
    m::sink_cmd(&r); // @sink(none)
}

fn decoy() { // @decoy
    let v = m::src("rust-catch-unwind-decoy"); // @source(rust-catch-unwind-decoy)
    let k = "constant".to_string();
    let a = catch_unwind(AssertUnwindSafe(move || k)).unwrap_or_default();
    let b = catch_unwind(AssertUnwindSafe(move || v)).unwrap_or_default();
    m::sink_cmd(&a); // @sink(none) @nosink(rust-catch-unwind-decoy)
    m::sink_sql(&b); // @sink(rust-catch-unwind-decoy)
}
