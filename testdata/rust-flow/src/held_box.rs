// A struct that holds a `&mut` in a field and is put in a `Box` that a Vec holds: a write through the field of an element is a write to the
// variable the reference was taken from, as it is when the struct is put in the Vec without the box (held_ref.rs) or boxed alone
// (box_mut_field.rs).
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

pub fn vec_push_box() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v: Vec<Box<StoreD>> = Vec::new();
        v.push(Box::new(StoreD { d: &mut db }));
        v[0].putn(source()); // @source(held-box-push)
    }
    sink(db.n); // @sink(held-box-push)
}

pub fn vec_macro_box() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v = vec![Box::new(StoreD { d: &mut db })];
        v[0].putn(source()); // @source(held-box-macro)
    }
    sink(db.n); // @sink(held-box-macro)
}

pub fn vec_dyn_box() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v: Vec<Box<dyn Put>> = vec![Box::new(StoreD { d: &mut db })];
        v[0].putn(source()); // @source(held-box-dyn)
    }
    sink(db.n); // @sink(held-box-dyn)
}

pub fn vec_box_iter_mut() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v: Vec<Box<dyn Put>> = vec![Box::new(StoreD { d: &mut db })];
        for s in v.iter_mut() {
            s.putn(source()); // @source(held-box-iter-mut)
        }
    }
    sink(db.n); // @sink(held-box-iter-mut)
}

// the controls: the box holds a reference to another variable than the one that is read, or the field that is read is not the one written
pub fn vec_box_other_var_clean() {
    let db = Db { n: 0, other: 0 };
    let mut w = Db { n: 0, other: 0 };
    {
        let mut v = vec![Box::new(StoreD { d: &mut w })];
        v[0].putn(source());
    }
    sink(db.n); // @sink(none)
}

pub fn vec_box_other_field_clean() {
    let mut db = Db { n: 0, other: 0 };
    {
        let mut v = vec![Box::new(StoreD { d: &mut db })];
        v[0].putn(source());
    }
    sink(db.other); // @sink(none)
}

pub fn vec_dyn_box_other_var_clean() {
    let db = Db { n: 0, other: 0 };
    let mut w = Db { n: 0, other: 0 };
    {
        let mut v: Vec<Box<dyn Put>> = Vec::new();
        v.push(Box::new(StoreD { d: &mut w }));
        v[0].putn(source());
    }
    sink(db.n); // @sink(none)
}
