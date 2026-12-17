// A closure that is not `move` captures the clone of an `Rc<RefCell<_>>` by reference (`&ed`): what it writes through the clone is read
// through the original, as for a clone that a struct or a Vec holds (rc_field_alias.rs, rc_vec_alias.rs). A `move` closure and another `Rc` are the controls.
// The write through the clone is a write to the whole of what the original holds (`@fp` on the other field), for a `move` closure as well as for this one.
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

pub fn ref_closure_direct() {
    let e = new_tx();
    let ed = e.clone();
    let mut dead = |v: i64| {
        ed.borrow_mut().n = v;
    };
    dead(source()); // @source(rcc-ref)
    sink(e.borrow().n); // @sink(rcc-ref)
}

pub fn ref_closure_other_field() {
    let e = new_tx();
    let ed = e.clone();
    let mut dead = |v: i64| {
        ed.borrow_mut().n = v;
    };
    dead(source());
    sink(e.borrow().m); // @sink(none) @fp
}

pub fn ref_closure_other_rc() {
    let e = new_tx();
    let other = new_tx();
    let od = other.clone();
    let mut dead = |v: i64| {
        od.borrow_mut().n = v;
    };
    dead(source());
    sink(e.borrow().n); // @sink(none)
}

fn run(f: &mut dyn FnMut(i64), v: i64) {
    f(v);
}

pub fn ref_closure_dyn_arg() {
    let e = new_tx();
    let ed = e.clone();
    let mut dead = |v: i64| {
        ed.borrow_mut().n = v;
    };
    run(&mut dead, source()); // @source(rcc-dyn)
    sink(e.borrow().n); // @sink(rcc-dyn)
}

pub fn ref_closure_dyn_arg_other_rc() {
    let e = new_tx();
    let other = new_tx();
    let od = other.clone();
    let mut dead = |v: i64| {
        od.borrow_mut().n = v;
    };
    run(&mut dead, source());
    sink(e.borrow().n); // @sink(none)
}

pub fn move_closure() {
    let e = new_tx();
    let ed = e.clone();
    let mut dead = move |v: i64| {
        ed.borrow_mut().n = v;
    };
    dead(source()); // @source(rcc-move)
    sink(e.borrow().n); // @sink(rcc-move)
}

pub fn move_closure_other_rc() {
    let e = new_tx();
    let other = new_tx();
    let od = other.clone();
    let mut dead = move |v: i64| {
        od.borrow_mut().n = v;
    };
    dead(source());
    sink(e.borrow().n); // @sink(none)
}

pub fn move_closure_other_field() {
    let e = new_tx();
    let ed = e.clone();
    let mut dead = move |v: i64| {
        ed.borrow_mut().n = v;
    };
    dead(source());
    sink(e.borrow().m); // @sink(none) @fp
}
