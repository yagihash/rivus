// The coercion of `&P` to `&dyn Debug` (what `dbg!` does before it formats) and a formatting macro reach the `fmt` of the type's own impl, which
// the extractor writes as a call: the value of a field goes to the sink inside `fmt`. The impl is chosen by the trait and the head of the type, so
// the control of each case has the other trait, or the other impl, carry the sink.
use crate::{sink, source};
use std::fmt;

pub struct P {
    v: i64,
}

impl fmt::Debug for P {
    fn fmt(&self, _f: &mut fmt::Formatter<'_>) -> fmt::Result {
        sink(self.v); // @sink(dyn-ref)
        Ok(())
    }
}

pub fn dyn_ref() {
    let p = P { v: source() }; // @source(dyn-ref)
    let _d: &dyn fmt::Debug = &p;
}

pub struct Q {
    v: i64,
}

impl fmt::Debug for Q {
    fn fmt(&self, _f: &mut fmt::Formatter<'_>) -> fmt::Result {
        sink(self.v); // @sink(dyn-send)
        Ok(())
    }
}

// an auto trait next to `Debug` does not change which `fmt` is called
pub fn dyn_send() {
    let q = Q { v: source() }; // @source(dyn-send)
    let _d: &(dyn fmt::Debug + Send) = &q;
}

pub struct M {
    v: i64,
}

impl fmt::Debug for M {
    fn fmt(&self, _f: &mut fmt::Formatter<'_>) -> fmt::Result {
        sink(self.v); // @sink(dyn-mut)
        Ok(())
    }
}

// `&mut dyn Debug` formats through the same `fmt`
pub fn dyn_mut() {
    let mut m = M { v: source() }; // @source(dyn-mut)
    let _d: &mut dyn fmt::Debug = &mut m;
}

pub struct T1 {
    v: i64,
}

impl fmt::Debug for T1 {
    fn fmt(&self, _f: &mut fmt::Formatter<'_>) -> fmt::Result {
        sink(self.v); // @sink(none)
        Ok(())
    }
}

trait Tag {}
impl Tag for T1 {}

// the control: a trait object of a trait that is not a formatting trait calls no `fmt`
pub fn dyn_other_trait_clean() {
    let t = T1 { v: source() };
    let _d: &dyn Tag = &t;
}

pub struct B {
    v: i64,
}

impl fmt::Debug for B {
    fn fmt(&self, _f: &mut fmt::Formatter<'_>) -> fmt::Result {
        sink(self.v); // @sink(none)
        Ok(())
    }
}

impl fmt::Display for B {
    fn fmt(&self, _f: &mut fmt::Formatter<'_>) -> fmt::Result {
        Ok(())
    }
}

// the control: `&dyn Display` reaches the impl of Display, not the one of Debug that has the sink
pub fn dyn_display_clean() {
    let b = B { v: source() };
    let _d: &dyn fmt::Display = &b;
}

pub struct G<T> {
    v: T,
}

impl fmt::Debug for G<i64> {
    fn fmt(&self, _f: &mut fmt::Formatter<'_>) -> fmt::Result {
        sink(self.v); // @sink(fmt-table)
        Ok(())
    }
}

// the impl is found by the trait and the head of the type (`G`, whatever its arguments)
pub fn fmt_table_generic() {
    let g = G { v: source() }; // @source(fmt-table)
    let _s = format!("{:?}", g);
}

pub struct H {
    v: i64,
}

impl fmt::Debug for H {
    fn fmt(&self, _f: &mut fmt::Formatter<'_>) -> fmt::Result {
        Ok(())
    }
}

impl fmt::Display for H {
    fn fmt(&self, _f: &mut fmt::Formatter<'_>) -> fmt::Result {
        sink(self.v); // @sink(none)
        Ok(())
    }
}

// the control: `{:?}` is Debug, whose impl has no sink, though the type has a Display that does
pub fn fmt_table_trait_clean() {
    let h = H { v: source() };
    let _s = format!("{:?}", h);
}
