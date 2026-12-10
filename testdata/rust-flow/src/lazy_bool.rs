// `a && b` is `if a { b } else { false }` in MIR (and `a || b` is `if a { true } else { b }`): where the branch on `a` has decided, the result is `a`
// itself, and the else arm that assigns a constant is no flow of data. The derived `PartialEq` of a struct with two fields is `a.f == b.f && a.g == b.g`.
use crate::{sink, source};

pub fn and_left() {
    let a = (source() & 1) == 0; // @source(and-left)
    let b = (30 & 1) == 0;
    let r = (a && b) as i64;
    sink(r); // @sink(and-left)
}

pub fn or_left() {
    let a = (source() & 1) == 0; // @source(or-left)
    let b = (30 & 1) == 0;
    let r = (a || b) as i64;
    sink(r); // @sink(or-left)
}

#[derive(PartialEq)]
struct Pair {
    v: i64,
    k: i64,
}

pub fn derived_eq_first_field() {
    let a = Pair { v: source(), k: 30 }; // @source(derived-eq)
    let b = Pair { v: 20, k: 30 };
    let r = (a == b) as i64;
    sink(r); // @sink(derived-eq)
}

// the control: the source is in the function, but not in what the comparison reads
pub fn and_clean() {
    let _k = source();
    let a = (10 & 1) == 0;
    let b = (30 & 1) == 0;
    let r = (a && b) as i64;
    sink(r); // @sink(none)
}

// the control: the guard of the branch is written in the arm before the constant `true` is assigned, so the result is not a copy of the
// guard (which then holds the data of `t`), it is the constant. A `match` on the place switches on the local itself (an `if` switches on a
// temporary copy that the arm does not write)
pub fn guard_written_clean() {
    let mut a = (10 & 1) == 0;
    let t = (source() & 1) == 0;
    let r = match a {
        true => {
            a = t;
            true
        }
        false => false,
    };
    let _ = a;
    sink(r as i64); // @sink(none)
}
