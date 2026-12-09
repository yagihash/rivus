// `thread::spawn` runs its closure on its own, and `join` hands back what the closure returned (as a Result).
use crate::{sink, source};

pub fn spawn_join() {
    let x = source(); // @source(spawn-join)
    let h = std::thread::spawn(move || x.clone());
    let v = h.join().unwrap();
    sink(v); // @sink(spawn-join)
}

// the control: the source is in the function, but the thread does not take it
pub fn spawn_join_clean() {
    let _k = source();
    let y: i64 = 20;
    let h = std::thread::spawn(move || y.clone());
    let v = h.join().unwrap();
    sink(v); // @sink(none)
}
