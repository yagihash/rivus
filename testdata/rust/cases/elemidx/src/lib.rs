// Elements of an array or a slice that an index names by a constant are told apart (`index` of an index_load and an
// index_store). A function whose name ends in _f has a finding, one that ends in _c has none (the flow would be a false
// positive). A flow that moves the elements, or that an index that is not a constant reads, must stay (_f).
// The elements are `S`, a struct that is copied: `a[k]` is a read of the element. (An element that is a pointer, as a `&str`
// is, is always any element in the analysis, internal/taint/elemidx.go.) A reference to an element (`&a[k]`) is the address of
// "any element": the step of the path has no index (ir.Step), so it is not told apart (ref_f).
// (cmd/rivus/rust_elemidx_test.go)

#[derive(Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
pub struct S(pub &'static str);

pub fn source() -> S {
    S("x")
}

pub fn sink(_: S) {}

const E: S = S("");

// a literal
pub fn literal_read_f() {
    let a = [source(), E];
    sink(a[0]);
}

pub fn literal_other_c() {
    let a = [source(), E];
    sink(a[1]);
}

pub fn literal_second_f() {
    let a = [E, source()];
    sink(a[1]);
}

// a write
pub fn store_read_f() {
    let mut a = [E, E];
    a[0] = source();
    sink(a[0]);
}

pub fn store_other_c() {
    let mut a = [E, E];
    a[0] = source();
    sink(a[1]);
}

// a local that holds a constant names the element
pub fn const_local_other_c() {
    let mut a = [E, E];
    let i = 0;
    let j = 1;
    a[i] = source();
    sink(a[j]);
}

pub fn const_local_read_f() {
    let mut a = [E, E];
    let i = 1;
    a[i] = source();
    sink(a[i]);
}

// an index that is not a constant is any element
pub fn dynamic_f(i: usize) {
    let a = [source(), E];
    sink(a[i]);
}

pub fn dynamic_store_f(i: usize) {
    let mut a = [E, E];
    a[i] = source();
    sink(a[0]);
}

// a local that is written twice is not a constant
pub fn changed_local_f() {
    let a = [source(), E];
    let mut i = 1;
    i -= 1;
    sink(a[i]);
}

// a literal of more than eight elements is one cell
pub fn long_literal_f() {
    let a = [E, E, E, E, E, E, E, E, source()];
    sink(a[0]);
}

// an index of eight or more is any element
pub fn high_index_f() {
    let mut a = [E; 10];
    a[9] = source();
    sink(a[8]);
}

// a repeat is every element
pub fn repeat_f() {
    let a = [source(); 2];
    sink(a[1]);
}

// an array of arrays
pub fn nested_other_c() {
    let mut a = [[E, E], [E, E]];
    a[0][1] = source();
    sink(a[0][0]);
}

pub fn nested_read_f() {
    let mut a = [[E, E], [E, E]];
    a[0][1] = source();
    sink(a[0][1]);
}

// a reference to an element is any element: not told apart
pub fn ref_f() {
    let a = [source(), E];
    let r = &a[0];
    sink(*r);
}

// an array that a function is given
pub fn array_f(a: [S; 2]) {
    sink(a[1]);
}

pub fn pass_f() {
    let a = [E, source()];
    array_f(a);
}

pub fn pass_other_c() {
    let a = [E, source()];
    array_other(a);
}

pub fn array_other(a: [S; 2]) {
    sink(a[0]);
}

// a slice pattern
pub fn pattern_read_f() {
    let a = [source(), E];
    let [x, _] = a;
    sink(x);
}

pub fn pattern_other_c() {
    let a = [source(), E];
    let [_, y] = a;
    sink(y);
}

// the rest of a slice pattern starts later: its element 0 is not the element 0 of the array
pub fn rest_f() {
    let a = [E, source()];
    let [_, rest @ ..] = a;
    sink(rest[0]);
}

pub fn rest_ref_f() {
    let a = [E, source()];
    if let [_, rest @ ..] = &a[..] {
        sink(rest[0]);
    }
}

// elements that move
pub fn swap_f() {
    let mut a = [source(), E];
    a.swap(0, 1);
    sink(a[1]);
}

pub fn reverse_f() {
    let mut a = [source(), E];
    a.reverse();
    sink(a[1]);
}

pub fn sort_f() {
    let mut a = [E, source()];
    a.sort();
    sink(a[0]);
}

pub fn rotate_f() {
    let mut a = [source(), E];
    a.rotate_left(1);
    sink(a[1]);
}

pub fn exchange_f() {
    let mut a = [source(), E];
    let t = a[0];
    a[0] = a[1];
    a[1] = t;
    sink(a[1]);
}

// a Vec is read through Index::index, a call: any element
pub fn vec_f() {
    let v = vec![E, source()];
    sink(v[1]);
}

pub fn vec_other_f() {
    let v = vec![E, source()];
    sink(v[0]);
}
