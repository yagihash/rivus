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

// the control: the closure captures a source and throws it away, and returns a constant. The model of spawn hands the
// closure's captures to the JoinHandle, whole, because the summary of a closure does not yet carry what it returns in
// every form (an await, an async block, a channel): the sink is reported wrongly until it does.
pub fn spawn_join_drops_captured() {
    let x = source();
    let h = std::thread::spawn(move || {
        let _ = x.clone();
        7_i64
    });
    let v = h.join().unwrap();
    sink(v); // @sink(none) @fp
}
