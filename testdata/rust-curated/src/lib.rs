pub mod across;
pub mod btreemap;
pub mod callbacks;
pub mod capture;
pub mod errors;
pub mod fnlist;
pub mod fnself;
pub mod fnvalues;
pub mod globalptr;
pub mod helpers;
pub mod iters;
pub mod modelled;
pub mod narrow;
pub mod narrow_async;
pub mod nesting;
pub mod pairarray;
pub mod parseable;
pub mod pass_closure;
pub mod shared_ctx;
pub mod spelling;
pub mod structs;

// The source and the sink of the benchmark.
pub fn source() -> String {
    String::from("x")
}

pub fn sink(_s: &str) {}
