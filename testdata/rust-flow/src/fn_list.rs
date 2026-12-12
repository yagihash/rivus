// A function that calls a closure from a list it is given. The function values that a callee is analysed with (funcspec.go) are
// Dart's only: the flow through the list is found as for any call through a value.
use crate::{sink, source};

fn run_first(fs: &[Box<dyn Fn(i64) -> i64>], x: i64) -> i64 {
    fs[0](x)
}

pub fn through_list() {
    let x = source(); // @source(fn-list)
    let fs: Vec<Box<dyn Fn(i64) -> i64>> = vec![Box::new(|v| v + 1)];
    sink(run_first(&fs, x)); // @sink(fn-list)
}
