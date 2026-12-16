// The functions in a list that is not a field: a local `vec![..]` that a loop takes out of (`for f in fs.iter()`), and a list that
// a function is given (`fn run(fs: &Vec<..>)`, the callers' lists are the lists). The callees are the functions that the list was
// made of. A function whose name ends in `_clean` is the control: its list holds a function that returns a constant, and the sink of
// another list's function (the one that a call through any list would reach) stays quiet.
use crate::{sink, source};

type F = Box<dyn Fn(i64) -> i64>;

fn ident(v: i64) -> i64 {
    v
}

fn zero(_v: i64) -> i64 {
    0
}

// a local list, taken out by a loop
pub fn local_loop() {
    let x = source(); // @source(flv-local)
    let fs: Vec<F> = vec![Box::new(ident)];
    let mut r = 0;
    for f in fs.iter() {
        r = f(x);
    }
    sink(r); // @sink(flv-local)
}

pub fn local_loop_clean() {
    let x = source();
    let fs: Vec<F> = vec![Box::new(zero)];
    let mut r = 0;
    for f in fs.iter() {
        r = f(x);
    }
    sink(r); // @sink(none)
}

// a local list that is pushed to
pub fn local_pushed() {
    let x = source(); // @source(flv-pushed)
    let mut fs: Vec<F> = Vec::new();
    fs.push(Box::new(ident));
    let mut r = 0;
    for f in fs.iter() {
        r = f(x);
    }
    sink(r); // @sink(flv-pushed)
}

pub fn local_pushed_clean() {
    let x = source();
    let mut fs: Vec<F> = Vec::new();
    fs.push(Box::new(zero));
    let mut r = 0;
    for f in fs.iter() {
        r = f(x);
    }
    sink(r); // @sink(none)
}

// a list that a function is given
fn run_all(fs: &Vec<F>, x: i64) -> i64 {
    let mut r = 0;
    for f in fs.iter() {
        r = f(x);
    }
    r
}

pub fn param_list() {
    let x = source(); // @source(flv-param)
    let r = run_all(&vec![Box::new(ident)], x);
    sink(r); // @sink(flv-param)
}

fn run_all_clean(fs: &Vec<F>, x: i64) -> i64 {
    let mut r = 0;
    for f in fs.iter() {
        r = f(x);
    }
    r
}

pub fn param_list_clean() {
    let x = source();
    let r = run_all_clean(&vec![Box::new(zero)], x);
    sink(r); // @sink(none)
}

// a list given by value, whose elements are middleware (the chain of a router): `m(h)` calls what the list holds. The middleware here
// answers with a handler of its own, so that what `m(h)` may be is all that decides the flow (what a middleware does with the handler it
// wraps is a call whose callee is the middleware's own `next`).
type Handler = Box<dyn Fn(i64) -> i64>;
type Mw = Box<dyn Fn(Handler) -> Handler>;

fn apply(ms: Vec<Mw>, h: Handler, x: i64) -> i64 {
    let mut h = h;
    for m in ms.iter().rev() {
        h = m(h);
    }
    h(x)
}

fn mw_ident() -> Mw {
    Box::new(|_next| Box::new(ident))
}

pub fn chain_list() {
    let x = source(); // @source(flv-chain)
    let r = apply(vec![mw_ident()], Box::new(zero), x);
    sink(r); // @sink(flv-chain)
}

fn apply_clean(ms: Vec<Mw>, h: Handler, x: i64) -> i64 {
    let mut h = h;
    for m in ms.iter().rev() {
        h = m(h);
    }
    h(x)
}

fn mw_zero() -> Mw {
    Box::new(|_next| Box::new(zero))
}

pub fn chain_list_clean() {
    let x = source();
    let r = apply_clean(vec![mw_zero()], Box::new(zero), x);
    sink(r); // @sink(none)
}
