// A write through `borrow_mut` of an `Rc<RefCell<_>>` that a container holds, taken out of the container by a shared iterator (`iter`, a loop over `&v`,
// `HashMap::values`): the iterator hands out a shared reference, but what it refers to is a cell, so the write reaches the object in the container.
// The other field of the object (`f`) is not tested here: below a Vec of `Rc<RefCell<_>>` the path of the write is cut at the depth limit, and the read
// of the other field then finds the value, with the note access_path_truncated.
use std::cell::RefCell;
use std::collections::HashMap;
use std::rc::Rc;

use crate::{sink, source};

pub struct Pair {
    pub f: i64,
    pub g: i64,
}

fn cell() -> Rc<RefCell<Pair>> {
    Rc::new(RefCell::new(Pair { f: 0, g: 0 }))
}

pub fn vec_iter() {
    let v = vec![cell()];
    for e in v.iter() {
        e.borrow_mut().g = source(); // @source(refcell-iter)
    }
    sink(v[0].borrow().g); // @sink(refcell-iter)
}

pub fn vec_for_ref() {
    let v = vec![cell()];
    for e in &v {
        e.borrow_mut().g = source(); // @source(refcell-for-ref)
    }
    sink(v[0].borrow().g); // @sink(refcell-for-ref)
}

pub fn vec_iter_other_vec() {
    let v = vec![cell()];
    let w = vec![cell()];
    for e in v.iter() {
        e.borrow_mut().g = source();
    }
    sink(w[0].borrow().g); // @sink(none)
}

pub fn map_values() {
    let mut m: HashMap<i64, RefCell<Pair>> = HashMap::new();
    m.insert(0, RefCell::new(Pair { f: 0, g: 0 }));
    for v in m.values() {
        v.borrow_mut().g = source(); // @source(refcell-values)
    }
    sink(m[&0].borrow().g); // @sink(refcell-values)
}

pub fn map_values_key() {
    let mut m: HashMap<i64, RefCell<Pair>> = HashMap::new();
    m.insert(source(), RefCell::new(Pair { f: 0, g: 0 }));
    for v in m.values() {
        v.borrow_mut().g = 1;
    }
    sink(m.values().next().unwrap().borrow().g); // @sink(none)
}
