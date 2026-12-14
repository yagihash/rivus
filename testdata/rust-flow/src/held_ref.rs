// A `&mut` that a container (Vec, array, Box) holds and that is taken out again to write through: the write is to the variable the
// reference was taken from (the pointee of an element is followed through the library's calls: into_iter, next, index_mut, pop, push).
use crate::elem_field::Slot;
use crate::{sink, source};

pub fn index() {
    let mut a = Slot { f: 0 };
    {
        let mut rs = vec![&mut a];
        rs[0].f = source(); // @source(held-ref-index)
    }
    sink(a.f); // @sink(held-ref-index)
}

pub fn pop() {
    let mut a = Slot { f: 0 };
    {
        let mut rs = vec![&mut a];
        let r = rs.pop().unwrap();
        r.f = source(); // @source(held-ref-pop)
    }
    sink(a.f); // @sink(held-ref-pop)
}

pub fn into_iter() {
    let mut a = Slot { f: 0 };
    {
        let rs = vec![&mut a];
        for r in rs.into_iter() {
            r.f = source(); // @source(held-ref-into-iter)
        }
    }
    sink(a.f); // @sink(held-ref-into-iter)
}

pub fn iter_mut() {
    let mut a = Slot { f: 0 };
    {
        let mut rs = vec![&mut a];
        for r in rs.iter_mut() {
            r.f = source(); // @source(held-ref-iter-mut)
        }
    }
    sink(a.f); // @sink(held-ref-iter-mut)
}

pub fn push() {
    let mut a = Slot { f: 0 };
    {
        let mut rs = Vec::new();
        rs.push(&mut a);
        for r in rs {
            r.f = source(); // @source(held-ref-push)
        }
    }
    sink(a.f); // @sink(held-ref-push)
}

pub fn array_for() {
    let mut a = Slot { f: 0 };
    {
        let rs = [&mut a];
        for r in rs {
            r.f = source(); // @source(held-ref-array)
        }
    }
    sink(a.f); // @sink(held-ref-array)
}

pub fn boxed() {
    let mut a = Slot { f: 0 };
    {
        let r = &mut a;
        let b = Box::new(r);
        b.f = source(); // @source(held-ref-box)
    }
    sink(a.f); // @sink(held-ref-box)
}

// the controls: the reference the container holds is to another variable than the one that is read
pub fn index_other_clean() {
    let a = Slot { f: 0 };
    let mut b = Slot { f: 0 };
    {
        let mut rs = vec![&mut b];
        rs[0].f = source();
    }
    sink(a.f); // @sink(none)
}

pub fn into_iter_other_clean() {
    let a = Slot { f: 0 };
    let mut b = Slot { f: 0 };
    {
        let rs = vec![&mut b];
        for r in rs.into_iter() {
            r.f = source();
        }
    }
    sink(a.f); // @sink(none)
}

// a write of the whole value through the reference (`*r = ..`, not a write to a field of it)
pub fn store_index() {
    let mut a = 0;
    {
        let mut rs = vec![&mut a];
        *rs[0] = source(); // @source(held-ref-store-index)
    }
    sink(a); // @sink(held-ref-store-index)
}

pub fn store_for() {
    let mut a = 0;
    {
        let rs = vec![&mut a];
        for r in rs {
            *r = source(); // @source(held-ref-store-for)
        }
    }
    sink(a); // @sink(held-ref-store-for)
}

pub fn store_other_clean() {
    let a = 0;
    let mut b = 0;
    {
        let mut rs = vec![&mut b];
        *rs[0] = source();
    }
    sink(a); // @sink(none)
}

// a struct that holds a container of references in one field: the pointers do not spread to its other field
struct Holder<'a> {
    refs: Vec<&'a mut Slot>,
    own: Slot,
}

pub fn two_fields() {
    let mut a = Slot { f: 0 };
    {
        let mut h = Holder { refs: vec![&mut a], own: Slot { f: 0 } };
        h.refs[0].f = source(); // @source(held-ref-two-fields)
    }
    sink(a.f); // @sink(held-ref-two-fields)
}

pub fn two_fields_other_clean() {
    let mut a = Slot { f: 0 };
    let mut h = Holder { refs: vec![&mut a], own: Slot { f: 0 } };
    h.refs[0].f = source();
    sink(h.own.f); // @sink(none)
}
