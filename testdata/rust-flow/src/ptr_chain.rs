// A chain of fields of values that ends at a pointer (`s.repo.db.v`): the write and the read walk the same cell, not a copy each.
use crate::{sink, source};

pub struct Db {
    pub v: i64,
    pub w: i64,
}

pub struct Repo {
    pub db: Box<Db>,
    pub n: i64,
}

pub struct St {
    pub repo: Repo,
}

pub fn box_second_level() {
    let mut s = St { repo: Repo { db: Box::new(Db { v: 0, w: 0 }), n: 0 } };
    s.repo.db.v = source(); // @source(ptr-chain-v)
    sink(s.repo.db.v); // @sink(ptr-chain-v)
}

// The Box holds the fields of its target as one: the other field of the target is reported (imprecision that the Box already has at the first level).
pub fn box_second_level_other_field() {
    let mut s = St { repo: Repo { db: Box::new(Db { v: 0, w: 0 }), n: 0 } };
    s.repo.db.v = source();
    sink(s.repo.db.w); // @sink(none) @fp
}

pub fn other_field_of_the_chain() {
    let mut s = St { repo: Repo { db: Box::new(Db { v: 0, w: 0 }), n: 0 } };
    s.repo.db.v = source();
    sink(s.repo.n); // @sink(none)
}
