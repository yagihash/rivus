use crate::{sink, source};
use std::collections::HashMap;

// `HashMap::from` of an array of pairs reached through a type alias or a type parameter: the type of the argument in the IR may
// not begin with `[(` (isPairArray of internal/taint/state_notes.go), so the pairs are not read as the entries of the map.

type Pairs = [(&'static str, String); 1];

pub fn plain() {
    let m = HashMap::from([("k", source())]); // @source(pair-plain)
    sink(m.get("k").unwrap()); // @sink(pair-plain)
}

pub fn through_alias() {
    let pairs: Pairs = [("k", source())]; // @source(pair-alias)
    let m = HashMap::from(pairs);
    sink(m.get("k").unwrap()); // @sink(pair-alias)
}

fn build<A: Into<HashMap<&'static str, String>>>(a: A) -> HashMap<&'static str, String> {
    a.into()
}

pub fn through_param() {
    let m = build([("k", source())]); // @source(pair-param)
    sink(m.get("k").unwrap()); // @sink(pair-param)
}

pub fn control() {
    let m = HashMap::from([("k", "v")]);
    let _ = source();
    sink(m.get("k").unwrap()); // @sink(none)
}
