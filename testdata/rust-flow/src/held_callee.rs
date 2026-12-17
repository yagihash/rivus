// A `&mut Vec<_>` that a function is given and walks with `iter_mut`: the elements hold a `&mut` to a variable of the caller, a write through
// the field of an element is a write to that variable, as it is when the caller writes through `v[0]` (held_box.rs) or walks the Vec itself.
use crate::{sink, source};

struct Db {
    n: i64,
    other: i64,
}

struct StoreD<'a> {
    d: &'a mut Db,
}

impl StoreD<'_> {
    fn putn(&mut self, v: i64) {
        self.d.n = v;
    }
}

trait Put {
    fn putn(&mut self, v: i64);
}

impl Put for StoreD<'_> {
    fn putn(&mut self, v: i64) {
        self.d.n = v;
    }
}

fn fan_for(rs: &mut Vec<StoreD>, v: i64) {
    for x in rs.iter_mut() {
        x.putn(v);
    }
}

fn fan_each(rs: &mut Vec<StoreD>, v: i64) {
    rs.iter_mut().for_each(|x| x.putn(v));
}

fn fan_idx(rs: &mut Vec<StoreD>, v: i64) {
    rs[0].putn(v);
}

fn fan_box(rs: &mut Vec<Box<StoreD>>, v: i64) {
    for x in rs.iter_mut() {
        x.putn(v);
    }
}

fn fan_dyn(rs: &mut Vec<Box<dyn Put + '_>>, v: i64) {
    for x in rs.iter_mut() {
        x.putn(v);
    }
}

fn fan_dyn_each(rs: &mut Vec<Box<dyn Put + '_>>, v: i64) {
    rs.iter_mut().for_each(|x| x.putn(v));
}

pub fn callee_for() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v = vec![StoreD { d: &mut db }];
        fan_for(&mut v, source()); // @source(held-callee-for)
    }
    sink(db.n); // @sink(held-callee-for)
}

pub fn callee_for_each() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v = vec![StoreD { d: &mut db }];
        fan_each(&mut v, source()); // @source(held-callee-each)
    }
    sink(db.n); // @sink(held-callee-each)
}

pub fn callee_idx() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v = vec![StoreD { d: &mut db }];
        fan_idx(&mut v, source()); // @source(held-callee-idx)
    }
    sink(db.n); // @sink(held-callee-idx)
}

pub fn callee_box() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v = vec![Box::new(StoreD { d: &mut db })];
        fan_box(&mut v, source()); // @source(held-callee-box)
    }
    sink(db.n); // @sink(held-callee-box)
}

pub fn callee_dyn() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v: Vec<Box<dyn Put>> = vec![Box::new(StoreD { d: &mut db })];
        fan_dyn(&mut v, source()); // @source(held-callee-dyn)
    }
    sink(db.n); // @sink(held-callee-dyn)
}

pub fn callee_dyn_each() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v: Vec<Box<dyn Put>> = vec![Box::new(StoreD { d: &mut db })];
        fan_dyn_each(&mut v, source()); // @source(held-callee-dyn-each)
    }
    sink(db.n); // @sink(held-callee-dyn-each)
}

// the controls: the element holds a reference to another variable than the one that is read, or the field that is read is not the one written
pub fn callee_other_var_clean() {
    let db = Db { n: 0, other: 0 };
    let mut w = Db { n: 0, other: 0 };
    {
        let mut v = vec![StoreD { d: &mut w }];
        fan_for(&mut v, source());
    }
    sink(db.n); // @sink(none)
}

pub fn callee_other_field_clean() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v = vec![StoreD { d: &mut db }];
        fan_for(&mut v, source());
    }
    sink(db.other); // @sink(none)
}

pub fn callee_dyn_other_var_clean() {
    let db = Db { n: 0, other: 0 };
    let mut w = Db { n: 0, other: 0 };
    {
        let mut v: Vec<Box<dyn Put>> = vec![Box::new(StoreD { d: &mut w })];
        fan_dyn(&mut v, source());
    }
    sink(db.n); // @sink(none)
}

pub fn callee_dyn_other_field_clean() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v: Vec<Box<dyn Put>> = vec![Box::new(StoreD { d: &mut db })];
        fan_dyn(&mut v, source());
    }
    sink(db.other); // @sink(none)
}
