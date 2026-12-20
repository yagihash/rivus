// `catch_unwind(AssertUnwindSafe(|| ..))` runs the closure that the wrapper holds, and its result is the `Ok` of what it answers
// (cmd/rivus/rust_flow_test.go runs the fixture with -numeric-taint).
use crate::{sink, source};
use std::panic::{catch_unwind, AssertUnwindSafe};

// what the closure captured reaches a sink inside it
pub fn inside() {
    let a = source(); // @source(catch-inside)
    let _ = catch_unwind(AssertUnwindSafe(|| {
        sink(a); // @sink(catch-inside)
    }));
}

// what the closure answers is read from the result
pub fn answer() {
    let a = source(); // @source(catch-answer)
    let r = catch_unwind(AssertUnwindSafe(|| a));
    sink(r.unwrap_or(0)); // @sink(catch-answer)
}

// the control: the source is in the function, but not in the closure or in what it answers
pub fn clean() {
    let _k = source();
    let r = catch_unwind(AssertUnwindSafe(|| 1));
    sink(r.unwrap_or(0)); // @sink(none)
}
