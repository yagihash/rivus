// An async fn that is given two arguments (one a source, the other a struct that is not) makes a future that holds both. What the
// future holds is its parameters, so the field of the one that is not a source stays quiet, and the argument that is a source is found.
use crate::{sink, sink_str, source};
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

pub struct Frame {
    pub n: i64,
    pub text: String,
}

async fn text_of(n: i64, f: Frame) -> String {
    let _ = n;
    f.text
}

async fn n_of(n: i64, f: Frame) -> i64 {
    let _ = f;
    n
}

// the field of the argument that is not a source is read in the body: quiet
pub fn two_args_other() {
    let s = source();
    let r = block_on(text_of(s, Frame { n: 0, text: String::new() }));
    sink_str(r); // @sink(none)
}

// the argument that is a source is read in the body: found
pub fn two_args_same() {
    let s = source(); // @source(flat-two-args)
    let r = block_on(n_of(s, Frame { n: 0, text: String::new() }));
    sink(r); // @sink(flat-two-args)
}
