// `x += y` on a number or a String of std is a call of `AddAssign::add_assign(&mut x, y)` (`y` is `&v` in `x += &v`, which a `for` over an
// array of numbers writes): the call has no body, and x is made of x and y.
use crate::{sink, source};

pub fn add_assign_ref() {
    let a = source(); // @source(add-assign-ref)
    let mut x: i64 = 30;
    x += &a;
    sink(x); // @sink(add-assign-ref)
}

pub fn for_array_sum() {
    let a = source(); // @source(for-array-sum)
    let arr: [i64; 2] = [a, 20];
    let mut x: i64 = 30;
    for v in arr {
        x += &v;
    }
    sink(x); // @sink(for-array-sum)
}

// the control: the source is in the function, but not in the array
pub fn for_array_sum_clean() {
    let _k = source();
    let arr: [i64; 2] = [10, 20];
    let mut x: i64 = 30;
    for v in arr {
        x += &v;
    }
    sink(x); // @sink(none)
}
