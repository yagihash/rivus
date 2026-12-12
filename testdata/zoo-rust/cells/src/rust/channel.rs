// @cell(F/rust/channel)
// @shape: a value is sent on an mpsc channel and received by the other end
use std::sync::mpsc;
use zoo_mark as m;

pub fn register() {
    m::case("F/rust/channel/vuln", vuln);
    m::case("F/rust/channel/fixed", fixed);
    m::case("F/rust/channel/decoy", decoy);
    m::case("F/rust/channel/vuln2", vuln2);
}

fn vuln() { // @vuln
    let (tx, rx) = mpsc::channel();
    tx.send(m::src("rust-channel-vuln")).unwrap(); // @source(rust-channel-vuln)
    let v: String = rx.recv().unwrap();
    m::sink_cmd(&v); // @sink(rust-channel-vuln)
}

fn fixed() { // @fixed
    let (tx, rx) = mpsc::channel();
    tx.send(m::clean_cmd(&m::src("rust-channel-fixed"))).unwrap();
    let v: String = rx.recv().unwrap();
    m::sink_cmd(&v); // @sink(none)
}

fn decoy() { // @decoy
    let (tx_a, rx_a) = mpsc::channel();
    let (tx_b, rx_b) = mpsc::channel();
    tx_a.send(m::src("rust-channel-decoy")).unwrap(); // @source(rust-channel-decoy)
    tx_b.send("constant".to_string()).unwrap();
    let b: String = rx_b.recv().unwrap();
    let a: String = rx_a.recv().unwrap();
    m::sink_cmd(&b); // @sink(none) @nosink(rust-channel-decoy)
    m::sink_sql(&a); // @sink(rust-channel-decoy)
}

fn vuln2() { // @vuln
    let (tx, rx) = mpsc::sync_channel(2);
    let tx2 = tx.clone();
    tx.try_send(m::src("rust-channel-sync")).unwrap(); // @source(rust-channel-sync)
    let v: String = rx.recv_timeout(std::time::Duration::from_secs(1)).unwrap();
    tx2.send("constant".to_string()).unwrap();
    let _ = rx.try_recv();
    m::sink_cmd(&v); // @sink(rust-channel-sync)
}
