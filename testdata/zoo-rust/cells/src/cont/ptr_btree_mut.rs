// @cell(F/cont/ptr-btree-mut)
// @shape: a `&mut` taken out of a BTreeMap (`values_mut`, `get_mut`; `iter_mut` and `&mut` of the map too), and a field written through it, is read from the map again
use std::collections::BTreeMap;
use zoo_mark as m;

pub fn register() {
    m::case("F/cont/ptr-btree-mut/vuln", vuln);
    m::case("F/cont/ptr-btree-mut/vuln2", vuln2);
    m::case("F/cont/ptr-btree-mut/vuln3", vuln3);
    m::case("F/cont/ptr-btree-mut/vuln4", vuln4);
    m::case("F/cont/ptr-btree-mut/fixed", fixed);
    m::case("F/cont/ptr-btree-mut/decoy", decoy);
}

struct Boxed {
    v: String,
}

fn table() -> BTreeMap<String, Boxed> {
    let mut t = BTreeMap::new();
    t.insert("a".to_string(), Boxed { v: String::new() });
    t
}

fn vuln() { // @vuln
    let mut t = table();
    for p in t.values_mut() {
        p.v = m::src("cont-ptr-btree-mut-vuln"); // @source(cont-ptr-btree-mut-vuln)
    }
    m::sink_cmd(&t["a"].v); // @sink(cont-ptr-btree-mut-vuln)
}

fn vuln2() { // @vuln
    let mut t = table();
    let p = t.get_mut("a").unwrap();
    p.v = m::src("cont-ptr-btree-mut-vuln2"); // @source(cont-ptr-btree-mut-vuln2)
    m::sink_cmd(&t["a"].v); // @sink(cont-ptr-btree-mut-vuln2)
}

fn vuln3() { // @vuln
    let mut t = table();
    for (_, p) in t.iter_mut() {
        p.v = m::src("cont-ptr-btree-mut-vuln3"); // @source(cont-ptr-btree-mut-vuln3)
    }
    m::sink_cmd(&t["a"].v); // @sink(cont-ptr-btree-mut-vuln3)
}

fn vuln4() { // @vuln
    let mut t = table();
    for (_, p) in &mut t {
        p.v = m::src("cont-ptr-btree-mut-vuln4"); // @source(cont-ptr-btree-mut-vuln4)
    }
    m::sink_cmd(&t["a"].v); // @sink(cont-ptr-btree-mut-vuln4)
}

fn fixed() { // @fixed
    let mut t = table();
    for p in t.values_mut() {
        p.v = m::clean_cmd(&m::src("cont-ptr-btree-mut-fixed"));
    }
    for (_, p) in t.iter_mut() {
        p.v = m::clean_cmd(&m::src("cont-ptr-btree-mut-fixed2"));
    }
    for (_, p) in &mut t {
        p.v = m::clean_cmd(&m::src("cont-ptr-btree-mut-fixed3"));
    }
    m::sink_cmd(&t["a"].v); // @sink(none)
}

fn decoy() { // @decoy
    let mut t = table();
    let u = table();
    for p in t.values_mut() {
        p.v = m::src("cont-ptr-btree-mut-decoy"); // @source(cont-ptr-btree-mut-decoy)
    }
    m::sink_cmd(&u["a"].v); // @sink(none)
    m::sink_sql(&t["a"].v); // @sink(cont-ptr-btree-mut-decoy)
    let mut t2 = table();
    let u2 = table();
    for (_, p) in t2.iter_mut() {
        p.v = m::src("cont-ptr-btree-mut-decoy2"); // @source(cont-ptr-btree-mut-decoy2)
    }
    m::sink_cmd(&u2["a"].v); // @sink(none)
    m::sink_sql(&t2["a"].v); // @sink(cont-ptr-btree-mut-decoy2)
}
