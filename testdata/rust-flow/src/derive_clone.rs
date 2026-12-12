// `.clone()` of a type of the project is a call of its own impl (a derived one too: rustc writes its body), and the body says which field
// goes where. The model of `Clone::clone` (the whole of the receiver comes out) is for the types the code does not have.
use crate::{sink, source};

struct Part {
    v: i64,
}

impl Clone for Part {
    fn clone(&self) -> Part {
        Part { v: self.v.clone() }
    }
}

#[derive(Clone)]
struct Whole {
    a: Part,
    b: Part,
}

pub fn derive_clone_field_with_source() {
    let w = Whole { a: Part { v: source() }, b: Part { v: 20 } }; // @source(derive-clone)
    let c = w.clone();
    sink(c.a.v); // @sink(derive-clone)
}

pub fn derive_clone_other_field() {
    let w = Whole { a: Part { v: 10 }, b: Part { v: source() } };
    let c = w.clone();
    sink(c.a.v); // @sink(none)
}

struct Pair {
    a: i64,
    b: i64,
}

impl Clone for Pair {
    fn clone(&self) -> Pair {
        Pair { a: self.a, b: self.b }
    }
}

pub fn manual_clone_field_with_source() {
    let w = Pair { a: source(), b: 20 }; // @source(manual-clone)
    let c = w.clone();
    sink(c.a); // @sink(manual-clone)
}

pub fn manual_clone_other_field() {
    let w = Pair { a: 10, b: source() };
    let c = w.clone();
    sink(c.a); // @sink(none)
}

#[derive(Clone)]
struct Numbers {
    a: i64,
    b: i64,
}

pub fn derive_clone_of_numbers_other_field() {
    let w = Numbers { a: 10, b: source() };
    let c = w.clone();
    sink(c.a); // @sink(none)
}

// A `Deref` of the project's own keeps its model beside its body (ownimpl.go): the flow stays.
struct Cell2 {
    f: i64,
    g: i64,
}

struct Wrap(Cell2);

impl std::ops::Deref for Wrap {
    type Target = Cell2;
    fn deref(&self) -> &Cell2 {
        &self.0
    }
}

pub fn own_deref_keeps_the_flow() {
    let w = Wrap(Cell2 { f: source(), g: 20 }); // @source(own-deref)
    sink(w.f); // @sink(own-deref)
}
