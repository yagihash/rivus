// A `static` (global) reached through a function that returns its address (`&SLOT`): a store through the returned pointer
// is a store into the `static`, because the summary of the function says that its result is the variable (`slot-fn`), so the
// other function that reads the variable sees it. A function that stores a constant through the same kind of address is the
// control (`ctl`). `OnceLock::get_or_init` of a `static` (the shape of `targets()` of `parseable.rs`) is found through the
// model, which makes the result an alias of the cell of the `static` (`slot-once`).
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
    *slot().write().unwrap() = Some(source()); // @source(slot-fn)
}

pub fn slot_use() {
    if let Some(s) = slot().read().unwrap().clone() {
        sink(&s); // @sink(slot-fn)
    }
}

// the control: a value that is not from a source goes in through the same kind of function
static CTL: RwLock<Option<String>> = RwLock::new(None);

fn ctl() -> &'static RwLock<Option<String>> {
    &CTL
}

pub fn ctl_store() {
    *ctl().write().unwrap() = Some(String::from("fixed"));
}

pub fn ctl_use() {
    if let Some(s) = ctl().read().unwrap().clone() {
        sink(&s); // @sink(none)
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
