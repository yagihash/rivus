// A clone of an `Rc<RefCell<_>>` that a struct holds in a field is the same cell as the original: a write through the original handle is read through
// the field (`self.tx.borrow()`), as the write through the field is read through the original.
use std::cell::RefCell;
use std::rc::Rc;

use crate::{sink, source};

pub struct Tx {
    pub n: i64,
    pub m: i64,
}

pub struct Uow {
    tx: Rc<RefCell<Tx>>,
}

impl Uow {
    fn go(&self) {
        sink(self.tx.borrow().n); // @sink(rc-field-orig)
    }
    fn go_other(&self) {
        sink(self.tx.borrow().m); // @sink(none)
    }
}

fn new_tx() -> Rc<RefCell<Tx>> {
    Rc::new(RefCell::new(Tx { n: 0, m: 0 }))
}

pub fn orig_writes_field_reads() {
    let tx = new_tx();
    let u = Uow { tx: tx.clone() };
    tx.borrow_mut().n = source(); // @source(rc-field-orig)
    u.go();
}

pub fn orig_writes_other_field() {
    let tx = new_tx();
    let u = Uow { tx: tx.clone() };
    tx.borrow_mut().n = source();
    u.go_other();
}

pub fn orig_writes_rc_clone_fn() {
    let tx = new_tx();
    let u = Uow { tx: Rc::clone(&tx) };
    tx.borrow_mut().n = source(); // @source(rc-field-fn)
    sink(u.tx.borrow().n); // @sink(rc-field-fn)
}

pub fn written_before_field() {
    let tx = new_tx();
    tx.borrow_mut().n = source(); // @source(rc-field-before)
    let u = Uow { tx: tx.clone() };
    u.go_before();
}

impl Uow {
    fn go_before(&self) {
        sink(self.tx.borrow().n); // @sink(rc-field-before)
    }
}

pub struct Guard {
    tx: Rc<RefCell<Tx>>,
}

impl Drop for Guard {
    fn drop(&mut self) {
        sink(self.tx.borrow().n); // @sink(rc-field-drop)
    }
}

pub fn drop_reads() {
    let tx = new_tx();
    tx.borrow_mut().n = source(); // @source(rc-field-drop)
    let _g = Guard { tx: tx.clone() };
}

pub fn field_writes_orig_reads() {
    let tx = new_tx();
    let u = Uow { tx: tx.clone() };
    u.tx.borrow_mut().n = source(); // @source(rc-field-rev)
    sink(tx.borrow().n); // @sink(rc-field-rev)
}

pub fn other_rc_not_aliased() {
    let tx = new_tx();
    let other = new_tx();
    let u = Uow { tx: other.clone() };
    tx.borrow_mut().n = source();
    u.go_other_cell();
}

impl Uow {
    fn go_other_cell(&self) {
        sink(self.tx.borrow().n); // @sink(none)
    }
}

pub fn rc_fn_orig_writes() {
    let tx = new_tx();
    let u = Uow { tx: Rc::clone(&tx) };
    tx.borrow_mut().n = source(); // @source(rc-field-fn-method)
    u.go_fn();
}

impl Uow {
    fn go_fn(&self) {
        sink(self.tx.borrow().n); // @sink(rc-field-fn-method)
    }
}

pub fn rc_local_clone() {
    let tx = new_tx();
    let t2 = tx.clone();
    tx.borrow_mut().n = source(); // @source(rc-field-local)
    sink(t2.borrow().n); // @sink(rc-field-local)
}

pub fn rc_move_in() {
    let tx = new_tx();
    let u = Uow { tx };
    u.tx.borrow_mut().n = source(); // @source(rc-field-move)
    u.go_moved();
}

impl Uow {
    fn go_moved(&self) {
        sink(self.tx.borrow().n); // @sink(rc-field-move)
    }
}

pub fn rc_local_then_field() {
    let tx = new_tx();
    let t2 = tx.clone();
    let u = Uow { tx: t2 };
    tx.borrow_mut().n = source(); // @source(rc-field-lf)
    sink(u.tx.borrow().n); // @sink(rc-field-lf)
}

pub fn rc_same_fn_before() {
    let tx = new_tx();
    tx.borrow_mut().n = source(); // @source(rc-field-sfb)
    let u = Uow { tx: tx.clone() };
    sink(u.tx.borrow().n); // @sink(rc-field-sfb)
}
