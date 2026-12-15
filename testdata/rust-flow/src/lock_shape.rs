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

// `unwrap` and `expect` open the payload of an Option or a Result that keeps its shape: the fields of the payload are the fields of the result
pub struct P {
    pub a: i64,
    pub b: i64,
}

fn mk() -> Result<P, String> {
    Ok(P { a: source(), b: 0 }) // @source(unwrap-fn)
}

pub fn result_unwrap_call() {
    sink(mk().unwrap().a); // @sink(unwrap-fn)
}

pub fn result_unwrap_local() {
    let r: Result<P, String> = Ok(P { a: source(), b: 0 }); // @source(unwrap-local)
    sink(r.unwrap().a); // @sink(unwrap-local)
}

pub fn result_expect_local() {
    let r: Result<P, String> = Ok(P { a: source(), b: 0 }); // @source(expect-local)
    sink(r.expect("x").a); // @sink(expect-local)
}

pub fn result_unwrap_scalar() {
    let r: Result<i64, String> = Ok(source()); // @source(unwrap-scalar)
    sink(r.unwrap()); // @sink(unwrap-scalar)
}

pub fn result_unwrap_other_field() {
    let r: Result<P, String> = Ok(P { a: source(), b: 0 });
    sink(r.unwrap().b); // @sink(none)
}

pub fn option_unwrap_local() {
    let o: Option<P> = Some(P { a: source(), b: 0 }); // @source(unwrap-option)
    sink(o.unwrap().a); // @sink(unwrap-option)
}

pub fn option_unwrap_other_field() {
    let o: Option<P> = Some(P { a: source(), b: 0 });
    sink(o.unwrap().b); // @sink(none)
}

pub fn mutex_deep_other() {
    let s = Arc::new(Mutex::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.lock().unwrap().x.a = source();
    sink(s.lock().unwrap().x.b); // @sink(none)
}

// `try_lock`, `try_read` and `try_write` hand out the same guard as `lock`, `read` and `write`
pub fn try_lock_deep_same() {
    let s = Arc::new(Mutex::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.try_lock().unwrap().x.a = source(); // @source(lock-shape-try-lock)
    sink(s.try_lock().unwrap().x.a); // @sink(lock-shape-try-lock)
}

pub fn try_lock_deep_other() {
    let s = Arc::new(Mutex::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.try_lock().unwrap().x.a = source();
    sink(s.try_lock().unwrap().x.b); // @sink(none)
}

pub fn try_rwlock_deep_same() {
    let s = Arc::new(RwLock::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.try_write().unwrap().x.a = source(); // @source(lock-shape-try-rwlock)
    sink(s.try_read().unwrap().x.a); // @sink(lock-shape-try-rwlock)
}

pub fn try_rwlock_deep_other() {
    let s = Arc::new(RwLock::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.try_write().unwrap().x.a = source();
    sink(s.try_read().unwrap().x.b); // @sink(none)
}

// `expect` of a guard
pub fn mutex_expect_same() {
    let s = Arc::new(Mutex::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.lock().expect("x").x.a = source(); // @source(lock-shape-expect)
    sink(s.lock().expect("x").x.a); // @sink(lock-shape-expect)
}

pub fn mutex_expect_other() {
    let s = Arc::new(Mutex::new(Outer { x: Inner { a: 0, b: 0 } }));
    s.lock().expect("x").x.a = source();
    sink(s.lock().expect("x").x.b); // @sink(none)
}

// `Option::expect` has no `alias` and `keep_shape` in its model yet, unlike `Option::unwrap`
pub fn option_expect_local() {
    let o: Option<P> = Some(P { a: source(), b: 0 }); // @source(expect-option)
    sink(o.expect("x").a); // @sink(expect-option)
}
