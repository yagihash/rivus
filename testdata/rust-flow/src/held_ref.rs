// A `&mut` that a container (Vec, array, Box) holds and that is taken out again to write through: the write is to the variable the
// reference was taken from. KNOWN MISS (with a trace: pointer_alias): the pointee of an element of a container is not followed
// through the library's calls (into_iter, next, index_mut, pop, push), so the write is not seen at the variable.
use crate::elem_field::Slot;
use crate::{sink, source};

pub fn index() {
    let mut a = Slot { f: 0 };
    {
        let mut rs = vec![&mut a];
        rs[0].f = source(); // @source(held-ref-index) @miss(pointer_alias)
    }
    sink(a.f); // @sink(held-ref-index)
}

pub fn pop() {
    let mut a = Slot { f: 0 };
    {
        let mut rs = vec![&mut a];
        let r = rs.pop().unwrap();
        r.f = source(); // @source(held-ref-pop) @miss(pointer_alias)
    }
    sink(a.f); // @sink(held-ref-pop)
}

pub fn into_iter() {
    let mut a = Slot { f: 0 };
    {
        let rs = vec![&mut a];
        for r in rs.into_iter() {
            r.f = source(); // @source(held-ref-into-iter) @miss(pointer_alias)
        }
    }
    sink(a.f); // @sink(held-ref-into-iter)
}

pub fn iter_mut() {
    let mut a = Slot { f: 0 };
    {
        let mut rs = vec![&mut a];
        for r in rs.iter_mut() {
            r.f = source(); // @source(held-ref-iter-mut) @miss(pointer_alias)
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
            r.f = source(); // @source(held-ref-push) @miss(pointer_alias)
        }
    }
    sink(a.f); // @sink(held-ref-push)
}

pub fn array_for() {
    let mut a = Slot { f: 0 };
    {
        let rs = [&mut a];
        for r in rs {
            r.f = source(); // @source(held-ref-array) @miss(pointer_alias)
        }
    }
    sink(a.f); // @sink(held-ref-array)
}

pub fn boxed() {
    let mut a = Slot { f: 0 };
    {
        let r = &mut a;
        let b = Box::new(r);
        b.f = source(); // @source(held-ref-box) @miss(pointer_alias)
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
