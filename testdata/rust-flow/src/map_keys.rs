// The value of a HashMap or a BTreeMap under a constant key (a string or an integer literal) has a cell of its own: what is put
// under one key is not read from another. A key that is not a constant is any key (the cells of all of them). A function whose name
// ends in `_clean` is the control.
use crate::{sink, sink_str, source, source_str};
use std::collections::{BTreeMap, HashMap};

pub fn get_same() {
    let mut m = HashMap::new();
    m.insert("k", source_str()); // @source(map-get-same)
    sink_str(m.get("k").unwrap().clone()); // @sink(map-get-same)
}

pub fn get_other_clean() {
    let mut m = HashMap::new();
    m.insert("k", source_str());
    m.insert("j", "v".to_string());
    sink_str(m.get("j").unwrap().clone()); // @sink(none)
}

pub fn index_same() {
    let mut m = HashMap::new();
    m.insert("k", source_str()); // @source(map-index-same)
    sink_str(m["k"].clone()); // @sink(map-index-same)
}

pub fn index_other_clean() {
    let mut m = HashMap::new();
    m.insert("k", source_str());
    m.insert("j", "v".to_string());
    sink_str(m["j"].clone()); // @sink(none)
}

pub fn clone_same() {
    let mut m = HashMap::new();
    m.insert("k", source_str()); // @source(map-clone-same)
    let c = m.clone();
    sink_str(c["k"].clone()); // @sink(map-clone-same)
}

pub fn clone_other_clean() {
    let mut m = HashMap::new();
    m.insert("k", source_str());
    m.insert("j", "v".to_string());
    let c = m.clone();
    sink_str(c["j"].clone()); // @sink(none)
}

pub fn remove_same() {
    let mut m = HashMap::new();
    m.insert("k", source_str()); // @source(map-remove-same)
    sink_str(m.remove("k").unwrap()); // @sink(map-remove-same)
}

pub fn values_all() {
    let mut m = HashMap::new();
    m.insert("k", source_str()); // @source(map-values)
    sink_str(m.values().next().unwrap().clone()); // @sink(map-values)
}

// the key of a lookup by `&3` is a reference to a temporary, which is not seen as a constant: the lookup reads any key
pub fn int_key_same() {
    let mut m = HashMap::new();
    m.insert(3, source_str()); // @source(map-int-key)
    sink_str(m[&3].clone()); // @sink(map-int-key)
}

// a key that is not a constant may be any key: what it writes is read from "k", and a read by it finds every value
pub fn unknown_key_write(k: &'static str) {
    let mut m = HashMap::new();
    m.insert(k, source_str()); // @source(map-unknown-write)
    sink_str(m["k"].clone()); // @sink(map-unknown-write)
}

pub fn unknown_key_read(k: &'static str) {
    let mut m = HashMap::new();
    m.insert("j", source_str()); // @source(map-unknown-read)
    sink_str(m[k].clone()); // @sink(map-unknown-read)
}

pub fn btree_same() {
    let mut m = BTreeMap::new();
    m.insert("k", source_str()); // @source(map-btree-same)
    sink_str(m.get("k").unwrap().clone()); // @sink(map-btree-same)
}

pub fn btree_other_clean() {
    let mut m = BTreeMap::new();
    m.insert("k", source_str());
    m.insert("j", "v".to_string());
    sink_str(m.get("j").unwrap().clone()); // @sink(none)
}

pub fn btree_remove_same() {
    let mut m = BTreeMap::new();
    m.insert("k", source_str()); // @source(map-btree-remove)
    sink_str(m.remove("k").unwrap()); // @sink(map-btree-remove)
}

pub fn btree_remove_other_clean() {
    let mut m = BTreeMap::new();
    m.insert("k", source_str());
    m.insert("j", "v".to_string());
    sink_str(m.remove("j").unwrap()); // @sink(none)
}

pub fn unused_numeric() {
    sink(source()); // @source(map-unused) @sink(map-unused)
}

struct T {
    f: i64,
    g: i64,
}

pub fn get_mut_field() {
    let mut m = HashMap::new();
    m.insert("k", T { f: 0, g: 0 });
    let o = m.get_mut("k");
    let v = o.unwrap();
    v.f = source(); // @source(map-get-mut-f)
    sink(m["k"].f); // @sink(map-get-mut-f)
}

pub fn get_mut_other_field_clean() {
    let mut m = HashMap::new();
    m.insert("k", T { f: 0, g: 0 });
    let o = m.get_mut("k");
    let v = o.unwrap();
    v.f = source();
    sink(m["k"].g); // @sink(none)
}

pub fn retain_pass() {
    let mut m = HashMap::new();
    m.insert("k", source_str()); // @source(map-retain-pass)
    m.insert("j", "v".to_string());
    m.retain(|k, _| *k == "k");
    sink_str(m["k"].clone()); // @sink(map-retain-pass)
}

pub fn retain_const_clean() {
    let mut m = HashMap::new();
    m.insert("k", "v".to_string());
    m.insert("j", source_str());
    m.retain(|k, _| *k == "k");
    sink_str(m["k"].clone()); // @sink(none)
}

// a write through get_mut by a constant key goes to the cell of that key: a read of the same key finds it, with no note, and a read of
// another key does not
pub fn alias_same_index() {
    let mut m = HashMap::new();
    m.insert("k", "v".to_string());
    *m.get_mut("k").unwrap() = source_str(); // @source(map-alias-same-index)
    sink_str(m["k"].clone()); // @sink(map-alias-same-index)
}

