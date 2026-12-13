// A type of the project that implements Deref hands back what its deref returns, not the whole of what it holds: a
// write to one field of the target must not be read back from the other field.
use std::ops::{Deref, DerefMut};

use crate::{sink, source};

pub struct Pair {
    pub f: i64,
    pub g: i64,
}

pub struct Wrap(Pair);

impl Deref for Wrap {
    type Target = Pair;
    fn deref(&self) -> &Pair {
        &self.0
    }
}

impl DerefMut for Wrap {
    fn deref_mut(&mut self) -> &mut Pair {
        &mut self.0
    }
}

pub fn read_same_field() {
    let w = Wrap(Pair { f: 0, g: source() }); // @source(deref-read-g)
    sink(w.g); // @sink(deref-read-g)
}

pub fn read_other_field() {
    let w = Wrap(Pair { f: 0, g: source() });
    sink(w.f); // @sink(none)
}

pub fn write_same_field() {
    let mut w = Wrap(Pair { f: 0, g: 0 });
    w.g = source(); // @source(deref-write-g)
    sink(w.g); // @sink(deref-write-g)
}

pub fn write_other_field() {
    let mut w = Wrap(Pair { f: 0, g: 0 });
    w.g = source();
    sink(w.f); // @sink(none)
}

impl Wrap {
    fn get(&self) -> &Pair {
        &self.0
    }
}

pub fn method_other_field() {
    let w = Wrap(Pair { f: 0, g: source() });
    sink(w.get().f); // @sink(none)
}

pub fn explicit_deref_other_field() {
    let w = Wrap(Pair { f: 0, g: source() });
    sink(Deref::deref(&w).f); // @sink(none)
}

pub fn star_other_field() {
    let w = Wrap(Pair { f: 0, g: source() });
    sink((*w).f); // @sink(none)
}

pub struct Named {
    p: Pair,
}

impl Named {
    fn get(&self) -> &Pair {
        &self.p
    }
    fn get_val(&self) -> i64 {
        self.p.f
    }
}

pub fn named_other_field() {
    let w = Named { p: Pair { f: 0, g: source() } };
    sink(w.get().f); // @sink(none)
}
pub fn named_val_other_field() {
    let w = Named { p: Pair { f: 0, g: source() } };
    sink(w.get_val()); // @sink(none)
}
pub fn pair_direct() {
    let p = Pair { f: 0, g: source() };
    sink(p.f); // @sink(none)
}

pub fn method_same_field() {
    let w = Wrap(Pair { f: 0, g: source() }); // @source(method-g)
    sink(w.get().g); // @sink(method-g)
}

fn set_g(w: &mut Wrap) {
    w.g = source(); // @source(set-g)
}

pub fn write_in_callee() {
    let mut w = Wrap(Pair { f: 0, g: 0 });
    set_g(&mut w);
    sink(w.g); // @sink(set-g)
}

pub fn write_in_callee_other_field() {
    let mut w = Wrap(Pair { f: 0, g: 0 });
    set_g(&mut w);
    sink(w.f); // @sink(none)
}

pub struct Guard(Pair);

impl Deref for Guard {
    type Target = Pair;
    fn deref(&self) -> &Pair {
        &self.0
    }
}

impl DerefMut for Guard {
    fn deref_mut(&mut self) -> &mut Pair {
        &mut self.0
    }
}

impl Drop for Guard {
    fn drop(&mut self) {
        sink(self.g); // @sink(drop-g)
    }
}

fn set_guard(w: &mut Guard) {
    w.g = source(); // @source(drop-g)
}

pub fn write_then_drop() {
    let mut w = Guard(Pair { f: 0, g: 0 });
    set_guard(&mut w);
}

pub struct Stats {
    pub total: i64,
    pub last: String,
    pub others: Vec<String>,
}

pub struct Sess {
    stats: Stats,
}

impl Deref for Sess {
    type Target = Stats;
    fn deref(&self) -> &Stats {
        &self.stats
    }
}

impl DerefMut for Sess {
    fn deref_mut(&mut self) -> &mut Stats {
        &mut self.stats
    }
}

fn click(s: &mut Sess) {
    s.total += source(); // @source(compound-total)
}

pub fn compound_through_deref_mut() {
    let mut s = Sess { stats: Stats { total: 0, last: String::new(), others: Vec::new() } };
    click(&mut s);
    sink(s.total); // @sink(compound-total)
}

fn keep(s: &mut Sess) {
    s.last = crate::source_str(); // @source(last-text)
}

pub fn string_through_deref_mut() {
    let mut s = Sess { stats: Stats { total: 0, last: String::new(), others: Vec::new() } };
    keep(&mut s);
    crate::sink_str(s.last.clone()); // @sink(last-text)
}

fn push(s: &mut Sess) {
    s.others.push(crate::source_str()); // @source(push-text)
}

pub fn push_through_deref_mut() {
    let mut s = Sess { stats: Stats { total: 0, last: String::new(), others: Vec::new() } };
    push(&mut s);
    crate::sink_str(s.others[0].clone()); // @sink(push-text)
}

pub struct Fin {
    stats: Stats,
}

impl Deref for Fin {
    type Target = Stats;
    fn deref(&self) -> &Stats {
        &self.stats
    }
}

impl DerefMut for Fin {
    fn deref_mut(&mut self) -> &mut Stats {
        &mut self.stats
    }
}

impl Drop for Fin {
    fn drop(&mut self) {
        let line = format!("{} {}", self.total, self.last);
        crate::sink_str(line); // @sink(fin-total)
    }
}

fn bump(s: &mut Fin) {
    s.total += source(); // @source(fin-total)
}

pub fn format_in_drop() {
    let mut s = Fin { stats: Stats { total: 0, last: String::new(), others: Vec::new() } };
    bump(&mut s);
}
