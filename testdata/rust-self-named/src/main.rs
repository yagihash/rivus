// A method of a trait, a method of a type and a plain function, each called in every way that it can be, with the value
// from outside at one operand: the field `f` or `g` of the first one (`self`), or the second one (`q`). The name of a case
// says which: <function>_<way>_<operand> (cmd/rivus/rust_self_named_test.go).

pub fn source() -> String {
    String::from("x")
}

fn clean() -> String {
    String::from("a")
}

pub struct S {
    pub f: String,
    pub g: String,
}

pub trait Run {
    fn run(&self, q: S);
}

impl Run for S {
    fn run(&self, _q: S) {}
}

pub struct T {
    pub f: String,
    pub g: String,
}

impl T {
    pub fn call(&self, _q: S) {}
}

pub fn plain(_p: S, _q: S) {}

fn generic_run<R: Run>(r: &R, q: S) {
    r.run(q);
}

fn dyn_run(r: &dyn Run, q: S) {
    r.run(q);
}

fn method_direct_f() {
    let a = S { f: source(), g: clean() };
    let q = S { f: clean(), g: clean() };
    a.run(q);
}

fn method_direct_g() {
    let a = S { f: clean(), g: source() };
    let q = S { f: clean(), g: clean() };
    a.run(q);
}

fn method_direct_q() {
    let a = S { f: clean(), g: clean() };
    let q = S { f: source(), g: clean() };
    a.run(q);
}

fn method_generic_f() {
    let a = S { f: source(), g: clean() };
    let q = S { f: clean(), g: clean() };
    generic_run(&a, q);
}

fn method_generic_g() {
    let a = S { f: clean(), g: source() };
    let q = S { f: clean(), g: clean() };
    generic_run(&a, q);
}

fn method_generic_q() {
    let a = S { f: clean(), g: clean() };
    let q = S { f: source(), g: clean() };
    generic_run(&a, q);
}

fn method_dyn_f() {
    let a = S { f: source(), g: clean() };
    let q = S { f: clean(), g: clean() };
    dyn_run(&a, q);
}

fn method_dyn_g() {
    let a = S { f: clean(), g: source() };
    let q = S { f: clean(), g: clean() };
    dyn_run(&a, q);
}

fn method_dyn_q() {
    let a = S { f: clean(), g: clean() };
    let q = S { f: source(), g: clean() };
    dyn_run(&a, q);
}

fn type_direct_f() {
    let a = T { f: source(), g: clean() };
    let q = S { f: clean(), g: clean() };
    a.call(q);
}

fn type_direct_g() {
    let a = T { f: clean(), g: source() };
    let q = S { f: clean(), g: clean() };
    a.call(q);
}

fn type_direct_q() {
    let a = T { f: clean(), g: clean() };
    let q = S { f: source(), g: clean() };
    a.call(q);
}

fn plain_direct_f() {
    let a = S { f: source(), g: clean() };
    let q = S { f: clean(), g: clean() };
    plain(a, q);
}

fn plain_direct_g() {
    let a = S { f: clean(), g: source() };
    let q = S { f: clean(), g: clean() };
    plain(a, q);
}

fn plain_direct_q() {
    let a = S { f: clean(), g: clean() };
    let q = S { f: source(), g: clean() };
    plain(a, q);
}

fn main() {
    method_direct_f();
    method_direct_g();
    method_direct_q();
    method_generic_f();
    method_generic_g();
    method_generic_q();
    method_dyn_f();
    method_dyn_g();
    method_dyn_q();
    type_direct_f();
    type_direct_g();
    type_direct_q();
    plain_direct_f();
    plain_direct_g();
    plain_direct_q();
}
