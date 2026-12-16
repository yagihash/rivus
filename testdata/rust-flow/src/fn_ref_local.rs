// A function value that a caller keeps in a local and gives by its address (`call(&h, x)` where `fn call(h: &Handler, ..)`
// calls `h(..)`): the callee of that call is what the local holds, found through the caller's variable. The callee of a call is
// the union of what its callers give, so each case has the helpers of its own; a function whose name ends in `_clean` is the
// control: the local holds a function that writes nothing the sink reads.
use crate::{sink, source};

type Handler = Box<dyn Fn(i64, &mut St)>;

pub struct St {
    total: i64,
}

fn add_total(ev: i64, s: &mut St) {
    s.total += ev;
}

fn ignore(_ev: i64, _s: &mut St) {}

// the local is made by a Box::new of a function
fn call(h: &Handler, ev: i64) -> i64 {
    let mut s = St { total: 0 };
    h(ev, &mut s);
    s.total
}

pub fn ref_local() {
    let x = source(); // @source(frl-local)
    let h: Handler = Box::new(add_total);
    let r = call(&h, x);
    sink(r); // @sink(frl-local)
}

fn call_clean(h: &Handler, ev: i64) -> i64 {
    let mut s = St { total: 0 };
    h(ev, &mut s);
    s.total
}

pub fn ref_local_clean() {
    let x = source();
    let h: Handler = Box::new(ignore);
    let r = call_clean(&h, x);
    sink(r); // @sink(none)
}

// the local is what a function returned (a wrapper of the handler it was given)
fn wrap(next: Handler) -> Handler {
    Box::new(move |ev, s| next(ev, s))
}

fn call_wrapped(h: &Handler, ev: i64) -> i64 {
    let mut s = St { total: 0 };
    h(ev, &mut s);
    s.total
}

pub fn ref_wrapped() {
    let x = source(); // @source(frl-wrapped)
    let h = wrap(Box::new(add_total));
    let r = call_wrapped(&h, x);
    sink(r); // @sink(frl-wrapped)
}

fn wrap_clean(next: Handler) -> Handler {
    Box::new(move |ev, s| next(ev, s))
}

fn call_wrapped_clean(h: &Handler, ev: i64) -> i64 {
    let mut s = St { total: 0 };
    h(ev, &mut s);
    s.total
}

pub fn ref_wrapped_clean() {
    let x = source();
    let h = wrap_clean(Box::new(ignore));
    let r = call_wrapped_clean(&h, x);
    sink(r); // @sink(none)
}

// the local is changed in a loop, as a router's chain does
fn wrap_loop(next: Handler) -> Handler {
    Box::new(move |ev, s| next(ev, s))
}

fn call_loop(h: &Handler, ev: i64) -> i64 {
    let mut s = St { total: 0 };
    h(ev, &mut s);
    s.total
}

pub fn ref_loop() {
    let x = source(); // @source(frl-loop)
    let mut h: Handler = Box::new(add_total);
    for _ in 0..2 {
        h = wrap_loop(h);
    }
    let r = call_loop(&h, x);
    sink(r); // @sink(frl-loop)
}

fn wrap_loop_clean(next: Handler) -> Handler {
    Box::new(move |ev, s| next(ev, s))
}

fn call_loop_clean(h: &Handler, ev: i64) -> i64 {
    let mut s = St { total: 0 };
    h(ev, &mut s);
    s.total
}

pub fn ref_loop_clean() {
    let x = source();
    let mut h: Handler = Box::new(ignore);
    for _ in 0..2 {
        h = wrap_loop_clean(h);
    }
    let r = call_loop_clean(&h, x);
    sink(r); // @sink(none)
}
