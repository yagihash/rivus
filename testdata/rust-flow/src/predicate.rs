// A value that the predicate of a search only compares with is no part of what the search gives back: the closure returns a
// `bool`, so what it captured does not flow to the element that is found. A function whose name ends in `_clean` is the
// control. `any`, `all` and `is_some_and` are not like `find` and `filter`: their result is the `bool` of the closure, so what
// it captured is part of the result.
use crate::{sink, sink_bool, source};

pub fn find_element() {
    let es = vec![(source(), 1)]; // @source(predicate-find)
    let hit = es.iter().find(|e| e.1 != 0).unwrap();
    sink(hit.0.clone()); // @sink(predicate-find)
}

pub fn find_compares_clean() {
    let q = source();
    let es = vec![(20, 30), (30, 20)];
    let hit = es.iter().find(|e| e.0 != q).unwrap();
    sink(hit.1.clone()); // @sink(none)
}

pub fn filter_element() {
    let es = vec![(source(), 1)]; // @source(predicate-filter)
    let hits: Vec<_> = es.iter().filter(|e| e.1 != 0).collect();
    sink(hits[0].0.clone()); // @sink(predicate-filter)
}

pub fn filter_compares_clean() {
    let q = source();
    let es = vec![(20, 30), (30, 20)];
    let hits: Vec<_> = es.iter().filter(|e| e.0 != q).collect();
    sink(hits[0].1.clone()); // @sink(none)
}

pub fn any_compares() {
    let q = source(); // @source(predicate-any)
    let es = vec![20, 30];
    sink_bool(es.iter().any(|e| *e == q)); // @sink(predicate-any)
}

pub fn all_compares() {
    let q = source(); // @source(predicate-all)
    let es = vec![20, 30];
    sink_bool(es.iter().all(|e| *e == q)); // @sink(predicate-all)
}

pub fn is_some_and_compares() {
    let q = source(); // @source(predicate-is-some-and)
    let o = Some(20);
    sink_bool(o.is_some_and(|e| e == q)); // @sink(predicate-is-some-and)
}
