use crate::{sink, source};

// Two shapes of a list of functions that `rust-flow/src/fn_iter.rs` could not follow when it was written (it builds the pair
// from the arguments in the method that pushes, and does not give the list to a callee that calls its elements). Both are
// found now, so they are flows. The closure has a message type of its own, so that the closures of the other files do not reach
// its sink. The controls below push a closure of the same type to another list that is never fired, and it is reported (`@fp`,
// XTALK): both shapes are found because every `Fn` closure of the type is a callee, not because the contents of the list are followed.

// the pair is taken as an argument and pushed as it is
pub struct PairMsg(pub String);

type PairH = Box<dyn Fn(PairMsg)>;

pub struct PairHub {
    hs: Vec<(&'static str, PairH)>,
}

impl PairHub {
    fn add(&mut self, p: (&'static str, PairH)) {
        self.hs.push(p);
    }

    fn fire(&self, m: PairMsg) {
        for (_name, h) in self.hs.iter() {
            h(PairMsg(m.0.clone()));
        }
    }
}

pub fn pair_pushed_as_is() {
    let mut hub = PairHub { hs: Vec::new() };
    hub.add(("a", Box::new(|m: PairMsg| sink(&m.0)))); // @sink(fnlist-pair) @noisy(1)
    hub.fire(PairMsg(source())); // @source(fnlist-pair)
}

// the control: a closure of the same type is pushed to another list, which is never fired
pub fn pair_other_list() {
    let mut hub = PairHub { hs: Vec::new() };
    let mut idle = PairHub { hs: Vec::new() };
    idle.add(("b", Box::new(|m: PairMsg| sink(&m.0)))); // @sink(none) @fp
    let s = source(); // @source(fnlist-pair-other)
    hub.fire(PairMsg(s.clone()));
    sink(&s); // @sink(fnlist-pair-other)
}

// the address of the list is given to a function that calls its elements
pub struct AddrMsg(pub String);

type AddrH = Box<dyn Fn(AddrMsg)>;

pub struct AddrHub {
    hs: Vec<(&'static str, AddrH)>,
}

fn call_all(hs: &mut Vec<(&'static str, AddrH)>, m: &AddrMsg) {
    for (_name, h) in hs.iter_mut() {
        h(AddrMsg(m.0.clone()));
    }
}

impl AddrHub {
    fn on(&mut self, name: &'static str, h: AddrH) {
        self.hs.push((name, h));
    }

    fn fire(&mut self, m: &AddrMsg) {
        call_all(&mut self.hs, m);
    }
}

pub fn list_address_given() {
    let mut hub = AddrHub { hs: Vec::new() };
    hub.on("a", Box::new(|m: AddrMsg| sink(&m.0))); // @sink(fnlist-addr) @noisy(1)
    hub.fire(&AddrMsg(source())); // @source(fnlist-addr)
}

// the control: a closure of the same type is pushed to another list, which is never fired
pub fn addr_other_list() {
    let mut hub = AddrHub { hs: Vec::new() };
    let mut idle = AddrHub { hs: Vec::new() };
    idle.on("b", Box::new(|m: AddrMsg| sink(&m.0))); // @sink(none) @fp
    let s = source(); // @source(fnlist-addr-other)
    hub.fire(&AddrMsg(s.clone()));
    sink(&s); // @sink(fnlist-addr-other)
}
