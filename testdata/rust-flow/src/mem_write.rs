// `ptr::write`, `mem::replace` and `mem::swap` put what they are given where their first argument points (the answer is `()` or the old
// value): the variable behind the `&mut` is read afterwards. A function whose name ends in `_clean` is the control.
use crate::{sink_str, source_str};

pub fn ptr_write() {
    let mut x = String::new();
    unsafe { std::ptr::write(&mut x as *mut String, source_str()) }; // @source(mem-ptr-write)
    sink_str(x); // @sink(mem-ptr-write)
}

pub fn ptr_write_clean() {
    let mut x = String::new();
    unsafe { std::ptr::write(&mut x as *mut String, String::from("a")) };
    sink_str(x); // @sink(none)
}

pub fn mem_replace() {
    let mut s = String::new();
    let _ = std::mem::replace(&mut s, source_str()); // @source(mem-replace)
    sink_str(s); // @sink(mem-replace)
}

pub fn mem_replace_clean() {
    let mut s = String::new();
    let _ = std::mem::replace(&mut s, String::from("a"));
    sink_str(s); // @sink(none)
}

pub fn mem_swap() {
    let mut a = String::new();
    let mut b = source_str(); // @source(mem-swap)
    std::mem::swap(&mut a, &mut b);
    sink_str(a); // @sink(mem-swap)
}

pub fn mem_swap_clean() {
    let mut a = String::new();
    let mut b = String::from("a");
    std::mem::swap(&mut a, &mut b);
    sink_str(a); // @sink(none)
}
