// `std::sync::mpsc::channel` hands back the two ends of one queue: what the Sender sends, the Receiver receives.
use crate::{sink, source};
use std::sync::mpsc;

pub fn send_recv() {
    let (tx, rx) = mpsc::channel();
    tx.send(source()).unwrap(); // @source(mpsc-send-recv)
    let v = rx.recv().unwrap();
    sink(v); // @sink(mpsc-send-recv)
}

// a clone of the Sender sends to the same queue
pub fn clone_send() {
    let (tx, rx) = mpsc::channel();
    let tx2 = tx.clone();
    tx2.send(source()).unwrap(); // @source(mpsc-clone-send)
    let v = rx.try_recv().unwrap();
    sink(v); // @sink(mpsc-clone-send)
}

// the control: what goes into another channel does not come out of this one
pub fn other_channel_clean() {
    let (tx_a, rx_a) = mpsc::channel();
    let (tx_b, rx_b) = mpsc::channel();
    tx_a.send(source()).unwrap();
    tx_b.send(1_i64).unwrap();
    let b = rx_b.recv().unwrap();
    let a: i64 = rx_a.recv().unwrap();
    sink(b); // @sink(none)
    let _ = a;
}

fn send_in_callee(tx: &mpsc::Sender<i64>, v: i64) {
    tx.send(v).unwrap();
}

// the Sender is given to a function that sends on it
pub fn send_in_function() {
    let (tx, rx) = mpsc::channel();
    send_in_callee(&tx, source()); // @source(mpsc-in-function)
    let v = rx.recv_timeout(std::time::Duration::from_secs(1)).unwrap();
    sink(v); // @sink(mpsc-in-function)
}

// the control: the function sends a constant on one channel, the source goes to the other
pub fn send_in_function_clean() {
    let (tx_a, rx_a) = mpsc::channel();
    let (tx_b, _rx_b) = mpsc::channel();
    send_in_callee(&tx_a, 1);
    send_in_callee(&tx_b, source());
    let a = rx_a.recv().unwrap();
    sink(a); // @sink(none)
}

// the Sender is moved into a thread, which sends on it.
pub fn send_in_thread() {
    let (tx, rx) = mpsc::channel();
    let s = source(); // @source(mpsc-thread)
    let h = std::thread::spawn(move || {
        tx.send(s).unwrap();
    });
    let v = rx.recv().unwrap();
    h.join().unwrap();
    sink(v); // @sink(mpsc-thread)
}

// the control: the thread sends a constant, the source goes to another channel
pub fn send_in_thread_clean() {
    let (tx, rx) = mpsc::channel();
    let (tx_b, _rx_b) = mpsc::channel();
    let s = source();
    let h = std::thread::spawn(move || {
        tx.send(1_i64).unwrap();
        tx_b.send(s).unwrap();
    });
    let v = rx.recv().unwrap();
    h.join().unwrap();
    sink(v); // @sink(none)
}

pub fn send_in_closure() {
    let (tx, rx) = mpsc::channel();
    let s = source(); // @source(mpsc-closure)
    let f = move || {
        tx.send(s).unwrap();
    };
    f();
    let v = rx.recv().unwrap();
    sink(v); // @sink(mpsc-closure)
}

fn send_value(tx: mpsc::Sender<i64>, v: i64) {
    tx.send(v).unwrap();
}

pub fn send_by_value() {
    let (tx, rx) = mpsc::channel();
    send_value(tx, source()); // @source(mpsc-byvalue)
    let v = rx.recv().unwrap();
    sink(v); // @sink(mpsc-byvalue)
}

// KNOWN UNMODELED: `Receiver::iter` and `into_iter` (`for v in rx`) have no model with `channel: true`. The flow is still found, by
// luck of the generic `IntoIterator::into_iter` model and, for `iter`, of the default of a call that is not known (an
// unmodeled_call on its path). The cases pin that, so that a change to either of them is seen here.
pub fn recv_by_iter() {
    let (tx, rx) = mpsc::channel();
    tx.send(source()).unwrap(); // @source(mpsc-for-rx)
    drop(tx);
    for v in rx {
        sink(v); // @sink(mpsc-for-rx)
    }
}

pub fn recv_by_iter_method() {
    let (tx, rx) = mpsc::channel();
    tx.send(source()).unwrap(); // @source(mpsc-rx-iter)
    drop(tx);
    for v in rx.iter() {
        sink(v); // @sink(mpsc-rx-iter)
    }
}
