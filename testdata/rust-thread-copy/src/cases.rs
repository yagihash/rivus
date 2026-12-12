// A closure that `thread::spawn` runs has what it captured in the fields of its environment. A number, a string or a bool that `move`
// put there is a copy that the thread owns: the sink has no note about the order of the thread (concurrency). What is shared with the
// parent (an Arc, a Mutex, a channel, a struct, a box, a collection) keeps it. Each case's sink is in the
// function whose name starts with `copy` (no note; `helper` is the one that copy_through_helper calls) or `keep` (the note).
use crate::{sink, sink_bool, sink_str, source, source_bool, source_str};
use std::sync::{mpsc, Arc, Mutex};

pub fn copy_number() {
    let x = source();
    let h = std::thread::spawn(move || sink(x));
    h.join().unwrap();
}

pub fn copy_string() {
    let s = source_str();
    let h = std::thread::spawn(move || sink_str(s));
    h.join().unwrap();
}

pub fn copy_bool() {
    let b = source_bool();
    let h = std::thread::spawn(move || sink_bool(b));
    h.join().unwrap();
}

fn helper(v: i64) {
    sink(v);
}

pub fn copy_through_helper() {
    let x = source();
    let h = std::thread::spawn(move || helper(x));
    h.join().unwrap();
}

// a copy and a shared value in one closure: the sink reads the copy
pub fn copy_two_captures() {
    let x = source();
    let m = Arc::new(Mutex::new(0_i64));
    let m2 = Arc::clone(&m);
    let h = std::thread::spawn(move || {
        *m2.lock().unwrap() += 1;
        sink(x);
    });
    h.join().unwrap();
}

pub fn keep_arc_mutex() {
    let m = Arc::new(Mutex::new(source()));
    let m2 = Arc::clone(&m);
    let h = std::thread::spawn(move || sink(*m2.lock().unwrap()));
    h.join().unwrap();
}

struct Holder {
    n: i64,
}

impl Holder {
    fn get(&self) -> i64 {
        self.n
    }
}

// the closure uses the struct as a whole (a method on it), so what it captured is the struct, not the number in it
pub fn keep_struct() {
    let hd = Holder { n: source() };
    let h = std::thread::spawn(move || sink(hd.get()));
    h.join().unwrap();
}

pub fn keep_box() {
    let b = Box::new(source());
    let h = std::thread::spawn(move || sink(*b));
    h.join().unwrap();
}

pub fn keep_channel() {
    let (tx, rx) = mpsc::channel();
    tx.send(source()).unwrap();
    let h = std::thread::spawn(move || sink(rx.recv().unwrap()));
    h.join().unwrap();
}

pub fn keep_vec() {
    let v = vec![source()];
    let h = std::thread::spawn(move || sink(v[0]));
    h.join().unwrap();
}