pub fn alias_other_index() {
    let mut m = HashMap::new();
    m.insert("k", "v".to_string());
    m.insert("j", "v".to_string());
    *m.get_mut("j").unwrap() = source_str();
    sink_str(m["k"].clone()); // @sink(none)
}

pub fn alias_same_get() {
    let mut m = HashMap::new();
    m.insert("k", "v".to_string());
    *m.get_mut("k").unwrap() = source_str(); // @source(map-alias-same-get)
    sink_str(m.get("k").unwrap().clone()); // @sink(map-alias-same-get)
}

pub fn alias_other_get() {
    let mut m = HashMap::new();
    m.insert("k", "v".to_string());
    m.insert("j", "v".to_string());
    *m.get_mut("j").unwrap() = source_str();
    sink_str(m.get("k").unwrap().clone()); // @sink(none)
}

// get_mut by a key that is not a constant: which key it writes is not known, so the write is the whole map's, and a read of a constant
// key finds it with the note (container_element_imprecision, cmd/rivus/rust_container_note_test.go)
pub fn alias_unknown_key(j: &str) {
    let mut m = HashMap::new();
    m.insert("k", "v".to_string());
    *m.get_mut(j).unwrap() = source_str(); // @source(map-alias-unknown-key)
    sink_str(m["k"].clone()); // @sink(map-alias-unknown-key)
}

// values_mut and iter_mut write to every value, so a read of a constant key finds the write itself, with no note
pub fn alias_values_mut() {
    let mut m = HashMap::new();
    m.insert("k", "v".to_string());
    for v in m.values_mut() {
        *v = source_str(); // @source(map-alias-values-mut)
    }
    sink_str(m["k"].clone()); // @sink(map-alias-values-mut)
}

// the map is moved after the write through get_mut: the same key still finds it
pub fn alias_moved() {
    let mut m = HashMap::new();
    m.insert("k", "v".to_string());
    *m.get_mut("k").unwrap() = source_str(); // @source(map-alias-moved)
    let n = m;
    sink_str(n["k"].clone()); // @sink(map-alias-moved)
}

// get_mut of the value that get_mut handed out (a map in a map): the write lands in the cell of the inner key under the outer key, and a
// read of both keys finds it. The keys of the inner map are not the outer map's, so they do not hide it from the read of the outer key.
pub fn alias_nested_same_keys() {
    let mut m: HashMap<&str, HashMap<&str, String>> = HashMap::new();
    m.insert("k", HashMap::new());
    m.get_mut("k").unwrap().insert("a", "v".to_string());
    *m.get_mut("k").unwrap().get_mut("a").unwrap() = source_str(); // @source(map-alias-nested)
    sink_str(m["k"]["a"].clone()); // @sink(map-alias-nested)
}

pub fn alias_nested_other_outer_clean() {
    let mut m: HashMap<&str, HashMap<&str, String>> = HashMap::new();
    m.insert("k", HashMap::new());
    m.insert("j", HashMap::new());
    m.get_mut("k").unwrap().insert("a", "v".to_string());
    m.get_mut("j").unwrap().insert("a", "v".to_string());
    *m.get_mut("j").unwrap().get_mut("a").unwrap() = source_str();
    sink_str(m["k"]["a"].clone()); // @sink(none)
}

pub fn alias_nested_other_inner_clean() {
    let mut m: HashMap<&str, HashMap<&str, String>> = HashMap::new();
    m.insert("k", HashMap::new());
    m.get_mut("k").unwrap().insert("a", "v".to_string());
    m.get_mut("k").unwrap().insert("b", "v".to_string());
    *m.get_mut("k").unwrap().get_mut("b").unwrap() = source_str();
    sink_str(m["k"]["a"].clone()); // @sink(none)
}

// iter_mut with a closure writes to every value
pub fn alias_iter_mut() {
    let mut m = HashMap::new();
    m.insert("k", "v".to_string());
    m.iter_mut().for_each(|(_, v)| *v = source_str()); // @source(map-alias-iter-mut)
    sink_str(m["k"].clone()); // @sink(map-alias-iter-mut)
}

// A value that the function is given is held in the cell of its key as a value made here is: the same key finds it, and another does
// not.
fn param_same_in(v: String) {
    let mut m = HashMap::new();
    m.insert("k", v);
    sink_str(m.get("k").unwrap().clone()); // @sink(map-param-same)
}

pub fn param_same() {
    param_same_in(source_str()); // @source(map-param-same)
}

fn param_ref_in(v: &str) {
    let mut m = BTreeMap::new();
    m.insert("k", v);
    sink_str(m["k"].to_string()); // @sink(map-param-ref)
}

pub fn param_ref() {
    param_ref_in(&source_str()); // @source(map-param-ref)
}

fn param_ret_in(v: String) -> String {
    let mut m = HashMap::new();
    m.insert("k", v);
    m.get("k").unwrap().clone()
}

pub fn param_ret() {
    let v = param_ret_in(source_str()); // @source(map-param-ret)
    sink_str(v); // @sink(map-param-ret)
}

fn param_other_in(v: String) {
    let mut m = HashMap::new();
    m.insert("k", v);
    m.insert("j", "v".to_string());
    sink_str(m.get("j").unwrap().clone()); // @sink(none)
}

pub fn param_other_clean() {
    param_other_in(source_str());
}

fn param_values_mut_in(s: String) {
    let mut m = HashMap::new();
    m.insert("k", "v".to_string());
    for v in m.values_mut() {
        *v = s.clone();
    }
    sink_str(m["k"].clone()); // @sink(map-param-values-mut)
}

pub fn param_values_mut() {
    param_values_mut_in(source_str()); // @source(map-param-values-mut)
}
