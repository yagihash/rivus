// Each method is called on a concrete type (direct), through a type parameter (generic) and, where the trait allows it,
// through a `dyn`, with the value from outside at one operand. The name of a case says which: <row>_<way>_<operand>
// (cmd/rivus/rust_self_trait_test.go).
use std::cmp::Ordering;
use std::io::{Read, Write};
use std::ops::Add;

pub fn source() -> String {
    String::from("x")
}

pub fn sink<T>(_v: T) {}

fn clean() -> String {
    String::from("a")
}

fn text(s: String) -> Vec<u8> {
    s.into_bytes()
}

fn generic_write<W: Write>(w: &mut W, b: &[u8]) {
    let _ = w.write(b);
}

fn dyn_write(w: &mut dyn Write, b: &[u8]) {
    let _ = w.write(b);
}

fn generic_extend<E: Extend<String>>(e: &mut E, more: Vec<String>) {
    e.extend(more);
}

fn generic_from<T: From<String>>(s: String) -> T {
    T::from(s)
}

fn generic_add<T: Add<&'static str>>(a: T, b: &'static str) {
    a.add(b);
}

fn generic_fill<R: Read>(r: &mut R, b: &mut String) {
    let _ = r.read_to_string(b);
}

fn dyn_fill(r: &mut dyn Read, b: &mut String) {
    let _ = r.read_to_string(b);
}

fn generic_exact<R: Read>(r: &mut R, b: &mut [u8]) {
    let _ = r.read_exact(b);
}

fn dyn_exact(r: &mut dyn Read, b: &mut [u8]) {
    let _ = r.read_exact(b);
}

fn generic_partial_cmp<T: PartialOrd>(a: &T, b: &T) -> Option<Ordering> {
    a.partial_cmp(b)
}

fn dyn_partial_cmp(a: &dyn PartialOrd<String>, b: &String) -> Option<Ordering> {
    a.partial_cmp(b)
}

fn generic_max<T: Ord>(a: T, b: T) -> T {
    a.max(b)
}

fn generic_clamp<T: Ord>(a: T, lo: T, hi: T) -> T {
    a.clamp(lo, hi)
}

fn write_direct_self() {
    let mut w = text(source());
    let b = text(clean());
    let _ = w.write(&b);
}

fn write_direct_arg() {
    let mut w = text(clean());
    let b = text(source());
    let _ = w.write(&b);
}

fn write_generic_self() {
    let mut w = text(source());
    let b = text(clean());
    generic_write(&mut w, &b);
}

fn write_generic_arg() {
    let mut w = text(clean());
    let b = text(source());
    generic_write(&mut w, &b);
}

fn write_dyn_self() {
    let mut w = text(source());
    let b = text(clean());
    dyn_write(&mut w, &b);
}

fn write_dyn_arg() {
    let mut w = text(clean());
    let b = text(source());
    dyn_write(&mut w, &b);
}

fn extend_direct_self() {
    let mut e = vec![source()];
    let more = vec![clean()];
    e.extend(more);
}

fn extend_direct_arg() {
    let mut e = vec![clean()];
    let more = vec![source()];
    e.extend(more);
}

fn extend_generic_self() {
    let mut e = vec![source()];
    let more = vec![clean()];
    generic_extend(&mut e, more);
}

fn extend_generic_arg() {
    let mut e = vec![clean()];
    let more = vec![source()];
    generic_extend(&mut e, more);
}

fn from_direct_arg() {
    let _ = String::from(source());
}

fn from_generic_arg() {
    let _: String = generic_from(source());
}

fn add_direct_self() {
    let a = source();
    a.add("no");
}

fn add_generic_self() {
    let a = source();
    generic_add(a, "no");
}

fn fill_direct_self() {
    let mut r: &[u8] = b"r";
    let mut b = String::new();
    let _ = r.read_to_string(&mut b);
    sink(r);
}

fn exact_direct_self() {
    let mut r: &[u8] = b"r";
    let mut b = [0u8; 1];
    let _ = r.read_exact(&mut b);
    sink(r);
}

fn fill_direct_arg() {
    let mut r: &[u8] = b"r";
    let mut b = String::new();
    let _ = r.read_to_string(&mut b);
    sink(b);
}

fn exact_direct_arg() {
    let mut r: &[u8] = b"r";
    let mut b = [0u8; 1];
    let _ = r.read_exact(&mut b);
    sink(b);
}

fn fill_generic_self() {
    let mut r: &[u8] = b"r";
    let mut b = String::new();
    generic_fill(&mut r, &mut b);
    sink(r);
}

