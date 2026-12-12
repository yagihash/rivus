// A field that holds a String and is written over holds no source where a method of the standard library reads it
// (`s.g.clone()`, `s.g.len()`): the receiver is the address of the field, which the call reads where it is, so the overwrite before
// it must be seen (overwritten_field.rs is the same with a number, which the extractor reads without a call).
use crate::{sink, sink_str, source_str};

struct Two {
    f: String,
    g: String,
}

pub fn overwritten_clone_clean() {
    let mut s = Two { f: String::new(), g: source_str() };
    s.g = String::new();
    let g = s.g.clone();
    sink_str(g); // @sink(none)
}

pub fn overwritten_len_clean() {
    let mut s = Two { f: String::new(), g: source_str() };
    s.g = String::new();
    let n = s.g.len();
    sink(n as i64); // @sink(none)
}

// the value reached the struct through a parameter
fn param_overwritten(x: String) {
    let mut s = Two { f: String::new(), g: x };
    s.g = String::new();
    let g = s.g.clone();
    sink_str(g); // @sink(none)
}

pub fn overwritten_param_clean(x: String) {
    param_overwritten(x);
}

// The overwrite kills only what comes after it.
pub fn clone_before_overwrite() {
    let mut s = Two { f: String::new(), g: source_str() }; // @source(string-before)
    let c = s.g.clone();
    s.g = String::new();
    sink_str(c); // @sink(string-before)
}

pub fn clone_without_overwrite() {
    let s = Two { f: String::new(), g: source_str() }; // @source(string-plain)
    let c = s.g.clone();
    sink_str(c); // @sink(string-plain)
}

// what the callee writes through the receiver is a write of the field
pub fn push_after_overwrite() {
    let mut s = Two { f: String::new(), g: String::new() };
    s.g = String::new();
    s.g.push_str(&source_str()); // @source(string-push)
    sink_str(s.g.clone()); // @sink(string-push)
}

pub fn overwritten_in_loop() {
    let mut s = Two { f: String::new(), g: String::new() };
    for _ in 0..2 {
        sink_str(s.g.clone()); // @sink(string-loop)
        s.g = source_str(); // @source(string-loop)
    }
}
