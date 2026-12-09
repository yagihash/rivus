// `&arr` where a `&[T]` is wanted is an unsizing cast of the pointer to the array: the elements are read through the slice.
use crate::{sink, source};

pub fn slice_of_array() {
    let a = source(); // @source(slice-of-array)
    let arr: [i64; 2] = [a, 20];
    let s: &[i64] = &arr;
    sink(s[0]); // @sink(slice-of-array)
}

// the control: the source is in the function, but not in the array
pub fn slice_of_array_clean() {
    let _k = source();
    let arr: [i64; 2] = [10, 20];
    let s: &[i64] = &arr;
    sink(s[0]); // @sink(none)
}
