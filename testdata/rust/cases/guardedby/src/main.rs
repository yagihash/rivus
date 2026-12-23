//! Checks of a value before the sink (Finding.GuardedBy). A function whose name ends in `_g` has a check that returns or
//! panics before the sink, one that does not has none.

fn source() -> String {
    String::from("x")
}

fn sink(_s: &str) {}

fn invalid(s: &str) -> bool {
    s.contains('"')
}

fn helper_g() {
    let t = source();
    if invalid(&t) {
        return;
    }
    sink(&t);
}

fn inline_g() {
    let t = source();
    if !t.is_ascii() {
        panic!("bad");
    }
    sink(&t);
}

fn plain() {
    sink(&source());
}

fn after() {
    let t = source();
    sink(&t);
    if invalid(&t) {
        return;
    }
    plain();
}

fn no_return() {
    let t = source();
    if invalid(&t) {
        println!("bad");
    }
    sink(&t);
}

fn other_value(closed: bool) {
    let t = source();
    if closed {
        return;
    }
    sink(&t);
}

fn main() {
    helper_g();
    inline_g();
    plain();
    after();
    no_return();
    other_value(std::env::args().count() > 1);
}
