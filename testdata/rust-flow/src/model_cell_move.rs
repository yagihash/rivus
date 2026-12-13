// What a model writes into a cell of a container through `&mut` (`cell_put`, `arg1 -> arg0[]` in rules.yaml) is still in the container after the container is moved: read through the new owner, taken apart by a `for`, or turned into an iterator.
use crate::{sink_str, source_str};

// The body is empty: the model of rules.yaml is what carries the value.
pub fn cell_put(_m: &mut Vec<String>, _v: String) {}

pub fn cell_then_move_iter() {
    let mut m: Vec<String> = Vec::new();
    cell_put(&mut m, source_str()); // @source(cell-move-iter)
    let m2 = m;
    for v in m2.iter() {
        sink_str(v.clone()); // @sink(cell-move-iter)
    }
}

pub fn cell_then_for_moved() {
    let mut m: Vec<String> = Vec::new();
    cell_put(&mut m, source_str()); // @source(cell-move-for)
    for v in m {
        sink_str(v); // @sink(cell-move-for)
    }
}

pub fn cell_then_move_into_iter() {
    let mut m: Vec<String> = Vec::new();
    cell_put(&mut m, source_str()); // @source(cell-move-into)
    let m2 = m;
    for v in m2.into_iter() {
        sink_str(v); // @sink(cell-move-into)
    }
}

pub fn cell_then_assigned() {
    let mut m: Vec<String> = Vec::new();
    cell_put(&mut m, source_str()); // @source(cell-move-assign)
    let mut m2: Vec<String> = Vec::new();
    m2 = m;
    sink_str(m2[0].clone()); // @sink(cell-move-assign)
}

// Controls: nothing tainted was put, so nothing reaches the sink after the move.
pub fn cell_clean_then_move_iter() {
    let mut m: Vec<String> = Vec::new();
    cell_put(&mut m, String::from("a"));
    let m2 = m;
    for v in m2.iter() {
        sink_str(v.clone()); // @sink(none)
    }
}

pub fn cell_clean_then_for_moved() {
    let mut m: Vec<String> = Vec::new();
    cell_put(&mut m, String::from("a"));
    for v in m {
        sink_str(v); // @sink(none)
    }
}
