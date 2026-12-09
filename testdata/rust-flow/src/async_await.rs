// An executor of one thread, as the fixtures of rivus-bench write it: it pins the future and polls it until it is ready. The poll
// of a future that is a type parameter runs the body of a coroutine (an `async` block, the future of an `async fn`) of the crate.
use crate::{sink, source};
use std::future::Future;
use std::task::{Context, Poll, Waker};

fn block_on<F: Future>(fut: F) -> F::Output {
    let mut pinned = Box::pin(fut);
    let mut cx = Context::from_waker(Waker::noop());
    loop {
        if let Poll::Ready(v) = pinned.as_mut().poll(&mut cx) {
            return v;
        }
    }
}

async fn pass(n: i64) -> i64 {
    n
}

pub fn async_fn() {
    let a = source(); // @source(async-fn)
    let r = block_on(pass(a));
    sink(r); // @sink(async-fn)
}

pub fn async_block() {
    let a = source(); // @source(async-block)
    let r = block_on(async move { a });
    sink(r); // @sink(async-block)
}

pub fn await_in_block() {
    let a = source(); // @source(await-in-block)
    let r = block_on(async move { pass(a).await });
    sink(r); // @sink(await-in-block)
}
