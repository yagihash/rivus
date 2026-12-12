// The elements of an array that an index names by a constant (`a[1]`, a literal's `[x, y]`, `[first, .., last]`) have a cell of their own:
// what is put in the element 0 is not read from the element 1. A function whose name ends in `_clean` is the control.
use crate::{sink, sink_str, source, source_str};

pub fn literal_first() {
    let arr = [source(), 20]; // @source(elem-literal-first)
    sink(arr[0]); // @sink(elem-literal-first)
}

pub fn literal_other_clean() {
    let arr = [source(), 20];
    sink(arr[1]); // @sink(none)
}

pub fn written_second() {
    let mut arr = [0, 20];
    arr[1] = source(); // @source(elem-written-second)
    sink(arr[1]); // @sink(elem-written-second)
}

pub fn written_other_clean() {
    let mut arr = [0, 20];
    arr[1] = source();
    sink(arr[0]); // @sink(none)
}

pub fn overwritten_clean() {
    let mut arr = [source(), 20];
    arr[0] = 30;
    sink(arr[0]); // @sink(none)
}

fn first_of<const N: usize>(a: [i64; N]) -> i64 {
    a[0]
}

pub fn const_param_first() {
    sink(first_of([source(), 20])); // @source(elem-const-param) @sink(elem-const-param)
}

pub fn const_param_other_clean() {
    sink(first_of([10, source()])); // @sink(none)
}

pub fn rest_first() {
    let arr = [source(), 20, 30]; // @source(elem-rest-first)
    let [first, .., _last] = arr;
    sink(first); // @sink(elem-rest-first)
}

pub fn rest_last() {
    let arr = [10, 20, source()]; // @source(elem-rest-last)
    let [_first, .., last] = arr;
    sink(last); // @sink(elem-rest-last)
}

pub fn rest_first_other_clean() {
    let arr = [10, 20, source()];
    let [first, .., _last] = arr;
    sink(first); // @sink(none)
}

pub fn rest_last_other_clean() {
    let arr = [source(), 20, 30];
    let [_first, .., last] = arr;
    sink(last); // @sink(none)
}

// the address of an element (`arr[0].clone()` takes `&arr[0]`) names the element too
pub fn string_second() {
    let arr = [String::from("c"), source_str()]; // @source(elem-string-second)
    sink_str(arr[1].clone()); // @sink(elem-string-second)
}

pub fn string_first_clean() {
    let arr = [String::from("c"), source_str()];
    sink_str(arr[0].clone()); // @sink(none)
}

// a container of the project that is indexed through its own Index and IndexMut: the elements are not told apart there
pub struct Pair([i64; 2]);

impl std::ops::Index<usize> for Pair {
    type Output = i64;
    fn index(&self, i: usize) -> &i64 {
        &self.0[i]
    }
}

impl std::ops::IndexMut<usize> for Pair {
    fn index_mut(&mut self, i: usize) -> &mut i64 {
        &mut self.0[i]
    }
}

pub fn index_mut_written() {
    let mut p = Pair([0, 20]);
    p[1] = source(); // @source(elem-index-mut)
    sink(p[1]); // @sink(elem-index-mut)
}
