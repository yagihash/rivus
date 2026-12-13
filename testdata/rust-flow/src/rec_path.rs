// A struct that goes through a function that returns its parameter: the field that holds the source is read (flows), and the other
// field is read (no flow).
use crate::{sink, source};

pub struct Rec {
    pub name: i64,
    pub tag: i64,
}

fn id(r: Rec) -> Rec {
    r
}

pub fn id_name() {
    let r = id(Rec { name: source(), tag: 0 }); // @source(id-name)
    sink(r.name); // @sink(id-name)
}

pub fn id_other() {
    let r = id(Rec { name: source(), tag: 0 });
    sink(r.tag); // @sink(none)
}
