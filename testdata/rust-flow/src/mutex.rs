// `Arc<Mutex<_>>`: a value written through one handle (`lock()` and an assignment through the guard) is read through every other handle of the same Arc.
use crate::{sink, source};
use std::sync::{Arc, Mutex};

pub fn direct() {
    let m = Mutex::new(0_i64);
    *m.lock().unwrap() = source(); // @source(mutex-direct)
    sink(*m.lock().unwrap()); // @sink(mutex-direct)
}

pub fn clone_alias() {
    let shared = Arc::new(Mutex::new(0_i64));
    let s2 = Arc::clone(&shared);
    *s2.lock().unwrap() = source(); // @source(mutex-clone)
    sink(*shared.lock().unwrap()); // @sink(mutex-clone)
}

pub fn in_closure() {
    let shared = Arc::new(Mutex::new(0_i64));
    let s2 = Arc::clone(&shared);
    let v = source(); // @source(mutex-closure)
    let f = move || {
        *s2.lock().unwrap() = v;
    };
    f();
    sink(*shared.lock().unwrap()); // @sink(mutex-closure)
}

pub fn in_thread() {
    let shared = Arc::new(Mutex::new(0_i64));
    let s2 = Arc::clone(&shared);
    let v = source(); // @source(mutex-thread)
    std::thread::spawn(move || {
        *s2.lock().unwrap() = v;
    })
    .join()
    .unwrap();
    sink(*shared.lock().unwrap()); // @sink(mutex-thread)
}

// the control: the thread writes the source to one Arc and a constant to the other; the sink reads the other
pub fn in_thread_other_clean() {
    let a = Arc::new(Mutex::new(0_i64));
    let b = Arc::new(Mutex::new(0_i64));
    let (a2, b2) = (Arc::clone(&a), Arc::clone(&b));
    let v = source();
    std::thread::spawn(move || {
        *a2.lock().unwrap() = v;
        *b2.lock().unwrap() = 1;
    })
    .join()
    .unwrap();
    sink(*b.lock().unwrap()); // @sink(none)
}

fn write_through(s: &Arc<Mutex<i64>>, v: i64) {
    *s.lock().unwrap() = v;
}

// the Arc handle is given by reference to a function that writes through it
pub fn through_function() {
    let shared = Arc::new(Mutex::new(0_i64));
    let s2 = Arc::clone(&shared);
    write_through(&s2, source()); // @source(mutex-fn)
    sink(*shared.lock().unwrap()); // @sink(mutex-fn)
}

// the control: the function writes through the handle of the other Arc
pub fn through_function_clean() {
    let a = Arc::new(Mutex::new(0_i64));
    let b = Arc::new(Mutex::new(0_i64));
    let a2 = Arc::clone(&a);
    write_through(&a2, source());
    sink(*b.lock().unwrap()); // @sink(none)
}

// `.clone()` on the Arc, not `Arc::clone`
pub fn method_clone_in_closure() {
    let shared = Arc::new(Mutex::new(0_i64));
    let s2 = shared.clone();
    let v = source(); // @source(mutex-method-clone)
    let f = move || {
        *s2.lock().unwrap() = v;
    };
    f();
    sink(*shared.lock().unwrap()); // @sink(mutex-method-clone)
}
