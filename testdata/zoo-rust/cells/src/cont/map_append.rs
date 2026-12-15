// @cell(F/cont/map-append)
// @shape: `BTreeMap::append` moves the entries of the other map into this one: a value stored in the other map is read from this one, and a third map is not touched
use std::collections::BTreeMap;
use zoo_mark as m;

pub fn register() {
    m::case("F/cont/map-append/vuln", vuln);
    m::case("F/cont/map-append/fixed", fixed);
    m::case("F/cont/map-append/decoy", decoy);
}

fn vuln() { // @vuln
    let mut dst: BTreeMap<String, String> = BTreeMap::new();
    let mut other: BTreeMap<String, String> = BTreeMap::new();
    other.insert("a".to_string(), m::src("cont-map-append-vuln")); // @source(cont-map-append-vuln)
    dst.append(&mut other);
    m::sink_cmd(&dst["a"]); // @sink(cont-map-append-vuln)
}

fn fixed() { // @fixed
    let mut dst: BTreeMap<String, String> = BTreeMap::new();
    let mut other: BTreeMap<String, String> = BTreeMap::new();
    other.insert("a".to_string(), m::clean_cmd(&m::src("cont-map-append-fixed")));
    dst.append(&mut other);
    m::sink_cmd(&dst["a"]); // @sink(none)
}

fn decoy() { // @decoy
    let mut dst: BTreeMap<String, String> = BTreeMap::new();
    let mut other: BTreeMap<String, String> = BTreeMap::new();
    let mut third: BTreeMap<String, String> = BTreeMap::new();
    third.insert("a".to_string(), "constant".to_string());
    other.insert("a".to_string(), m::src("cont-map-append-decoy")); // @source(cont-map-append-decoy)
    dst.append(&mut other);
    m::sink_cmd(&third["a"]); // @sink(none) @nosink(cont-map-append-decoy)
    m::sink_sql(&dst["a"]); // @sink(cont-map-append-decoy)
}
