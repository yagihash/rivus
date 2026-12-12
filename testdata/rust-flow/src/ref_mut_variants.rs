// An enum with a payload in two variants: a `ref mut` write in one arm overwrites the payload of that arm's variant only, so a source held by the other variant keeps flowing.
use crate::{sink, source};

pub enum E {
    A(i64),
    B(i64),
}

// The write is on A's payload; the source is in B's, which the B arm did not touch.
pub fn variant_other_arm_kept() {
    let mut e = E::B(source()); // @source(variant-b)
    match e {
        E::A(ref mut v) => *v = 0,
        E::B(_) => {}
    }
    if let E::B(x) = e {
        sink(x); // @sink(variant-b)
    }
}

// The same through a `&mut` scrutinee.
pub fn variant_other_arm_kept_through_ref() {
    let mut e = E::B(source()); // @source(variant-b-ref)
    match &mut e {
        E::A(ref mut v) => *v = 0,
        E::B(_) => {}
    }
    if let E::B(x) = e {
        sink(x); // @sink(variant-b-ref)
    }
}

// The write is on the payload that holds the source: the flow is gone.
pub fn variant_same_arm_overwritten() {
    let mut e = E::A(source());
    match e {
        E::A(ref mut v) => *v = 0,
        E::B(_) => {}
    }
    if let E::A(x) = e {
        sink(x); // @sink(none)
    }
}

// The write is in another arm than the one that holds the source: the flow stays.
pub fn variant_write_in_other_arm() {
    let mut e = E::A(source()); // @source(variant-a)
    match e {
        E::A(_) => {}
        E::B(ref mut v) => *v = 0,
    }
    if let E::A(x) = e {
        sink(x); // @sink(variant-a)
    }
}
