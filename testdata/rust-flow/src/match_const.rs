// A `match` of a string literal against string literals is `str::eq(scrutinee, pattern)` and a branch on its result: where both are constants
// the arm that cannot run is not analysed (ir.PruneConstBranches), and where the scrutinee is not a constant every arm stays.
use crate::{sink, source};

pub fn arm_that_runs() {
    let v = source(); // @source(match-const-runs)
    let r = match "beta" {
        "alpha" => 0,
        "beta" => v,
        _ => 0,
    };
    sink(r); // @sink(match-const-runs)
}

// the control: the arm of "alpha" holds the source, and "beta" does not run it
pub fn arm_that_does_not_run() {
    let v = source();
    let r = match "beta" {
        "alpha" => v,
        "beta" => 0,
        _ => 0,
    };
    sink(r); // @sink(none)
}

// the default arm runs when no pattern is equal
pub fn default_arm_runs() {
    let v = source(); // @source(match-const-default)
    let r = match "gamma" {
        "alpha" => 0,
        "beta" => 0,
        _ => v,
    };
    sink(r); // @sink(match-const-default)
}

pub fn default_arm_does_not_run() {
    let v = source();
    let r = match "beta" {
        "alpha" => 0,
        "beta" => 0,
        _ => v,
    };
    sink(r); // @sink(none)
}

// a scrutinee that is not a constant keeps every arm
#[inline(never)]
fn pick(name: &str, v: i64) -> i64 {
    match name {
        "alpha" => v,
        _ => 0,
    }
}

pub fn scrutinee_is_a_parameter() {
    let v = source(); // @source(match-const-param)
    let r = pick("alpha", v);
    sink(r); // @sink(match-const-param)
}
