// A function that a generic struct holds in a `Box<dyn Fn() -> T>` and that returns what the closure captured: the receiver of `(self.f)()`
// is the box, so the captured value must be read from the closure's environment, as it is when the struct is not generic.
use crate::{sink_str, source_str};

pub struct Stage<T> {
    f: Box<dyn Fn() -> T>,
}

impl<T> Stage<T> {
    pub fn run(&self) -> T {
        (self.f)()
    }
    pub fn new<F: Fn() -> T + 'static>(f: F) -> Self {
        Stage { f: Box::new(f) }
    }
}

pub struct Plain {
    f: Box<dyn Fn() -> String>,
}

impl Plain {
    pub fn run(&self) -> String {
        (self.f)()
    }
}

pub struct Through<T> {
    f: Box<dyn Fn(T, i64, i64) -> T>,
}

impl<T> Through<T> {
    pub fn run(&self, v: T) -> T {
        (self.f)(v, 0, 0)
    }
}

pub fn generic_captured() {
    let s = source_str(); // @source(bfg-captured)
    let c = Stage { f: Box::new(move || s.clone()) };
    sink_str(c.run()); // @sink(bfg-captured)
}

pub fn generic_new() {
    let s = source_str(); // @source(bfg-new)
    let c = Stage::new(move || s.clone());
    sink_str(c.run()); // @sink(bfg-new)
}

pub fn generic_clean() {
    let d = Stage::new(|| String::from("x"));
    sink_str(d.run()); // @sink(none)
}

pub fn plain_captured() {
    let s = source_str(); // @source(bfg-plain)
    let c = Plain { f: Box::new(move || s.clone()) };
    sink_str(c.run()); // @sink(bfg-plain)
}

pub fn generic_passthrough() {
    let c = Through { f: Box::new(|r, _a, _b| r) };
    sink_str(c.run(source_str())); // @source(bfg-through) @sink(bfg-through)
}

// The same with `FnMut` (the receiver of the call is a `&mut Box`) and `FnOnce` (a box by value).
pub struct MutStage<T> {
    f: Box<dyn FnMut() -> T>,
}

impl<T> MutStage<T> {
    pub fn run(&mut self) -> T {
        (self.f)()
    }
    pub fn new<F: FnMut() -> T + 'static>(f: F) -> Self {
        MutStage { f: Box::new(f) }
    }
}

pub struct OnceStage<T> {
    f: Box<dyn FnOnce() -> T>,
}

impl<T> OnceStage<T> {
    pub fn run(self) -> T {
        (self.f)()
    }
    pub fn new<F: FnOnce() -> T + 'static>(f: F) -> Self {
        OnceStage { f: Box::new(f) }
    }
}

pub fn mut_new() {
    let s = source_str(); // @source(bfg-mut-new)
    let mut c = MutStage::new(move || s.clone());
    sink_str(c.run()); // @sink(bfg-mut-new)
}

pub fn mut_changed() {
    let s = source_str(); // @source(bfg-mut-changed)
    let mut acc = s;
    let mut c = MutStage::new(move || {
        acc.push('x');
        acc.clone()
    });
    sink_str(c.run()); // @sink(bfg-mut-changed)
}

pub fn mut_clean() {
    let mut d = MutStage::new(|| String::from("x"));
    sink_str(d.run()); // @sink(none)
}

pub fn mut_other_box() {
    let s = source_str(); // @source(bfg-mut-other)
    let mut tagged = MutStage::new(move || s.clone());
    let mut d = MutStage::new(|| String::from("x"));
    sink_str(d.run()); // @sink(none)
    sink_str(tagged.run()); // @sink(bfg-mut-other)
}

pub fn once_new() {
    let s = source_str(); // @source(bfg-once-new)
    let c = OnceStage::new(move || s.clone());
    sink_str(c.run()); // @sink(bfg-once-new)
}

pub fn once_move() {
    let s = source_str(); // @source(bfg-once-move)
    let c = OnceStage::new(move || s);
    sink_str(c.run()); // @sink(bfg-once-move)
}

pub fn once_clean() {
    let d = OnceStage::new(|| String::from("x"));
    sink_str(d.run()); // @sink(none)
}
