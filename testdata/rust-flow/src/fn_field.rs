// A function that a struct holds in a field (`Box<dyn FnMut(..)>`) is called with `(self.f)(x)`: the closures that were put in
// the field (the type of the struct, the name of the field) are the callees, and what the call returns is what they return.
// A function whose name ends in `_clean` is the control: the value goes to a closure that is kept in another field or in a
// struct of another type, which the call does not reach. Each case has a struct of its own: the closures that every
// construction of a struct puts in a field are the callees of the calls of that field, whichever object holds them.
use crate::{sink, source};

// two fields of a struct: one keeps the value, the other drops it
pub struct Pair {
    keep: Box<dyn FnMut(i64) -> i64>,
    drop: Box<dyn FnMut(i64) -> i64>,
}

impl Pair {
    fn new() -> Pair {
        Pair { keep: Box::new(|v| v), drop: Box::new(|_v| 0) }
    }
}

pub fn field_keep() {
    let x = source(); // @source(ff-keep)
    let mut p = Pair::new();
    sink((p.keep)(x)); // @sink(ff-keep)
}

pub fn field_drop_clean() {
    let x = source();
    let mut p = Pair::new();
    sink((p.drop)(x)); // @sink(none)
}

// two structs that have a field of the same name
pub struct Keeper {
    f: Box<dyn FnMut(i64) -> i64>,
}

pub struct Dropper {
    f: Box<dyn FnMut(i64) -> i64>,
}

impl Keeper {
    fn call(&mut self, x: i64) -> i64 {
        (self.f)(x)
    }
}

impl Dropper {
    fn call(&mut self, x: i64) -> i64 {
        (self.f)(x)
    }
}

pub fn type_keeper() {
    let x = source(); // @source(ff-type)
    let mut k = Keeper { f: Box::new(|v| v) };
    sink(k.call(x)); // @sink(ff-type)
}

pub fn type_dropper_clean() {
    let x = source();
    let mut d = Dropper { f: Box::new(|_v| 0) };
    sink(d.call(x)); // @sink(none)
}

// the closure that is called is the one that the field was given by an assignment
pub struct Assigned {
    f: Box<dyn FnMut(i64)>,
}

impl Assigned {
    fn fire(&mut self, x: i64) {
        (self.f)(x);
    }
}

pub fn assigned_field() {
    let x = source(); // @source(ff-assign)
    let mut c = Assigned { f: Box::new(|_v| {}) };
    c.f = Box::new(|v| sink(v)); // @sink(ff-assign)
    c.fire(x);
}

// the closure is a parameter of a constructor, and of a method that puts it in the field
pub struct ViaNew {
    f: Box<dyn FnMut(i64)>,
}

impl ViaNew {
    fn new(f: Box<dyn FnMut(i64)>) -> ViaNew {
        ViaNew { f }
    }

    fn fire(&mut self, x: i64) {
        (self.f)(x);
    }
}

pub fn constructor_argument() {
    let x = source(); // @source(ff-new)
    let mut c = ViaNew::new(Box::new(|v| sink(v))); // @sink(ff-new)
    c.fire(x);
}

pub struct ViaSet {
    f: Box<dyn FnMut(i64)>,
}

impl ViaSet {
    fn set(&mut self, f: Box<dyn FnMut(i64)>) {
        self.f = f;
    }

    fn fire(&mut self, x: i64) {
        (self.f)(x);
    }
}

pub fn method_argument() {
    let x = source(); // @source(ff-set)
    let mut c = ViaSet { f: Box::new(|_v| {}) };
    c.set(Box::new(|v| sink(v))); // @sink(ff-set)
    c.fire(x);
}

// the closure returns a value that it captured
pub struct Captured {
    f: Box<dyn FnMut(i64) -> i64>,
}

pub fn captured_read() {
    let y = source(); // @source(ff-capture)
    let mut s = Captured { f: Box::new(move |v| v + y) };
    sink((s.f)(1)); // @sink(ff-capture)
}
