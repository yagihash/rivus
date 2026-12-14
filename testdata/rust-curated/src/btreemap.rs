use crate::{sink, source};
use std::collections::BTreeMap;

// The entry that first_key_value, last_key_value, pop_first and pop_last return is an Option of a tuple (key, value): the
// key and the value are read apart, so that a value put into the map is not found in the key and a key not in the value.

pub fn insert_get() {
    let mut m = BTreeMap::new();
    m.insert("k", source()); // @source(btree-get)
    sink(m.get("k").unwrap()); // @sink(btree-get)
}

pub fn first_value() {
    let mut m = BTreeMap::new();
    m.insert("k", source()); // @source(btree-first-val)
    if let Some((_, v)) = m.first_key_value() {
        sink(v); // @sink(btree-first-val)
    }
}

pub fn first_other() {
    let mut m = BTreeMap::new();
    m.insert("k", source());
    if let Some((k, _)) = m.first_key_value() {
        sink(k); // @sink(none)
    }
}

pub fn first_key() {
    let mut m = BTreeMap::new();
    m.insert(source(), "v"); // @source(btree-first-key)
    if let Some((k, _)) = m.first_key_value() {
        sink(k); // @sink(btree-first-key)
    }
}

pub fn last_value() {
    let mut m = BTreeMap::new();
    m.insert("k", source()); // @source(btree-last-val)
    if let Some((_, v)) = m.last_key_value() {
        sink(v); // @sink(btree-last-val)
    }
}

pub fn pop_first_other() {
    let mut m = BTreeMap::new();
    m.insert(source(), "v");
    if let Some((_, v)) = m.pop_first() {
        sink(&v.to_string()); // @sink(none)
    }
}

pub fn pop_last_value() {
    let mut m = BTreeMap::new();
    m.insert("k", source()); // @source(btree-pop-last-val)
    if let Some((_, v)) = m.pop_last() {
        sink(&v); // @sink(btree-pop-last-val)
    }
}

pub fn pop_last_other() {
    let mut m = BTreeMap::new();
    m.insert("k", source());
    if let Some((k, _)) = m.pop_last() {
        sink(k); // @sink(none)
    }
}

pub fn remove_value() {
    let mut m = BTreeMap::new();
    m.insert("k", source()); // @source(btree-remove-val)
    sink(&m.remove("k").unwrap()); // @sink(btree-remove-val)
}

pub fn remove_other() {
    let mut m = BTreeMap::new();
    m.insert("k", source());
    m.insert("j", String::new());
    sink(&m.remove("j").unwrap()); // @sink(none)
}

pub fn iter_values_keys() {
    let mut m = BTreeMap::new();
    m.insert("k", source()); // @source(btree-values)
    for v in m.values() {
        sink(v); // @sink(btree-values)
    }
    for k in m.keys() {
        sink(k); // @sink(none)
    }
    for (_, v) in m.iter() {
        sink(v); // @sink(btree-values)
    }
}
