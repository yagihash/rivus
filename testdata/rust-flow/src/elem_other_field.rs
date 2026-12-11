// A write to one field of an object that a container holds, through an element of the container: the other field of the
// same object must not get the value (the shape of the element is kept on the way
// through Index::index), and the field that was written is found.
use std::collections::HashMap;

use crate::{sink, source};

pub struct Pair {
    pub f: i64,
    pub g: i64,
}

fn pair() -> Pair {
    Pair { f: 0, g: 0 }
}

pub fn for_mut_ref_same_field() {
    let mut ps = vec![pair()];
    for p in &mut ps {
        p.g = source(); // @source(for-mut-ref-g)
    }
    sink(ps[0].g); // @sink(for-mut-ref-g)
}

pub fn for_mut_ref_other_field() {
    let mut ps = vec![pair()];
    for p in &mut ps {
        p.g = source();
    }
    sink(ps[0].f); // @sink(none)
}

pub fn iter_mut_same_field() {
    let mut ps = vec![pair()];
    for p in ps.iter_mut() {
        p.g = source(); // @source(iter-mut-g)
    }
    sink(ps[0].g); // @sink(iter-mut-g)
}

pub fn iter_mut_other_field() {
    let mut ps = vec![pair()];
    for p in ps.iter_mut() {
        p.g = source();
    }
    sink(ps[0].f); // @sink(none)
}

pub fn values_mut_same_field() {
    let mut m: HashMap<i64, Pair> = HashMap::new();
    m.insert(0, pair());
    for v in m.values_mut() {
        v.g = source(); // @source(values-mut-g)
    }
    sink(m[&0].g); // @sink(values-mut-g)
}

pub fn values_mut_other_field() {
    let mut m: HashMap<i64, Pair> = HashMap::new();
    m.insert(0, pair());
    for v in m.values_mut() {
        v.g = source();
    }
    sink(m[&0].f); // @sink(none)
}

pub fn index_write_same_field() {
    let mut ps = vec![pair()];
    ps[0].g = source(); // @source(index-write-g)
    sink(ps[0].g); // @sink(index-write-g)
}

pub fn index_write_other_field() {
    let mut ps = vec![pair()];
    ps[0].g = source();
    sink(ps[0].f); // @sink(none)
}

pub fn ref_mut_index_same_field() {
    let mut ps = vec![pair()];
    let p = &mut ps[0];
    p.g = source(); // @source(ref-mut-index-g)
    sink(ps[0].g); // @sink(ref-mut-index-g)
}

pub fn ref_mut_index_other_field() {
    let mut ps = vec![pair()];
    let p = &mut ps[0];
    p.g = source();
    sink(ps[0].f); // @sink(none)
}

pub fn first_mut_same_field() {
    let mut ps = vec![pair()];
    if let Some(p) = ps.first_mut() {
        p.g = source(); // @source(first-mut-g)
    }
    sink(ps[0].g); // @sink(first-mut-g)
}

pub fn first_mut_other_field() {
    let mut ps = vec![pair()];
    if let Some(p) = ps.first_mut() {
        p.g = source();
    }
    sink(ps[0].f); // @sink(none)
}
