// A guard of `Mutex::lock`, `RwLock::write` and `RefCell::borrow_mut` keeps the shape of what it guards: a field written through it is read back as
// that field, not as every field of the object (the same as `Deref` and `Index`).
use std::cell::RefCell;
use std::rc::Rc;
use std::sync::{Arc, Mutex, RwLock};

use crate::{sink, source};

pub struct Inner {
    pub a: i64,
    pub b: i64,
}

pub struct Outer {
    pub x: Inner,
}

pub fn refcell_deep_same() {
    let s = Rc::new(RefCell::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.borrow_mut().x.a = source(); // @source(lock-shape-refcell)
    sink(s.borrow().x.a); // @sink(lock-shape-refcell)
}

pub fn refcell_deep_other() {
    let s = Rc::new(RefCell::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.borrow_mut().x.a = source();
    sink(s.borrow().x.b); // @sink(none)
}

pub fn mutex_deep_same() {
    let s = Arc::new(Mutex::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.lock().unwrap().x.a = source(); // @source(lock-shape-mutex)
    sink(s.lock().unwrap().x.a); // @sink(lock-shape-mutex)
}

pub fn rwlock_deep_same() {
    let s = Arc::new(RwLock::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.write().unwrap().x.a = source(); // @source(lock-shape-rwlock)
    sink(s.read().unwrap().x.a); // @sink(lock-shape-rwlock)
}

pub fn rwlock_deep_other() {
    let s = Arc::new(RwLock::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.write().unwrap().x.a = source();
    sink(s.read().unwrap().x.b); // @sink(none)
}
