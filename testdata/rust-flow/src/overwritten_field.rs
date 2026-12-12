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
