use crate::{sink, source};

// The helper is in another crate.

pub fn across_a() {
    let a = source(); // @source(across-a)
    let r = shared::with_in(a, |x| x);
    sink(&r); // @sink(across-a) @nosink(across-b)
}

pub fn across_b() {
    let b = source(); // @source(across-b)
    let r = shared::with_in(b, |x| x);
    sink(&r); // @sink(across-b) @nosink(across-a)
}

pub fn across_each() {
    let items = vec![source()]; // @source(across-each) @miss(silent)
    shared::each(items, |x| sink(&x)); // @sink(across-each) @noisy(28)
}

pub fn across_hub() {
    let mut h = shared::Hub::new();
    h.on(Box::new(|s| sink(s))); // @sink(across-hub)
    h.emit(&source()); // @source(across-hub) @miss(silent)
}

pub fn across_capture() {
    let mut out = String::new();
    let t = source(); // @source(across-cap) @miss(silent)
    shared::each(vec![1], |_i| out = t.clone());
    sink(&out); // @sink(across-cap)
}

// The closure's call is in the other crate, and the extractor lists the closures of the crate it reads only: the call
// `f(key)` of `shared::call_with_key` has no candidate, so the argument never reaches the closure that holds the sink.
pub fn across_key() {
    let k = shared::Key(source()); // @source(across-key) @miss(silent)
    shared::call_with_key(k, |k| sink(&k.0)); // @sink(across-key)
}
