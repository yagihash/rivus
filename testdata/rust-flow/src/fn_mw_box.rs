// A middleware held as a function value that returns a function value (`Mw = Box<dyn Fn(Handler) -> Handler>`): `m(h)` calls
// the box, and what comes back is called in turn. The callee of the second call is what the first one returned, which is made
// of the function that the first one was given. A function whose name ends in `_clean` is the control: the callee writes
// nothing that the sink reads.
use crate::{sink, source};

type Handler = Box<dyn Fn(i64, &mut St)>;
type Mw = Box<dyn Fn(Handler) -> Handler>;

pub struct St {
    total: i64,
}

fn add_total(ev: i64, s: &mut St) {
    s.total += ev;
}

fn ignore(_ev: i64, _s: &mut St) {}

fn wrap_named(next: Handler) -> Handler {
    Box::new(move |ev, s| next(ev, s))
}

pub fn mw_closure() {
    let x = source(); // @source(fmb-closure)
    let m: Mw = Box::new(|next| Box::new(move |ev, s| next(ev, s)));
    let h = m(Box::new(add_total));
    let mut s = St { total: 0 };
    h(x, &mut s);
    sink(s.total); // @sink(fmb-closure)
}

pub fn mw_named() {
    let x = source(); // @source(fmb-named)
    let m: Mw = Box::new(wrap_named);
    let h = m(Box::new(add_total));
    let mut s = St { total: 0 };
    h(x, &mut s);
    sink(s.total); // @sink(fmb-named)
}

fn mw_clean_maker(next: Handler) -> Handler {
    Box::new(move |ev, s| next(ev, s))
}

pub fn mw_ignore_clean() {
    let x = source();
    let m: Mw = Box::new(mw_clean_maker);
    let h = m(Box::new(ignore));
    let mut s = St { total: 0 };
    h(x, &mut s);
    sink(s.total); // @sink(none)
}

// the maker is boxed and called by name too: the callers that the name gives are callers as well, so the function that the call by
// name passes (`write_total`) is not left out of what `next` may be
fn wrap_both(next: Handler) -> Handler {
    Box::new(move |ev, s| next(ev, s))
}

fn write_total(ev: i64, s: &mut St) {
    s.total = ev;
}

pub fn mw_boxed_and_direct() {
    let x = source(); // @source(fmb-both)
    let m: Mw = Box::new(wrap_both);
    let h = m(Box::new(ignore));
    let mut s = St { total: 0 };
    h(0, &mut s);
    let h2 = wrap_both(Box::new(write_total));
    let mut s2 = St { total: 0 };
    h2(x, &mut s2);
    sink(s2.total); // @sink(fmb-both)
}
