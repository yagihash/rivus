// A function in a list that a loop takes out by `iter_mut()` is called through the element of the loop: a list of boxed
// closures, a list of (name, closure) pairs, the call through a function that is given the element (`invoke(h, ..)`), and the
// closures wrapped in a closure that captured the next one (the middleware of an event loop). The closures that were pushed
// to the list are the callees; the control keeps a list whose closure does not write to the state quiet.
use crate::{sink, source};

pub struct S {
    pub total: i64,
}

pub struct Ev {
    pub n: i64,
}

type H = Box<dyn FnMut(&Ev, &mut S) -> i64>;

fn click(ev: &Ev, s: &mut S) -> i64 {
    s.total += ev.n;
    0
}

fn nothing(_ev: &Ev, _s: &mut S) -> i64 {
    0
}

fn count(mut next: H) -> H {
    Box::new(move |ev: &Ev, s: &mut S| next(ev, s))
}

fn guard(limit: i64, mut next: H) -> H {
    Box::new(move |ev: &Ev, s: &mut S| {
        if ev.n > limit {
            return 2;
        }
        next(ev, s)
    })
}

// Each control has a type of its own: the closures that were pushed to a list are the ones of the field of that type.

// a list of closures
pub struct Plain {
    hs: Vec<H>,
}

impl Plain {
    fn fire(&mut self, ev: &Ev, s: &mut S) {
        for h in self.hs.iter_mut() {
            h(ev, s);
        }
    }
}

pub fn plain_loop() {
    let mut s = S { total: 0 };
    let mut t = Plain { hs: Vec::new() };
    t.hs.push(Box::new(click));
    t.fire(&Ev { n: source() }, &mut s); // @source(fiter-plain)
    sink(s.total); // @sink(fiter-plain)
}

pub struct PlainQuiet {
    hs: Vec<H>,
}

impl PlainQuiet {
    fn fire(&mut self, ev: &Ev, s: &mut S) {
        for h in self.hs.iter_mut() {
            h(ev, s);
        }
    }
}

pub fn plain_loop_nothing() {
    let mut s = S { total: 0 };
    let mut t = PlainQuiet { hs: Vec::new() };
    t.hs.push(Box::new(nothing));
    t.fire(&Ev { n: source() }, &mut s);
    sink(s.total); // @sink(none)
}

// a list of pairs
pub struct Named {
    hs: Vec<(&'static str, H)>,
}

impl Named {
    fn on(&mut self, name: &'static str, h: H) {
        self.hs.push((name, h));
    }

    fn fire(&mut self, ev: &Ev, s: &mut S) {
        for (name, h) in self.hs.iter_mut() {
            if *name == "a" {
                h(ev, s);
            }
        }
    }
}

pub fn named_loop() {
    let mut s = S { total: 0 };
    let mut t = Named { hs: Vec::new() };
    t.on("a", Box::new(click));
    t.fire(&Ev { n: source() }, &mut s); // @source(fiter-named)
    sink(s.total); // @sink(fiter-named)
}

pub struct NamedQuiet {
    hs: Vec<(&'static str, H)>,
}

impl NamedQuiet {
    fn on(&mut self, name: &'static str, h: H) {
        self.hs.push((name, h));
    }

