// A `ref mut` binding of an enum's payload names one place: `*v = 10` through it writes over what the payload held, so the source that was in it is gone.
use crate::{sink, sink_str, source, source_str};

pub fn ref_mut_int_overwritten() {
    let mut o = Some(source());
    match o {
        Some(ref mut v) => *v = 10,
        None => {}
    }
    if let Some(x) = o {
        sink(x); // @sink(none)
    }
}

pub fn ref_mut_string_overwritten() {
    let mut o = Some(source_str());
    match o {
        Some(ref mut v) => *v = String::from("10"),
        None => {}
    }
    if let Some(x) = o {
        sink_str(x); // @sink(none)
    }
}

// The write is in one arm of a branch only: the other path keeps the source, so the flow stays.
pub fn ref_mut_overwritten_on_one_branch(c: bool) {
    let mut o = Some(source()); // @source(ref-mut-branch)
    match o {
        Some(ref mut v) if c => *v = 10,
        _ => {}
    }
    if let Some(x) = o {
        sink(x); // @sink(ref-mut-branch)
    }
}
