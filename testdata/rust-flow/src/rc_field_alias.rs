// A clone of an `Rc<RefCell<_>>` that a struct holds in a field is the same cell as the original: a write through the original handle is read through
// the field (`self.tx.borrow()`), as the write through the field is read through the original.
use std::cell::RefCell;
use std::rc::Rc;

use crate::{sink, source};

pub struct Tx {
    pub n: i64,
    pub m: i64,
}

pub struct Uow {
    tx: Rc<RefCell<Tx>>,
}

impl Uow {
    fn go(&self) {
        sink(self.tx.borrow().n); // @sink(rc-field-orig)
    }
    fn go_other(&self) {
        sink(self.tx.borrow().m); // @sink(none)
    }
}

fn new_tx() -> Rc<RefCell<Tx>> {
    Rc::new(RefCell::new(Tx { n: 0, m: 0 }))
}

pub fn orig_writes_field_reads() {
    let tx = new_tx();
    let u = Uow { tx: tx.clone() };
    tx.borrow_mut().n = source(); // @source(rc-field-orig)
    u.go();
}

pub fn orig_writes_other_field() {
    let tx = new_tx();
    let u = Uow { tx: tx.clone() };
    tx.borrow_mut().n = source();
    u.go_other();
}

pub fn orig_writes_rc_clone_fn() {
    let tx = new_tx();
    let u = Uow { tx: Rc::clone(&tx) };
    tx.borrow_mut().n = source(); // @source(rc-field-fn)
    sink(u.tx.borrow().n); // @sink(rc-field-fn)
}

pub fn written_before_field() {
    let tx = new_tx();
    tx.borrow_mut().n = source(); // @source(rc-field-before)
    let u = Uow { tx: tx.clone() };
    u.go_before();
}

impl Uow {
    fn go_before(&self) {
        sink(self.tx.borrow().n); // @sink(rc-field-before)
    }
}

pub struct Guard {
    tx: Rc<RefCell<Tx>>,
}

impl Drop for Guard {
    fn drop(&mut self) {
        sink(self.tx.borrow().n); // @sink(rc-field-drop)
    }
}

pub fn drop_reads() {
    let tx = new_tx();
    tx.borrow_mut().n = source(); // @source(rc-field-drop)
    let _g = Guard { tx: tx.clone() };
}

pub fn field_writes_orig_reads() {
    let tx = new_tx();
    let u = Uow { tx: tx.clone() };
    u.tx.borrow_mut().n = source(); // @source(rc-field-rev)
    sink(tx.borrow().n); // @sink(rc-field-rev)
}

pub fn other_rc_not_aliased() {
    let tx = new_tx();
    let other = new_tx();
    let u = Uow { tx: other.clone() };
    tx.borrow_mut().n = source();
    u.go_other_cell();
}

impl Uow {
    fn go_other_cell(&self) {
        sink(self.tx.borrow().n); // @sink(none)
    }
}

pub fn rc_fn_orig_writes() {
    let tx = new_tx();
    let u = Uow { tx: Rc::clone(&tx) };
    tx.borrow_mut().n = source(); // @source(rc-field-fn-method)
    u.go_fn();
}

impl Uow {
    fn go_fn(&self) {
        sink(self.tx.borrow().n); // @sink(rc-field-fn-method)
    }
}

pub fn rc_local_clone() {
    let tx = new_tx();
    let t2 = tx.clone();
    tx.borrow_mut().n = source(); // @source(rc-field-local)
    sink(t2.borrow().n); // @sink(rc-field-local)
}

pub fn rc_move_in() {
    let tx = new_tx();
    let u = Uow { tx };
    u.tx.borrow_mut().n = source(); // @source(rc-field-move)
    u.go_moved();
}

impl Uow {
    fn go_moved(&self) {
        sink(self.tx.borrow().n); // @sink(rc-field-move)
    }
}

pub fn rc_local_then_field() {
    let tx = new_tx();
    let t2 = tx.clone();
    let u = Uow { tx: t2 };
    tx.borrow_mut().n = source(); // @source(rc-field-lf)
    sink(u.tx.borrow().n); // @sink(rc-field-lf)
}

pub fn rc_same_fn_before() {
    let tx = new_tx();
    tx.borrow_mut().n = source(); // @source(rc-field-sfb)
    let u = Uow { tx: tx.clone() };
    sink(u.tx.borrow().n); // @sink(rc-field-sfb)
}

// Two clones of one Rc that a function made and returned in a struct: the cell of `repo.tx` and the cell of `w.tx` are siblings, and
// the caller learns that from the summary of `open_world` (AliasOut), not from a clone it made itself.
pub struct Repo {
    tx: Rc<RefCell<Tx>>,
}

