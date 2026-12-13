// A closure that captured a function value (`next: Handler`, a `Box<dyn Fn(..)>` its maker was given) calls it with `next(ev, s)`:
// the functions that the maker was given are the callees, and what they write through `s` reaches the caller's `s`. A function
// whose name ends in `_clean` is the control: the callee writes nothing that the sink reads.
use crate::{sink, source};

pub struct St {
    total: i64,
    last: i64,
}

type Handler = Box<dyn Fn(i64, &mut St)>;

fn add_total(ev: i64, s: &mut St) {
    s.total += ev;
}

fn ignore(_ev: i64, _s: &mut St) {}

fn wrap(next: Handler) -> Handler {
    Box::new(move |ev, s| {
        s.last = 1;
        next(ev, s)
    })
}

// the control's own maker: the functions that a maker is given, in any call of the program, are the callees of what it makes,
// whichever call made it, so a control that shares the maker with a flow is reached by the flow's function
fn wrap_quiet(next: Handler) -> Handler {
    Box::new(move |ev, s| {
        s.last = 1;
        next(ev, s)
    })
}

// a maker of its own for each case below: the functions that a maker is given are the callees of what it makes, whichever call
// made it, so a case that shares a maker would find its flow through another case's function
fn wrap_closure(next: Handler) -> Handler {
    Box::new(move |ev, s| {
        s.last = 1;
        next(ev, s)
    })
}

fn wrap_layer(next: Handler) -> Handler {
    Box::new(move |ev, s| {
        s.last = 1;
        next(ev, s)
    })
}

// two layers: each closure captures the one below it
fn wrap_twice(next: Handler) -> Handler {
    wrap_layer(wrap_layer(next))
}

pub fn captured_next() {
    let x = source(); // @source(fc-next)
    let h = wrap(Box::new(add_total));
    let mut s = St { total: 0, last: 0 };
    h(x, &mut s);
    sink(s.total); // @sink(fc-next)
}

pub fn captured_twice() {
    let x = source(); // @source(fc-twice)
    let h = wrap_twice(Box::new(add_total));
    let mut s = St { total: 0, last: 0 };
    h(x, &mut s);
    sink(s.total); // @sink(fc-twice)
}

pub fn captured_closure_arg() {
    let x = source(); // @source(fc-closure)
    let h = wrap_closure(Box::new(|ev, s| s.total = ev));
    let mut s = St { total: 0, last: 0 };
    h(x, &mut s);
    sink(s.total); // @sink(fc-closure)
}

pub fn captured_ignore_clean() {
    let x = source();
    let h = wrap_quiet(Box::new(ignore));
    let mut s = St { total: 0, last: 0 };
    h(x, &mut s);
    sink(s.total); // @sink(none)
}

pub fn captured_other_field_clean() {
    let x = source();
    let h = wrap_quiet(Box::new(ignore));
    let mut s = St { total: 0, last: 0 };
    h(x, &mut s);
    sink(s.last); // @sink(none)
}