fn exact_generic_self() {
    let mut r: &[u8] = b"r";
    let mut b = [0u8; 1];
    generic_exact(&mut r, &mut b);
    sink(r);
}

fn fill_generic_arg() {
    let mut r: &[u8] = b"r";
    let mut b = String::new();
    generic_fill(&mut r, &mut b);
    sink(b);
}

fn exact_generic_arg() {
    let mut r: &[u8] = b"r";
    let mut b = [0u8; 1];
    generic_exact(&mut r, &mut b);
    sink(b);
}

fn fill_dyn_self() {
    let mut r: &[u8] = b"r";
    let mut b = String::new();
    dyn_fill(&mut r, &mut b);
    sink(r);
}

fn exact_dyn_self() {
    let mut r: &[u8] = b"r";
    let mut b = [0u8; 1];
    dyn_exact(&mut r, &mut b);
    sink(r);
}

fn fill_dyn_arg() {
    let mut r: &[u8] = b"r";
    let mut b = String::new();
    dyn_fill(&mut r, &mut b);
    sink(b);
}

fn exact_dyn_arg() {
    let mut r: &[u8] = b"r";
    let mut b = [0u8; 1];
    dyn_exact(&mut r, &mut b);
    sink(b);
}

fn cmp_direct_self() {
    let a = source();
    let b = clean();
    sink(a.partial_cmp(&b));
}

fn cmp_direct_arg() {
    let a = clean();
    let b = source();
    sink(a.partial_cmp(&b));
}

fn cmp_generic_self() {
    let a = source();
    let b = clean();
    sink(generic_partial_cmp(&a, &b));
}

fn cmp_generic_arg() {
    let a = clean();
    let b = source();
    sink(generic_partial_cmp(&a, &b));
}

fn cmp_dyn_self() {
    let a = source();
    let b = clean();
    sink(dyn_partial_cmp(&a, &b));
}

fn cmp_dyn_arg() {
    let a = clean();
    let b = source();
    sink(dyn_partial_cmp(&a, &b));
}

fn max_direct_self() {
    let a = source();
    let b = clean();
    sink(a.max(b));
}

fn max_direct_arg() {
    let a = clean();
    let b = source();
    sink(a.max(b));
}

fn clamp_direct_self() {
    let a = source();
    let lo = clean();
    let hi = clean();
    sink(a.clamp(lo, hi));
}

fn clamp_direct_middle() {
    let a = clean();
    let lo = source();
    let hi = clean();
    sink(a.clamp(lo, hi));
}

fn clamp_direct_last() {
    let a = clean();
    let lo = clean();
    let hi = source();
    sink(a.clamp(lo, hi));
}

fn max_generic_self() {
    let a = source();
    let b = clean();
    sink(generic_max(a, b));
}

fn max_generic_arg() {
    let a = clean();
    let b = source();
    sink(generic_max(a, b));
}

fn clamp_generic_self() {
    let a = source();
    let lo = clean();
    let hi = clean();
    sink(generic_clamp(a, lo, hi));
}

fn clamp_generic_middle() {
    let a = clean();
    let lo = source();
    let hi = clean();
    sink(generic_clamp(a, lo, hi));
}

fn clamp_generic_last() {
    let a = clean();
    let lo = clean();
    let hi = source();
    sink(generic_clamp(a, lo, hi));
}

fn main() {
    write_direct_self();
    write_direct_arg();
    write_generic_self();
    write_generic_arg();
    write_dyn_self();
    write_dyn_arg();
    extend_direct_self();
    extend_direct_arg();
    extend_generic_self();
    extend_generic_arg();
    from_direct_arg();
    from_generic_arg();
    add_direct_self();
    add_generic_self();
    fill_direct_self();
    exact_direct_self();
    fill_direct_arg();
    exact_direct_arg();
    fill_generic_self();
    exact_generic_self();
    fill_generic_arg();
    exact_generic_arg();
    fill_dyn_self();
    exact_dyn_self();
    fill_dyn_arg();
    exact_dyn_arg();
    cmp_direct_self();
    cmp_direct_arg();
    cmp_generic_self();
    cmp_generic_arg();
    cmp_dyn_self();
    cmp_dyn_arg();
    max_direct_self();
    max_direct_arg();
    clamp_direct_self();
    clamp_direct_middle();
    clamp_direct_last();
    max_generic_self();
    max_generic_arg();
    clamp_generic_self();
    clamp_generic_middle();
    clamp_generic_last();
}