impl Repo {
    fn new(tx: &Rc<RefCell<Tx>>) -> Repo {
        Repo { tx: tx.clone() }
    }
    fn put(&mut self) {
        self.tx.borrow_mut().n = source(); // @source(rc-sibling-ret)
    }
    fn put_other(&mut self) {
        self.tx.borrow_mut().n = source();
    }
    fn put_n(&mut self) {
        self.tx.borrow_mut().n = source(); // @source(rc-sibling-body)
    }
}

pub struct World {
    tx: Rc<RefCell<Tx>>,
    repo: Repo,
}

fn open_world() -> World {
    let tx = new_tx();
    let repo = Repo::new(&tx);
    World { tx, repo }
}

fn open_world_split() -> (World, Rc<RefCell<Tx>>) {
    let tx = new_tx();
    let repo = Repo::new(&tx);
    let other = new_tx();
    (World { tx: other.clone(), repo }, other)
}

pub struct Unit {
    tx: Rc<RefCell<Tx>>,
}

impl Unit {
    fn new(tx: &Rc<RefCell<Tx>>) -> Unit {
        Unit { tx: tx.clone() }
    }
}

impl Drop for Unit {
    fn drop(&mut self) {
        sink(self.tx.borrow().n); // @sink(rc-sibling-ret)
    }
}

pub fn sibling_in_returned_struct() {
    let mut w = open_world();
    let _u = Unit::new(&w.tx);
    w.repo.put();
}

pub struct UnitM {
    tx: Rc<RefCell<Tx>>,
}

impl UnitM {
    fn new(tx: &Rc<RefCell<Tx>>) -> UnitM {
        UnitM { tx: tx.clone() }
    }
}

impl Drop for UnitM {
    fn drop(&mut self) {
        sink(self.tx.borrow().m); // @sink(none)
    }
}

pub fn sibling_returned_other_field() {
    let mut w = open_world();
    let _u = UnitM::new(&w.tx);
    w.repo.put();
}

pub struct UnitO {
    tx: Rc<RefCell<Tx>>,
}

impl Drop for UnitO {
    fn drop(&mut self) {
        sink(self.tx.borrow().n); // @sink(none)
    }
}

// the returned world's tx is another Rc than the repo's: a write through the repo's does not reach it (the same field is written and read)
pub fn sibling_returned_not_shared() {
    let (mut w, _o) = open_world_split();
    let _u = UnitO { tx: w.tx.clone() };
    w.repo.put_other();
}

// the same with a struct that has a field more (another handle held in an `Rc`), a unit of work made in a function that runs a closure
// on the world, and the sink in the Drop of that unit
pub struct Shop {
    tx: Rc<RefCell<Tx>>,
    users: Repo,
    orders: Rc<RefCell<Repo>>,
}

fn open_shop() -> Shop {
    let tx = new_tx();
    let users = Repo::new(&tx);
    let orders = Rc::new(RefCell::new(Repo::new(&tx)));
    Shop { tx, users, orders }
}

pub struct UnitB {
    tx: Rc<RefCell<Tx>>,
}

impl Drop for UnitB {
    fn drop(&mut self) {
        sink(self.tx.borrow().n); // @sink(rc-sibling-body)
    }
}

fn in_unit(body: impl FnOnce(&mut Shop)) {
    let mut w = open_shop();
    let _u = UnitB { tx: w.tx.clone() };
    body(&mut w);
}

pub fn sibling_closure_body() {
    in_unit(|w: &mut Shop| {
        w.users.put_n();
    });
}

// the repository is made in a variable that is set up and returned (`let mut r = Repo { .. }; r.name = ..; r`)
pub struct Named {
    tx: Rc<RefCell<Tx>>,
    name: i64,
}

impl Named {
    fn new(tx: &Rc<RefCell<Tx>>) -> Named {
        let mut r = Named { tx: tx.clone(), name: 0 };
        r.name = 1;
        r
    }
    fn put(&mut self) {
        self.tx.borrow_mut().n = source(); // @source(rc-sibling-named)
    }
}

pub struct Home {
    tx: Rc<RefCell<Tx>>,
    repo: Named,
}

fn open_home() -> Home {
    let tx = new_tx();
    let repo = Named::new(&tx);
    Home { tx, repo }
}

pub struct UnitN {
    tx: Rc<RefCell<Tx>>,
}

impl Drop for UnitN {
    fn drop(&mut self) {
        sink(self.tx.borrow().n); // @sink(rc-sibling-named)
    }
}

pub fn sibling_named_repo() {
    let mut h = open_home();
    let _u = UnitN { tx: h.tx.clone() };
    h.repo.put();
}
