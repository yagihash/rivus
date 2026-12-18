// A map made of pairs (k, v): `HashMap::from([(k, v)])`, `BTreeMap::from([(k, v)])` and `.collect()` of a sequence of pairs. Where
// the key is not a constant (or the sequence is not an array literal) the key and the value are not told apart, so a tainted pair
// taints the whole map and a read of a key or of a value finds it, with the container_element_imprecision note. A pair of an array
// literal whose key is a constant has its value in the cell of the key, as `insert` puts it (map_pairs_keys.rs).
use crate::{sink, sink_str, source, source_str};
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

// the key of a pair is a constant (map_pairs_keys.rs): the value is in the cell of the key, as `insert` puts it, and not in the keys
pub fn hash_from_value_keys_clean() {
    let m = HashMap::from([(1, source())]);
    sink(*m.keys().next().unwrap()); // @sink(none)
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

// `HashMap::from(m)` of a map is the identity conversion: it makes no map of pairs, so the keys of the map stay apart (no note)
pub fn from_map_identity_other_clean() {
    let mut m = HashMap::new();
    m.insert("k", source_str());
    m.insert("j", "v".to_string());
    let n = HashMap::from(m);
    sink_str(n["j"].clone()); // @sink(none)
}

pub fn from_map_identity_same() {
    let mut m = HashMap::new();
    m.insert("k", source_str()); // @source(pairs-from-map-identity)
    let n = HashMap::from(m);
    sink_str(n["k"].clone()); // @sink(pairs-from-map-identity)
}

// the key of the pair is not a constant, so there is no cell of a constant key to hold the value: the flow of the iterator's root must
// stay (it is dropped only where the element's cell carries it), and the value is found in the whole map with the note
pub fn collect_nonconst_key_value(k: i64) {
    let m: HashMap<i64, i64> = [(k, source())].into_iter().collect(); // @source(pairs-collect-nonconst)
    sink(*m.values().next().unwrap()); // @sink(pairs-collect-nonconst)
}

pub fn from_nonconst_key_value(k: i64) {
    let m = HashMap::from([(k, source())]); // @source(pairs-from-nonconst)
    sink(*m.values().next().unwrap()); // @sink(pairs-from-nonconst)
}
