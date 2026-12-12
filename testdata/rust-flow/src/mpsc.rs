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
