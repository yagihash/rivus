// A function value that is read out of an array, a field, a closure parameter or a loop variable is called: the functions that
// were put there are the callees. A function whose name ends in `_clean` is the control: the value goes to the function that
// the call does not reach, or the call of another function value does not return it.
use crate::{sink, source};

fn ident(v: i64) -> i64 {
    v
}

fn zero(_v: i64) -> i64 {
    0
}

pub fn element_ident() {
    let x = source(); // @source(fv-element)
    let fs: [fn(i64) -> i64; 2] = [ident, zero];
    sink(fs[0](x)); // @sink(fv-element)
}

pub fn element_other_clean() {
    let x = source();
    let fs: [fn(i64) -> i64; 2] = [ident, zero];
    sink(fs[1](x)); // @sink(none)
}

struct Holder {
    keep: fn(i64) -> i64,
    drop: fn(i64) -> i64,
}

pub fn field_keep() {
    let x = source(); // @source(fv-field)
    let h = Holder { keep: ident, drop: zero };
    sink((h.keep)(x)); // @sink(fv-field)
}

pub fn field_drop_clean() {
    let x = source();
    let h = Holder { keep: ident, drop: zero };
    sink((h.drop)(x)); // @sink(none)
}

fn apply(f: fn(i64) -> i64, v: i64) -> i64 {
    f(v)
}

pub fn parameter_ident() {
    let x = source(); // @source(fv-parameter)
    sink(apply(ident, x)); // @sink(fv-parameter)
}

pub fn parameter_zero_clean() {
    let x = source();
    sink(apply(zero, x)); // @sink(none)
}

pub fn closure_parameter() {
    let x = source(); // @source(fv-closure-parameter)
    let run = |f: fn(i64) -> i64| f(x);
    sink(run(ident)); // @sink(fv-closure-parameter)
}

pub fn closure_parameter_clean() {
    let x = source();
    let run = |f: fn(i64) -> i64| f(x);
    sink(run(zero)); // @sink(none)
}

pub fn loop_variable() {
    let x = source(); // @source(fv-loop)
    let fs: [fn(i64) -> i64; 2] = [ident, zero];
    let mut last = 0;
    for f in fs {
        last = f(x);
    }
    sink(last); // @sink(fv-loop)
}

pub fn loop_variable_clean() {
    let x = source();
    let fs: [fn(i64) -> i64; 2] = [zero, zero];
    let mut last = 0;
    for f in fs {
        last = f(x);
    }
    sink(last); // @sink(none)
}

// A field that is written twice: the call is made with the function that was written last, but the callees of a field are the union of
// what was written to it, whatever the order (internal/valuecalls/fieldstore.go), so the first one is a callee too.
struct One {
    f: fn(i64) -> i64,
}

pub fn field_overwritten() {
    let x = source();
    let mut h = One { f: zero };
    h.f = ident;
    h.f = zero;
    sink((h.f)(x)); // @sink(none) @fp
}
