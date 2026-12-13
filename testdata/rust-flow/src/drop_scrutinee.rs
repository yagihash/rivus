// A value with a `Drop` whose `drop` writes into a `RefCell<Vec<_>>` that the caller owns, as the temporary of a `match` scrutinee (it lives to
// the end of the `match`, and its `drop` runs there). A flow is `F`, a control is `C` (the name ends in `_clean`).
//
// The Drop and the `match` are not what loses the flow. The MIR of the extractor is right for both: the scrutinee temporary is a local
// that is `Drop`ped at the end of the `match`, and `drop_call` writes the call of `<Guard as Drop>::drop`. What is lost is a pointer that
// reaches the value through a function that returns it: `make(&log, v)` hands back a `Guard` whose field `log` holds the `&log` it was
// given, and what a method writes through `self.log` is written to a copy, not to `log` (the summary of a function says the aliases of
// its result for Dart only: `summaryAliases`, and `collectAliasCalls` leaves Rust out). So the same code with `Guard { .. }` written in
// place is found (`literal_*`), and with `make(..)` it is not, with no `Drop` and no `match` at all (`method_*`).
use crate::{sink, source};
use std::cell::RefCell;

struct Guard<'a> {
    log: &'a RefCell<Vec<i64>>,
    v: i64,
}

impl Drop for Guard<'_> {
    fn drop(&mut self) {
        self.log.borrow_mut().push(self.v);
    }
}

impl Guard<'_> {
    fn kind(&self) -> i64 {
        0
    }

    fn flush(&self) {
        self.log.borrow_mut().push(self.v);
    }
}

fn make<'a>(log: &'a RefCell<Vec<i64>>, v: i64) -> Guard<'a> {
    Guard { log, v }
}

// F: the struct is written in place
pub fn literal_scrutinee() {
    let log = RefCell::new(Vec::new());
    match (Guard { log: &log, v: source() }).kind() { // @source(drop-literal)
        _ => {}
    }
    sink(log.borrow()[0]); // @sink(drop-literal)
}

// C: the same with a constant
pub fn literal_scrutinee_clean() {
    let log = RefCell::new(vec![0_i64]);
    match (Guard { log: &log, v: 1 }).kind() {
        _ => {}
    }
    let _ = source();
    sink(log.borrow()[0]); // @sink(none)
}

// F: the guard comes from a function. KNOWN MISS (silent): the `drop` writes through the `log` that `make` put into the guard
pub fn make_scrutinee() {
    let log = RefCell::new(Vec::new());
    match make(&log, source()).kind() { // @source(drop-make) @miss(silent)
        _ => {}
    }
    sink(log.borrow()[0]); // @sink(drop-make)
}

// C: the same with a constant
pub fn make_scrutinee_clean() {
    let log = RefCell::new(vec![0_i64]);
    match make(&log, 1).kind() {
        _ => {}
    }
    let _ = source();
    sink(log.borrow()[0]); // @sink(none)
}

// F: no `Drop` and no `match`, a method of a guard from a function. KNOWN MISS (silent): the same cause
pub fn method_make() {
    let log = RefCell::new(Vec::new());
    make(&log, source()).flush(); // @source(method-make) @miss(silent)
    sink(log.borrow()[0]); // @sink(method-make)
}

// C: the same with a constant
pub fn method_make_clean() {
    let log = RefCell::new(vec![0_i64]);
    make(&log, 1).flush();
    let _ = source();
    sink(log.borrow()[0]); // @sink(none)
}
