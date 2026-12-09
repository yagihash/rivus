// `?` calls Try::branch, which makes a ControlFlow of a Result or an Option, and the code after it reads Continue.0 and
// Break.0 (cmd/rivus/rust_flow_test.go runs the fixture with -numeric-taint).
use crate::{sink, source};

fn pass(r: Result<i64, i64>) -> Result<i64, i64> {
    let v = r?;
    Ok(v)
}

pub fn try_ok() {
    let a = source(); // @source(try-ok)
    let out = match pass(Ok(a)) {
        Ok(v) => v,
        Err(e) => e,
    };
    sink(out); // @sink(try-ok)
}

pub fn try_err() {
    let a = source(); // @source(try-err)
    let out = match pass(Err(a)) {
        Ok(v) => v,
        Err(e) => e,
    };
    sink(out); // @sink(try-err)
}

fn first(o: Option<i64>) -> Option<i64> {
    let v = o?;
    Some(v)
}

pub fn try_some() {
    let a = source(); // @source(try-some)
    let out = first(Some(a)).unwrap_or(0);
    sink(out); // @sink(try-some)
}

// the control: the source is in the function, but not in what `?` carries
pub fn try_ok_clean() {
    let _k = source();
    let out = match pass(Ok(1)) {
        Ok(v) => v,
        Err(e) => e,
    };
    sink(out); // @sink(none)
}
