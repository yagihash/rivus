// A write to a field of an object that a container holds, through an element of the container (`for p in ps.iter_mut()`): the
// object is the one in the container, so the field is read from the holder.
use crate::{sink, source};

#[derive(Clone)]
pub struct Slot {
    pub f: i64,
}

pub fn iter_mut_field() {
    let mut ps = vec![Slot { f: 0 }];
    for p in ps.iter_mut() {
        p.f = source(); // @source(iter-mut-field)
    }
    sink(ps[0].f); // @sink(iter-mut-field)
}

fn fill(ps: &mut Vec<Slot>, m: i64) {
    for p in ps.iter_mut() {
        p.f = m;
    }
}

pub fn iter_mut_in_callee() {
    let mut ps = vec![Slot { f: 0 }];
    fill(&mut ps, source()); // @source(iter-mut-callee)
    sink(ps[0].f); // @sink(iter-mut-callee)
}

// the container holds a reference to the object: the write is to the object it refers to. KNOWN MISS (with a trace: pointer_alias): a write
// through a `&mut` that a Vec holds, taken out by `for r in rs`, is not seen at `a`
pub fn held_reference() {
    let mut a = Slot { f: 0 };
    {
        let rs = vec![&mut a];
        for r in rs {
            r.f = source(); // @source(held-ref) @miss(pointer_alias)
        }
    }
    sink(a.f); // @sink(held-ref)
}

// the control: the write is to another container's element
pub fn iter_mut_other_clean() {
    let mut ps = vec![Slot { f: 0 }];
    let qs = vec![Slot { f: 0 }];
    for p in ps.iter_mut() {
        p.f = source();
    }
    sink(qs[0].f); // @sink(none)
}

// the control: the write is to another object than the one the reference holds
pub fn held_reference_other_clean() {
    let mut a = Slot { f: 0 };
    let b = Slot { f: 0 };
    {
        let rs = vec![&mut a];
        for r in rs {
            r.f = source();
        }
    }
    sink(b.f); // @sink(none)
}

pub fn iter_mut_for_each() {
    let mut ps = vec![Slot { f: 0 }];
    ps.iter_mut().for_each(|p| p.f = source()); // @source(iter-mut-for-each)
    sink(ps[0].f); // @sink(iter-mut-for-each)
}

pub fn for_in_mut_ref() {
    let mut ps = vec![Slot { f: 0 }];
    for p in &mut ps {
        p.f = source(); // @source(for-in-mut-ref)
    }
    sink(ps[0].f); // @sink(for-in-mut-ref)
}

// the control: `cloned()` copies the elements, so the write does not reach the vector
pub fn cloned_copy_clean() {
    let ps = vec![Slot { f: 0 }];
    for mut p in ps.iter().cloned() {
        p.f = source();
    }
    sink(ps[0].f); // @sink(none)
}
