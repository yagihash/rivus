// @cell(F/cont/ptr-iter-pairmap)
// @shape: a map whose values are pairs, walked by `iter_mut` and written in one field of the pair through the pattern, reaches only that field of the value: the other field of the same map and both fields of another map stay silent
use std::collections::HashMap;
use zoo_mark as m;

pub fn register() {
    m::case("F/cont/ptr-iter-pairmap/vuln", vuln);
    m::case("F/cont/ptr-iter-pairmap/decoy", decoy);
    m::case("F/cont/ptr-iter-pairmap/fixed", fixed);
}

fn table() -> HashMap<String, (String, String)> {
    let mut t = HashMap::new();
    t.insert("k".to_string(), (String::new(), String::new()));
    t
}

fn vuln() { // @vuln
    let mut t = table();
    for (_, (_, b)) in t.iter_mut() {
        *b = m::src("cont-ptr-iter-pairmap-vuln"); // @source(cont-ptr-iter-pairmap-vuln)
    }
    m::sink_cmd(&t["k"].1); // @sink(cont-ptr-iter-pairmap-vuln)
}

fn decoy() { // @decoy
    let mut t = table();
    let u = table();
    for (_, (_, b)) in t.iter_mut() {
        *b = m::src("cont-ptr-iter-pairmap-decoy"); // @source(cont-ptr-iter-pairmap-decoy)
    }
    m::sink_sql(&t["k"].1); // @sink(cont-ptr-iter-pairmap-decoy)
    m::sink_cmd(&u["k"].1); // @sink(none)
    m::sink_cmd(&u["k"].0); // @sink(none)
    m::sink_cmd(&t["k"].0); // @sink(none)
}

fn fixed() { // @fixed
    let mut t = table();
    for (_, (_, b)) in t.iter_mut() {
        *b = m::clean_cmd(&m::src("cont-ptr-iter-pairmap-fixed"));
    }
    m::sink_cmd(&t["k"].1); // @sink(none)
}
