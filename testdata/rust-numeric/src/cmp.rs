// A comparison makes a bool of its operands, and a program that turns that bool into a number (`as i64`) hands the operands'
// data on. The bool is followed only with -numeric-taint (cmd/rivus/rust_numeric_test.go runs with it). `<` on numbers is a
// MIR BinaryOp; on a String or on a type of the project with its own PartialOrd / PartialEq it is a call of the method.
use crate::{sink, source, source_string};

pub fn int_lt() {
    let a = source(); // @source(int-lt)
    let b: i64 = 30;
    let r = (a < b) as i64;
    sink(r); // @sink(int-lt)
}

pub fn string_lt() {
    let a = source_string(); // @source(string-lt)
    let b = String::from("c30");
    let r = (a < b) as i64;
    sink(r); // @sink(string-lt)
}

struct Ov(i64);

impl PartialEq for Ov {
    fn eq(&self, o: &Ov) -> bool {
        self.0 == o.0
    }
}

pub fn overloaded_eq() {
    let x = Ov(source()); // @source(overloaded-eq)
    let y = Ov(30);
    let r = (x == y) as i64;
    sink(r); // @sink(overloaded-eq)
}

// the controls: the source is in the function, but not in the comparison
pub fn int_lt_clean() {
    let _k = source();
    let a: i64 = 10;
    let b: i64 = 30;
    let r = (a < b) as i64;
    sink(r); // @sink(none)
}

pub fn string_lt_clean() {
    let _k = source_string();
    let a = String::from("c10");
    let b = String::from("c30");
    let r = (a < b) as i64;
    sink(r); // @sink(none)
}
