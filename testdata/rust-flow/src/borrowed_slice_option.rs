// A slice that a function is given (`&[T]`, the elements are the caller's) and that it reads through an Option: a `for`, `first`,
// `get`, or `next` of its iterator. The models of those calls hold nothing at the Option's content, so the taint of the
// argument is empty after the read: the flow is not found, and the call that was given the taint carries a note (the
// @miss kind), where it used to be a silent miss.
use crate::{sink, source};

pub struct Item {
    pub a: i64,
    pub b: i64,
}

fn each(v: &[Item]) {
    for it in v {
        sink(it.a); // @sink(bso-each)
    }
}

fn each_vec(v: &[Item]) {
    for it in v {
        sink(it.a); // @sink(bso-vec)
    }
}

fn first(v: &[Item]) {
    if let Some(it) = v.first() {
        sink(it.a); // @sink(bso-first)
    }
}

fn nth_get(v: &[Item]) {
    if let Some(it) = v.get(0) {
        sink(it.a); // @sink(bso-get)
    }
}

fn via_next(v: &[Item]) {
    let mut i = v.iter();
    if let Some(it) = i.next() {
        sink(it.a); // @sink(bso-next)
    }
}

// the control: the field that is not the source
fn other_field(v: &[Item]) {
    for it in v {
        sink(it.b); // @sink(none)
    }
}

pub fn array_literal_for() {
    let a = source(); // @source(bso-each) @miss(model_approximation)
    each(&[Item { a, b: 0 }]);
}

// found (the contrast): the same loop over a `vec!` that the caller makes
pub fn vec_macro_for() {
    let a = source(); // @source(bso-vec)
    each_vec(&vec![Item { a, b: 0 }]);
}

pub fn array_literal_first() {
    let a = source(); // @source(bso-first) @miss(model_approximation)
    first(&[Item { a, b: 0 }]);
}

pub fn array_literal_get() {
    let a = source(); // @source(bso-get) @miss(model_approximation)
    nth_get(&[Item { a, b: 0 }]);
}

pub fn array_literal_next() {
    let a = source(); // @source(bso-next) @miss(model_approximation)
    via_next(&[Item { a, b: 0 }]);
}

pub fn other_field_control() {
    let a = source();
    other_field(&[Item { a, b: 0 }]);
}
