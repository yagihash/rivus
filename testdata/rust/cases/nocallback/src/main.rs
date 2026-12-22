//! A call that gives no function (None) has no callee that could be unknown. A call that may give one does.

fn source() -> String {
    String::from("x")
}

fn sink(_s: &str) {}

fn none_generic() {
    dep::send(source(), None::<fn(&str)>);
}

fn none_literal() {
    dep::send_ptr(source(), None);
}

fn none_local() {
    let f: Option<fn(&str)> = None;
    dep::send_ptr(source(), f);
}

fn given() {
    dep::send(source(), Some(|s: &str| sink(s)));
}

fn param(f: Option<fn(&str)>) {
    dep::send_ptr(source(), f);
}

fn branch(b: bool) {
    let f: Option<fn(&str)> = if b { Some(sink) } else { None };
    dep::send_ptr(source(), f);
}

fn fill(f: &mut Option<fn(&str)>) {
    *f = Some(sink);
}

fn filled() {
    let mut f = None;
    fill(&mut f);
    dep::send_ptr(source(), f);
}

fn replaced() {
    let mut f: Option<fn(&str)> = None;
    f.replace(sink);
    dep::send_ptr(source(), f);
}

fn borrowed() {
    let mut f: Option<fn(&str)> = None;
    let r = &mut f;
    *r = Some(sink);
    dep::send_ptr(source(), f);
}

fn main() {
    none_generic();
    none_literal();
    none_local();
    given();
    param(None);
    branch(true);
    filled();
    replaced();
    borrowed();
}
