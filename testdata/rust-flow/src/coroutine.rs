// A future that is made here and handed to a function that polls it (`block_on`-like): what the future holds comes out of
// its `Poll::Ready`. The function that polls has the future only as a parameter, so what it returns is told by its
// summary, not by the body of the future.
use crate::{sink, source};
use std::future::Future;
use std::task::{Context, Poll, Waker};

fn block_on<F: Future>(fut: F) -> F::Output {
    let mut pinned = Box::pin(fut);
    let mut cx = Context::from_waker(Waker::noop());
    loop {
        if let Poll::Ready(v) = Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

async fn leaf(n: i64) -> i64 {
    n
}

// an async block that captures a source, handed to the function that polls it
pub fn block_argument() {
    let s = source(); // @source(coroutine-block-argument)
    let r = block_on(async move { s });
    sink(r); // @sink(coroutine-block-argument)
}

// the same, through a variable
pub fn block_variable() {
    let s = source(); // @source(coroutine-block-variable)
    let fut = async move { s };
    let r = block_on(fut);
    sink(r); // @sink(coroutine-block-variable)
}

// an await in the block
pub fn await_in_block() {
    let s = source(); // @source(coroutine-await)
    let r = block_on(async move { leaf(s).await });
    sink(r); // @sink(coroutine-await)
}

// the future of an async fn
pub fn async_fn_future() {
    let s = source(); // @source(coroutine-async-fn)
    let r = block_on(leaf(s));
    sink(r); // @sink(coroutine-async-fn)
}

// the control: the block captures a source and throws it away, and returns a constant
pub fn block_drops_captured() {
    let s = source();
    let r = block_on(async move {
        let _ = s;
        7_i64
    });
    sink(r); // @sink(none)
}

// the control: the block borrows `x` and gives it back at once, and `x` is assigned a source only after the future was polled
// (Rust does not let a variable that a live future borrows be written, so the block cannot see that write)
pub fn assigned_after_poll() {
    let mut x = 7_i64;
    let fut = async { x.clone() };
    let r = block_on(fut);
    x = source();
    let _ = x;
    sink(r); // @sink(none)
}

// the flow: the block borrows `x` that holds a source when the future is made
pub fn borrowed_source() {
    let x = source(); // @source(coroutine-borrowed)
    let fut = async { x.clone() };
    let r = block_on(fut);
    sink(r); // @sink(coroutine-borrowed)
}
