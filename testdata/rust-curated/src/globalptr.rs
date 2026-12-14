// A `static` (global) reached through a function that returns its address (`&SLOT`): a store through the returned pointer
// is a store into the cell of the caller, not into the `static`, so the other function that reads the variable does not
// see it (`slot_fn`). The shape of `targets()` of `parseable.rs` (`OnceLock::get_or_init` returns the reference) is found: the
// model makes the result an alias of the cell of the `static` (`slot_once`).
use crate::{sink, source};
use std::collections::HashMap;
use std::sync::{OnceLock, RwLock};

static DIRECT: RwLock<Option<String>> = RwLock::new(None);

pub fn direct_store() {
    *DIRECT.write().unwrap() = Some(source()); // @source(slot-direct)
}

pub fn direct_use() {
    if let Some(s) = DIRECT.read().unwrap().clone() {
        sink(&s); // @sink(slot-direct)
    }
}

// the same, but the variable is reached through a function
static SLOT: RwLock<Option<String>> = RwLock::new(None);

fn slot() -> &'static RwLock<Option<String>> {
    &SLOT
}

pub fn slot_store() {
    *slot().write().unwrap() = Some(source()); // @source(slot-fn) @miss(silent)
}

pub fn slot_use() {
    if let Some(s) = slot().read().unwrap().clone() {
        sink(&s); // @sink(slot-fn)
    }
}

// the same, through `OnceLock::get_or_init` of a static (the model says that the result is the cell of the static)
static MAP: OnceLock<RwLock<HashMap<String, String>>> = OnceLock::new();

pub fn once_store() {
    MAP.get_or_init(|| RwLock::new(HashMap::new())).write().unwrap().insert(String::new(), source()); // @source(slot-once)
}

pub fn once_use() {
    let all: Vec<String> = MAP.get_or_init(|| RwLock::new(HashMap::new())).read().unwrap().values().cloned().collect();
    for s in all {
        sink(&s); // @sink(slot-once)
    }
}
