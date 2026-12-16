// A map made of pairs whose keys are constants (`BTreeMap::from([("a", x), ("b", y)])`, `HashMap::from([..])` and `.collect()` of
// an array of such pairs) holds each value in the cell of its key, as `insert` does (map_keys.rs): a lookup by the key reads that
// value and not the others. A pair whose key is not a constant is any key (map_from_pairs.rs). A function whose name ends in
// `_clean` is the control.
use crate::{sink, sink_str, source, source_str};
use std::collections::{BTreeMap, HashMap};

pub fn btree_get_same() {
    let m = BTreeMap::from([("a", source()), ("b", 20)]); // @source(pk-btree-get-same)
    let want = "a";
    let mut out = 30;
    if let Some(v) = m.get(want) {
        out = v.clone();
    }
    sink(out); // @sink(pk-btree-get-same)
}

pub fn btree_get_other_clean() {
    let m = BTreeMap::from([("a", source()), ("b", 20)]);
    let want = "b";
    let mut out = 30;
    if let Some(v) = m.get(want) {
        out = v.clone();
    }
    sink(out); // @sink(none)
}

pub fn btree_string_get_same() {
    let m = BTreeMap::from([("a", source_str()), ("b", "c20".to_string())]); // @source(pk-btree-str-same)
    let mut out = "c30".to_string();
    if let Some(v) = m.get("a") {
        out = v.clone();
    }
    sink_str(out); // @sink(pk-btree-str-same)
}

pub fn btree_string_get_other_clean() {
    let m = BTreeMap::from([("a", source_str()), ("b", "c20".to_string())]);
    let mut out = "c30".to_string();
    if let Some(v) = m.get("b") {
        out = v.clone();
    }
    sink_str(out); // @sink(none)
}

pub fn hash_index_same() {
    let m = HashMap::from([("a", source()), ("b", 20)]); // @source(pk-hash-index-same)
    sink(m["a"]); // @sink(pk-hash-index-same)
}

pub fn hash_index_other_clean() {
    let m = HashMap::from([("a", source()), ("b", 20)]);
    sink(m["b"]); // @sink(none)
}

pub fn collect_get_same() {
    let m: HashMap<&str, i64> = [("a", source()), ("b", 20)].into_iter().collect(); // @source(pk-collect-same)
    sink(m["a"]); // @sink(pk-collect-same)
}

pub fn collect_get_other_clean() {
    let m: HashMap<&str, i64> = [("a", source()), ("b", 20)].into_iter().collect();
    sink(m["b"]); // @sink(none)
}
