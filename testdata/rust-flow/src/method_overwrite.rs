// A `&mut self` method that overwrites a field leaves nothing of what the field held before: the caller's `m.set(b)` is a strong update of `m.0`,
// as `m.0 = b` is. A write that happens only on one branch of the method keeps what was there.
use crate::{sink, sink_str, source, source_str};

struct OvM(i64);

impl OvM {
    fn set(&mut self, v: i64) {
        self.0 = v;
    }

    fn set_if(&mut self, v: i64, c: bool) {
        if c {
            self.0 = v;
        }
    }
}

pub fn method_overwrite_clean(n: i64) {
    let mut m = OvM(source());
    m.set(n);
    sink(m.0); // @sink(none)
}

pub fn method_overwrite_flow(n: i64) {
    let mut m = OvM(n);
    m.set(source()); // @source(method-overwrite)
    sink(m.0); // @sink(method-overwrite)
}

pub fn method_overwrite_conditional(c: bool) {
    let mut m = OvM(source()); // @source(method-overwrite-cond)
    m.set_if(0, c);
    sink(m.0); // @sink(method-overwrite-cond)
}

struct OvS(String);

impl OvS {
    fn set(&mut self, v: String) {
        self.0 = v;
    }
}

pub fn method_overwrite_string_clean(n: String) {
    let mut m = OvS(source_str());
    m.set(n);
    sink_str(m.0); // @sink(none)
}

// A struct passed by value: the callee writes its own copy, the caller's field keeps what it held.
#[derive(Clone, Copy)]
struct P(i64);

fn byval(mut p: P, v: i64) {
    p.0 = v;
    let _ = p;
}

pub fn method_overwrite_by_value() {
    let a = P(source()); // @source(method-overwrite-byval)
    byval(a, 0);
    sink(a.0); // @sink(method-overwrite-byval)
}
