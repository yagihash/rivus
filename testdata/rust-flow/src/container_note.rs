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

struct Slot {
    k: &'static str,
    v: String,
}

struct Store {
    slots: Vec<Slot>,
}

impl Store {
    fn set(&mut self, k: &str, v: String) {
        for i in 0..self.slots.len() {
            if self.slots[i].k == k {
                self.slots[i].v = v.clone();
            }
        }
    }

    fn get(&self, k: &str) -> String {
        for i in 0..self.slots.len() {
            if self.slots[i].k == k {
                return self.slots[i].v.clone();
            }
        }
        String::new()
    }
}

// a Vec of slots written by an index inside a search and read by an index inside the same search: the cell of the write and the cell of the read are the same, and which slot the comparison picks is not told apart, so the read has the note
pub fn slot_search() {
    let mut s = Store { slots: vec![Slot { k: "a", v: String::new() }, Slot { k: "b", v: String::new() }] };
    s.set("a", source_str()); // @source(note-slot-search)
    sink_str(s.get("a")); // @sink(note-slot-search)
}

// a Vec has no cell per constant index, so a field read by a constant index is any element's field too: the read has the note
pub fn slot_const() {
    let mut xs = vec![Slot { k: "a", v: String::new() }];
    xs[0].v = source_str(); // @source(note-slot-const)
    sink_str(xs[0].v.clone()); // @sink(note-slot-const)
}

// the push writes the root cell, and the read of the element 1 finds it: which element it was is not told apart, so the note
pub fn slot_push_two() {
    let mut xs: Vec<Slot> = Vec::new();
    xs.push(Slot { k: "a", v: source_str() }); // @source(note-slot-push-two)
    xs.push(Slot { k: "b", v: String::new() });
    sink_str(xs[1].v.clone()); // @sink(note-slot-push-two)
}

// the write by the index 0 and the read by the index 1 meet in the same cell: the note
pub fn slot_const_other() {
    let mut xs = vec![Slot { k: "a", v: String::new() }, Slot { k: "b", v: String::new() }];
    xs[0].v = source_str(); // @source(note-slot-const-other)
    sink_str(xs[1].v.clone()); // @sink(note-slot-const-other)
}
