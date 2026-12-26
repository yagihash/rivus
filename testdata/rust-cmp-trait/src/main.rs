// Each comparison is called on a String directly, through a type parameter and through a `dyn` (Ord has no `dyn` form), with the
// value from outside as self, as the other operand, and in neither. The name of a case says which: <method>_<way>_<place>
// (cmd/rivus/rust_cmp_trait_test.go). The crate implements none of the traits, so that no body stands for the model.
use std::cmp::Ordering;

pub fn source() -> String {
    String::from("x")
}

pub fn sink<T>(_v: T) {}

fn generic_partial_cmp<T: PartialOrd>(a: &T, b: &T) -> Option<Ordering> {
    a.partial_cmp(b)
}

fn dyn_partial_cmp(a: &dyn PartialOrd<String>, b: &String) -> Option<Ordering> {
    a.partial_cmp(b)
}

fn generic_cmp<T: Ord>(a: &T, b: &T) -> Ordering {
    a.cmp(b)
}

fn generic_eq<T: PartialEq>(a: &T, b: &T) -> bool {
    a.eq(b)
}

fn dyn_eq(a: &dyn PartialEq<String>, b: &String) -> bool {
    a.eq(b)
}

fn generic_lt<T: PartialOrd>(a: &T, b: &T) -> bool {
    a.lt(b)
}

fn dyn_lt(a: &dyn PartialOrd<String>, b: &String) -> bool {
    a.lt(b)
}

fn partial_cmp_direct_self() {
    let a = source();
    let b = String::from("b");
    sink(a.partial_cmp(&b));
}

fn partial_cmp_direct_other() {
    let a = String::from("a");
    let b = source();
    sink(a.partial_cmp(&b));
}

fn partial_cmp_direct_neither() {
    let _k = source();
    let a = String::from("a");
    let b = String::from("b");
    sink(a.partial_cmp(&b));
}

fn partial_cmp_generic_self() {
    let a = source();
    let b = String::from("b");
    sink(generic_partial_cmp(&a, &b));
}

fn partial_cmp_generic_other() {
    let a = String::from("a");
    let b = source();
    sink(generic_partial_cmp(&a, &b));
}

fn partial_cmp_generic_neither() {
    let _k = source();
    let a = String::from("a");
    let b = String::from("b");
    sink(generic_partial_cmp(&a, &b));
}

fn partial_cmp_dyn_self() {
    let a = source();
    let b = String::from("b");
    sink(dyn_partial_cmp(&a, &b));
}

fn partial_cmp_dyn_other() {
    let a = String::from("a");
    let b = source();
    sink(dyn_partial_cmp(&a, &b));
}

fn partial_cmp_dyn_neither() {
    let _k = source();
    let a = String::from("a");
    let b = String::from("b");
    sink(dyn_partial_cmp(&a, &b));
}

fn cmp_direct_self() {
    let a = source();
    let b = String::from("b");
    sink(a.cmp(&b));
}

fn cmp_direct_other() {
    let a = String::from("a");
    let b = source();
    sink(a.cmp(&b));
}

fn cmp_direct_neither() {
    let _k = source();
    let a = String::from("a");
    let b = String::from("b");
    sink(a.cmp(&b));
}

fn cmp_generic_self() {
    let a = source();
    let b = String::from("b");
    sink(generic_cmp(&a, &b));
}

fn cmp_generic_other() {
    let a = String::from("a");
    let b = source();
    sink(generic_cmp(&a, &b));
}

fn cmp_generic_neither() {
    let _k = source();
    let a = String::from("a");
    let b = String::from("b");
    sink(generic_cmp(&a, &b));
}

fn eq_direct_self() {
    let a = source();
    let b = String::from("b");
    sink(a.eq(&b));
}

fn eq_direct_other() {
    let a = String::from("a");
    let b = source();
    sink(a.eq(&b));
}

fn eq_direct_neither() {
    let _k = source();
    let a = String::from("a");
    let b = String::from("b");
    sink(a.eq(&b));
}

fn eq_generic_self() {
    let a = source();
    let b = String::from("b");
    sink(generic_eq(&a, &b));
}

fn eq_generic_other() {
    let a = String::from("a");
    let b = source();
    sink(generic_eq(&a, &b));
}

fn eq_generic_neither() {
    let _k = source();
    let a = String::from("a");
    let b = String::from("b");
    sink(generic_eq(&a, &b));
}

fn eq_dyn_self() {
    let a = source();
    let b = String::from("b");
    sink(dyn_eq(&a, &b));
}

fn eq_dyn_other() {
    let a = String::from("a");
    let b = source();
    sink(dyn_eq(&a, &b));
}

fn eq_dyn_neither() {
    let _k = source();
    let a = String::from("a");
    let b = String::from("b");
    sink(dyn_eq(&a, &b));
}

fn lt_direct_self() {
    let a = source();
    let b = String::from("b");
    sink(a.lt(&b));
}

fn lt_direct_other() {
    let a = String::from("a");
    let b = source();
    sink(a.lt(&b));
}

fn lt_direct_neither() {
    let _k = source();
    let a = String::from("a");
    let b = String::from("b");
    sink(a.lt(&b));
}

fn lt_generic_self() {
    let a = source();
    let b = String::from("b");
    sink(generic_lt(&a, &b));
}

fn lt_generic_other() {
    let a = String::from("a");
    let b = source();
    sink(generic_lt(&a, &b));
}

fn lt_generic_neither() {
    let _k = source();
    let a = String::from("a");
    let b = String::from("b");
    sink(generic_lt(&a, &b));
}

fn lt_dyn_self() {
    let a = source();
    let b = String::from("b");
    sink(dyn_lt(&a, &b));
}

fn lt_dyn_other() {
    let a = String::from("a");
    let b = source();
    sink(dyn_lt(&a, &b));
}

fn lt_dyn_neither() {
    let _k = source();
    let a = String::from("a");
    let b = String::from("b");
    sink(dyn_lt(&a, &b));
}

fn main() {
    partial_cmp_direct_self();
    partial_cmp_direct_other();
    partial_cmp_direct_neither();
    partial_cmp_generic_self();
    partial_cmp_generic_other();
    partial_cmp_generic_neither();
    partial_cmp_dyn_self();
    partial_cmp_dyn_other();
    partial_cmp_dyn_neither();
    cmp_direct_self();
    cmp_direct_other();
    cmp_direct_neither();
    cmp_generic_self();
    cmp_generic_other();
    cmp_generic_neither();
    eq_direct_self();
    eq_direct_other();
    eq_direct_neither();
    eq_generic_self();
    eq_generic_other();
    eq_generic_neither();
    eq_dyn_self();
    eq_dyn_other();
    eq_dyn_neither();
    lt_direct_self();
    lt_direct_other();
    lt_direct_neither();
    lt_generic_self();
    lt_generic_other();
    lt_generic_neither();
    lt_dyn_self();
    lt_dyn_other();
    lt_dyn_neither();
}
