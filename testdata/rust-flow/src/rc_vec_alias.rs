// A clone of an `Rc<RefCell<_>>` that a Vec holds (`push`, `vec![]`, a tuple in the Vec, a Vec in a struct) is the same cell as the original:
// what is written through the element is read through the original, as it is for a clone that a struct holds in a field (rc_field_alias.rs).
use std::cell::RefCell;
use std::rc::Rc;

use crate::{sink, source};

pub struct Tx {
    pub n: i64,
    pub m: i64,
}

fn new_tx() -> Rc<RefCell<Tx>> {
    Rc::new(RefCell::new(Tx { n: 0, m: 0 }))
}

pub fn push_iter() {
    let seen = new_tx();
    let mut v = Vec::new();
    v.push(seen.clone());
    for s in v.iter() {
        s.borrow_mut().n = source(); // @source(rcv-push)
    }
    sink(seen.borrow().n); // @sink(rcv-push)
}

pub fn push_other_rc() {
    let seen = new_tx();
    let other = new_tx();
    let mut v = Vec::new();
    v.push(other.clone());
    for s in v.iter() {
        s.borrow_mut().n = source();
    }
    sink(seen.borrow().n); // @sink(none)
}

pub fn vec_macro_index() {
    let seen = new_tx();
    let v = vec![seen.clone()];
    v[0].borrow_mut().n = source(); // @source(rcv-macro)
    sink(seen.borrow().n); // @sink(rcv-macro)
}

pub fn vec_macro_other_rc() {
    let seen = new_tx();
    let other = new_tx();
    let v = vec![other.clone()];
    v[0].borrow_mut().n = source();
    sink(seen.borrow().n); // @sink(none)
}

pub fn push_tuple() {
    let seen = new_tx();
    let mut v: Vec<(&str, Rc<RefCell<Tx>>)> = Vec::new();
    v.push(("t", seen.clone()));
    for (_, s) in v.iter() {
        s.borrow_mut().n = source(); // @source(rcv-tuple)
    }
    sink(seen.borrow().n); // @sink(rcv-tuple)
}

pub fn push_tuple_other_rc() {
    let seen = new_tx();
    let other = new_tx();
    let mut v: Vec<(&str, Rc<RefCell<Tx>>)> = Vec::new();
    v.push(("t", other.clone()));
    for (_, s) in v.iter() {
        s.borrow_mut().n = source();
    }
    sink(seen.borrow().n); // @sink(none)
}

// The Vec is a field of a struct, filled by a method (`subscribe`). This is not found yet (investigation 00829-gentle-oriole): the write
// through the element is cut before the field of the pair, and taking a cut write for a write to the clone reports the other field of what
// the original holds too (a false_positive in rivus-bench's eventbus). The sink is annotated none as a record of today's answer: when the
// shape is found, it is a flow (written through the element, read through the original) and this annotation changes with it.
pub struct Bus {
    subs: Vec<(&'static str, Rc<RefCell<Tx>>)>,
}

impl Bus {
    fn subscribe(&mut self, topic: &'static str, h: Rc<RefCell<Tx>>) {
        self.subs.push((topic, h));
    }
    fn publish(&self) {
        for (_, s) in self.subs.iter() {
            s.borrow_mut().n = source();
        }
    }
}

pub fn bus_subscribe() {
    let seen = new_tx();
    let mut bus = Bus { subs: Vec::new() };
    bus.subscribe("t", seen.clone());
    bus.publish();
    sink(seen.borrow().n); // @sink(none)
}

pub fn bus_subscribe_other_rc() {
    let seen = new_tx();
    let other = new_tx();
    let mut bus = Bus { subs: Vec::new() };
    bus.subscribe("t", other.clone());
    bus.publish();
    sink(seen.borrow().n); // @sink(none)
}