    fn fire(&mut self, ev: &Ev, s: &mut S) {
        for (name, h) in self.hs.iter_mut() {
            if *name == "a" {
                h(ev, s);
            }
        }
    }
}

pub fn named_loop_nothing() {
    let mut s = S { total: 0 };
    let mut t = NamedQuiet { hs: Vec::new() };
    t.on("a", Box::new(nothing));
    t.fire(&Ev { n: source() }, &mut s);
    sink(s.total); // @sink(none)
}

// One helper for each list: a helper that two lists give their elements to is called with the closures of both (the callee is
// not told apart by the caller), so a control that shares it is not quiet.
fn invoke(h: &mut H, ev: &Ev, s: &mut S) -> i64 {
    h(ev, s)
}

fn invoke_quiet(h: &mut H, ev: &Ev, s: &mut S) -> i64 {
    h(ev, s)
}

fn invoke_wrapped(h: &mut H, ev: &Ev, s: &mut S) -> i64 {
    h(ev, s)
}

fn invoke_wrapped_quiet(h: &mut H, ev: &Ev, s: &mut S) -> i64 {
    h(ev, s)
}

// the element is given to a function that calls it
pub struct Invoked {
    hs: Vec<(&'static str, H)>,
}

impl Invoked {
    fn fire(&mut self, ev: &Ev, s: &mut S) -> Option<i64> {
        for (name, h) in self.hs.iter_mut() {
            if *name == "a" {
                return Some(invoke(h, ev, s));
            }
        }
        None
    }
}

pub fn invoked_loop() {
    let mut s = S { total: 0 };
    let mut t = Invoked { hs: Vec::new() };
    t.hs.push(("a", Box::new(click)));
    t.fire(&Ev { n: source() }, &mut s); // @source(fiter-invoke)
    sink(s.total); // @sink(fiter-invoke)
}

pub struct InvokedQuiet {
    hs: Vec<(&'static str, H)>,
}

impl InvokedQuiet {
    fn fire(&mut self, ev: &Ev, s: &mut S) -> Option<i64> {
        for (name, h) in self.hs.iter_mut() {
            if *name == "a" {
                return Some(invoke_quiet(h, ev, s));
            }
        }
        None
    }
}

pub fn invoked_loop_nothing() {
    let mut s = S { total: 0 };
    let mut t = InvokedQuiet { hs: Vec::new() };
    t.hs.push(("a", Box::new(nothing)));
    t.fire(&Ev { n: source() }, &mut s);
    sink(s.total); // @sink(none)
}

fn count_quiet(mut next: H) -> H {
    Box::new(move |ev: &Ev, s: &mut S| next(ev, s))
}

fn guard_quiet(limit: i64, mut next: H) -> H {
    Box::new(move |ev: &Ev, s: &mut S| {
        if ev.n > limit {
            return 2;
        }
        next(ev, s)
    })
}

// wrapped by middleware: a closure that captured the next one
pub struct Wrapped {
    hs: Vec<(&'static str, H)>,
}

impl Wrapped {
    fn fire(&mut self, ev: &Ev, s: &mut S) -> Option<i64> {
        for (name, h) in self.hs.iter_mut() {
            if *name == "a" {
                return Some(invoke_wrapped(h, ev, s));
            }
        }
        None
    }
}

pub fn wrapped_loop() {
    let mut s = S { total: 0 };
    let mut t = Wrapped { hs: Vec::new() };
    t.hs.push(("a", count(guard(500, Box::new(click)))));
    t.fire(&Ev { n: source() }, &mut s); // @source(fiter-wrapped)
    sink(s.total); // @sink(fiter-wrapped)
}

pub struct WrappedQuiet {
    hs: Vec<(&'static str, H)>,
}

impl WrappedQuiet {
    fn fire(&mut self, ev: &Ev, s: &mut S) -> Option<i64> {
        for (name, h) in self.hs.iter_mut() {
            if *name == "a" {
                return Some(invoke_wrapped_quiet(h, ev, s));
            }
        }
        None
    }
}

pub fn wrapped_loop_nothing() {
    let mut s = S { total: 0 };
    let mut t = WrappedQuiet { hs: Vec::new() };
    t.hs.push(("a", count_quiet(guard_quiet(500, Box::new(nothing)))));
    t.fire(&Ev { n: source() }, &mut s);
    sink(s.total); // @sink(none)
}

// One list with two places that push to it: `on` and `add` have the same body (each builds the pair from its arguments and pushes
// it), so that the control checks that a push in either method is followed, and the element is given to a function that calls
// it. Each control has a type of its own, so that the closure of one push is the only one that decides whether the flow is found.
fn invoke_mixed_on(h: &mut H, ev: &Ev, s: &mut S) -> i64 {
    h(ev, s)
}

fn invoke_mixed_add(h: &mut H, ev: &Ev, s: &mut S) -> i64 {
    h(ev, s)
}

fn invoke_mixed_quiet(h: &mut H, ev: &Ev, s: &mut S) -> i64 {
    h(ev, s)
}

pub struct MixedOn {
    hs: Vec<(&'static str, H)>,
}

impl MixedOn {
    fn on(&mut self, name: &'static str, h: H) {
        self.hs.push((name, h));
    }

    fn add(&mut self, name: &'static str, h: H) {
        self.hs.push((name, h));
    }

    fn fire(&mut self, ev: &Ev, s: &mut S) -> Option<i64> {
        for (name, h) in self.hs.iter_mut() {
            if *name == "a" {
                return Some(invoke_mixed_on(h, ev, s));
            }
        }
        None
    }
}

pub fn mixed_on_loop() {
    let mut s = S { total: 0 };
    let mut t = MixedOn { hs: Vec::new() };
    t.on("a", Box::new(click));
    t.add("b", Box::new(nothing));
    t.fire(&Ev { n: source() }, &mut s); // @source(fiter-mixed-on)
    sink(s.total); // @sink(fiter-mixed-on)
}

pub struct MixedAdd {
    hs: Vec<(&'static str, H)>,
}

impl MixedAdd {
    fn on(&mut self, name: &'static str, h: H) {
        self.hs.push((name, h));
    }

    fn add(&mut self, name: &'static str, h: H) {
        self.hs.push((name, h));
    }

    fn fire(&mut self, ev: &Ev, s: &mut S) -> Option<i64> {
        for (name, h) in self.hs.iter_mut() {
            if *name == "a" {
                return Some(invoke_mixed_add(h, ev, s));
            }
        }
        None
    }
}

pub fn mixed_add_loop() {
    let mut s = S { total: 0 };
    let mut t = MixedAdd { hs: Vec::new() };
    t.on("a", Box::new(nothing));
    t.add("b", Box::new(click));
    t.fire(&Ev { n: source() }, &mut s); // @source(fiter-mixed-add)
    sink(s.total); // @sink(fiter-mixed-add)
}

pub struct MixedQuiet {
    hs: Vec<(&'static str, H)>,
}

impl MixedQuiet {
    fn on(&mut self, name: &'static str, h: H) {
        self.hs.push((name, h));
    }

    fn add(&mut self, name: &'static str, h: H) {
        self.hs.push((name, h));
    }

    fn fire(&mut self, ev: &Ev, s: &mut S) -> Option<i64> {
        for (name, h) in self.hs.iter_mut() {
            if *name == "a" {
                return Some(invoke_mixed_quiet(h, ev, s));
            }
        }
        None
    }
}

pub fn mixed_loop_nothing() {
    let mut s = S { total: 0 };
    let mut t = MixedQuiet { hs: Vec::new() };
    t.on("a", Box::new(nothing));
    t.add("b", Box::new(nothing));
    t.fire(&Ev { n: source() }, &mut s);
    sink(s.total); // @sink(none)
}
