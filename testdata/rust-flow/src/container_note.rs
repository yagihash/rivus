// The two places where an element that is told apart ("[k]") becomes any element of a container, and the finding says so with the
// container_element_imprecision note (cmd/rivus/rust_container_note_test.go reads it from these sinks).
use crate::{sink, sink_str, source, source_str};
use std::collections::HashMap;

// a function that reads any element of the slice it was given (the index is not a constant), called with an array that holds the
// source in the element 0: the value is read as the union of the elements
fn at(a: &[i64], i: usize) -> i64 {
    a[i]
}

pub fn any_element_of_one() {
    let arr = [source(), 20]; // @source(note-any-element)
    sink(at(&arr, 1)); // @sink(note-any-element)
}

// a map made of the elements of an array holds them in one place: the key 0 is the element that the flow came from
pub fn map_from_elements() {
    let m = HashMap::from([(0, source()), (1, 20)]); // @source(note-map-from)
    sink(m[&0]); // @sink(note-map-from)
}

// a Vec is written whole by `push` and read by an index: which element the index names is not told apart, so the read has the note
pub fn vec_push_read() {
    let mut v = Vec::new();
    v.push(source()); // @source(note-vec-push)
    sink(v[0]); // @sink(note-vec-push)
}

// the same, read by a model of the library (`String::clone` of the reference that the index call hands back): any element, with the note
pub fn vec_push_clone() {
    let mut v: Vec<String> = Vec::new();
    v.push(source_str()); // @source(note-vec-clone)
    sink_str(v[0].clone()); // @sink(note-vec-clone)
}
