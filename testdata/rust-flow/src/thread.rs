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

// the control: the closure captures a source and throws it away, and returns a constant: what the JoinHandle holds is
// what the closure returns, not what it captured.
pub fn spawn_join_drops_captured() {
    let x = source();
    let h = std::thread::spawn(move || {
        let _ = x.clone();
        7_i64
    });
    let v = h.join().unwrap();
    sink(v); // @sink(none)
}

// The callee of the closure is not known (a function pointer, a `dyn Fn`): what spawn runs cannot be followed to its end.
// rivus does not drop the flow silently: it reports the flow, which is a real one here, with the uncertainty
// unresolved_callee / unmodeled_library_call at the call, and says so. cmd/rivus/rust_thread_unknown_test.go pins both.
fn spawn_unknown_captured(f: fn(i64) -> i64) {
    let x = source(); // @source(spawn-unknown-captured)
    let h = std::thread::spawn(move || f(x));
    let v = h.join().unwrap();
    sink(v); // @sink(spawn-unknown-captured)
}

fn spawn_unknown_arg(f: Box<dyn Fn() -> i64 + Send + 'static>) {
    let h = std::thread::spawn(move || f());
    let v = h.join().unwrap();
    sink(v); // @sink(spawn-unknown-arg)
}

pub fn spawn_unknown_entry() {
    spawn_unknown_captured(|s| s);
    let y = source(); // @source(spawn-unknown-arg)
    spawn_unknown_arg(Box::new(move || y.clone()));
}
