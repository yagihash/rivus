// A map made of pairs (k, v): `HashMap::from([(k, v)])`, `BTreeMap::from([(k, v)])` and `.collect()` of a sequence of pairs. The
// key and the value are not told apart, so a tainted pair taints the whole map and a read of a key or of a value finds it, with the
// container_element_imprecision note.
use crate::{sink, source};
use std::collections::{BTreeMap, HashMap};
use std::iter::FromIterator;

pub fn btree_from_value() {
    let m = BTreeMap::from([(1, source())]); // @source(pairs-btree-from-value)
    sink(*m.values().next().unwrap()); // @sink(pairs-btree-from-value)
}

pub fn btree_from_key() {
    let m = BTreeMap::from([(source(), 1)]); // @source(pairs-btree-from-key)
    sink(*m.keys().next().unwrap()); // @sink(pairs-btree-from-key)
}

pub fn btree_from_key_value_read() {
    let m = BTreeMap::from([(source(), 1)]); // @source(pairs-btree-from-key-v)
    sink(*m.values().next().unwrap()); // @sink(pairs-btree-from-key-v)
}

pub fn hash_from_value_keys() {
    let m = HashMap::from([(1, source())]); // @source(pairs-hash-from-value-k)
    sink(*m.keys().next().unwrap()); // @sink(pairs-hash-from-value-k)
}

pub fn hash_from_key() {
    let m = HashMap::from([(source(), 1)]); // @source(pairs-hash-from-key)
    sink(*m.keys().next().unwrap()); // @sink(pairs-hash-from-key)
}

pub fn collect_hash_value() {
    let v = vec![(1, source())]; // @source(pairs-collect-hash-value)
    let m: HashMap<i64, i64> = v.into_iter().collect();
    sink(*m.values().next().unwrap()); // @sink(pairs-collect-hash-value)
}

pub fn collect_hash_key() {
    let v = vec![(source(), 1)]; // @source(pairs-collect-hash-key)
    let m: HashMap<i64, i64> = v.into_iter().collect();
    sink(*m.keys().next().unwrap()); // @sink(pairs-collect-hash-key)
}

pub fn collect_btree_value() {
    let v = vec![(1, source())]; // @source(pairs-collect-btree-value)
    let m = v.into_iter().collect::<BTreeMap<_, _>>();
    sink(*m.values().next().unwrap()); // @sink(pairs-collect-btree-value)
}

pub fn collect_btree_key() {
    let v = [(source(), 1)]; // @source(pairs-collect-btree-key)
    let m = v.into_iter().collect::<BTreeMap<_, _>>();
    sink(*m.keys().next().unwrap()); // @sink(pairs-collect-btree-key)
}

pub fn collect_btree_key_value_read() {
    let v = [(source(), 1)]; // @source(pairs-collect-btree-key-v)
    let m = v.into_iter().collect::<BTreeMap<_, _>>();
    sink(*m.values().next().unwrap()); // @sink(pairs-collect-btree-key-v)
}

pub fn collect_hash_value_get() {
    let v = vec![(1, source())]; // @source(pairs-collect-hash-get)
    let m: HashMap<i64, i64> = v.into_iter().collect();
    sink(m[&1]); // @sink(pairs-collect-hash-get)
}

pub fn collect_hash_clean() {
    let v = vec![(1, 2)];
    let m: HashMap<i64, i64> = v.into_iter().collect();
    sink(*m.values().next().unwrap()); // @sink(none)
}

pub fn from_iter_value() {
    let m: HashMap<i64, i64> = HashMap::from_iter(vec![(1, source())]); // @source(pairs-from-iter)
    sink(*m.values().next().unwrap()); // @sink(pairs-from-iter)
}
