// A field that is written over after the source went into it holds no source: `let g = s.g.clone()` reads it through a reference whose address the
// extractor passes through a temporary, which the overwrite of the field (a strong update of a cell of the function) must still see.
use crate::{sink, source};

struct Two {
    f: i64,
    g: i64,
}

pub fn overwritten_clean(n: i64) {
    let mut s = Two { f: 10, g: source() };
    s.g = 30;
    let g = s.g.clone();
    let _ = n;
    sink(g); // @sink(none)
}

// The overwrite kills only what comes after it: an address that went through a copy and was handed to a callee or into the environment of a closure
// before the overwrite lets the receiver read the source, so the flow stays.
fn read_and_sink(p: &i64) {
    sink(*p); // @sink(overwritten-call)
}

pub fn overwritten_after_call(n: i64) {
    let mut s = Two { f: 10, g: source() }; // @source(overwritten-call)
    let r = &s.g;
    let r2 = r;
    read_and_sink(r2);
    s.g = 30;
    let _ = n;
}

pub fn overwritten_after_closure(n: i64) {
    let mut s = Two { f: 10, g: source() }; // @source(overwritten-closure)
    let r = &s.g;
    let r2 = r;
    let c = move || {
        sink(*r2); // @sink(overwritten-closure)
    };
    c();
    s.g = 30;
    let _ = n;
}
