// A function that a list in a field holds (`Vec<Box<dyn FnMut(..)>>`) is called by a loop over the list, or by an index: the
// closures that were pushed to the list of that field are the callees.
use crate::{sink, source};

pub struct Bus {
    fs: Vec<Box<dyn FnMut(i64)>>,
}

impl Bus {
    fn new() -> Bus {
        Bus { fs: Vec::new() }
    }

    fn on(&mut self, f: Box<dyn FnMut(i64)>) {
        self.fs.push(f);
    }

    fn emit(&mut self, x: i64) {
        for f in self.fs.iter_mut() {
            f(x);
        }
    }
}

pub fn loop_iter_mut() {
    let x = source(); // @source(fvec-loop)
    let mut b = Bus::new();
    b.on(Box::new(|v| sink(v))); // @sink(fvec-loop)
    b.emit(x);
}

pub struct Quiet {
    fs: Vec<Box<dyn FnMut(i64)>>,
}

impl Quiet {
    fn emit(&mut self, x: i64) {
        for f in self.fs.iter_mut() {
            f(x);
        }
    }
}

// the control of `loop_iter_mut`: this list holds a closure that does nothing, and the sink of the other list's closure
// (the one that a loop over a list of a type of this name would reach if every closure of the type were a callee) stays quiet
pub fn loop_nothing_clean() {
    let x = source();
    let mut q = Quiet { fs: Vec::new() };
    q.fs.push(Box::new(|_v| {}));
    q.emit(x);
}

// an element that is indexed
pub struct Table {
    fs: Vec<Box<dyn Fn(i64) -> i64>>,
}

impl Table {
    fn run(&self, x: i64) -> i64 {
        (self.fs[0])(x)
    }
}

pub fn index_first() {
    let x = source(); // @source(fvec-index)
    let t = Table { fs: Vec::new() };
    let mut t = t;
    t.fs.push(Box::new(|v| v + 1));
    sink(t.run(x)); // @sink(fvec-index)
}

pub struct TableDrop {
    fs: Vec<Box<dyn Fn(i64) -> i64>>,
}

impl TableDrop {
    fn run(&self, x: i64) -> i64 {
        (self.fs[0])(x)
    }
}

pub fn index_first_clean() {
    let x = source();
    let mut t = TableDrop { fs: Vec::new() };
    t.fs.push(Box::new(|_v| 0));
    sink(t.run(x)); // @sink(none)
}
