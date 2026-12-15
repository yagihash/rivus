// @cell(F/cont/ptr-iter-enumerate)
// @shape: a `&mut` taken from `iter_mut().enumerate()` (a pair of an index and the `&mut`, or of an index and a key-value pair), and a field written through it, is read from the container again; an adapter that passes elements on unchanged (`skip`, `filter`, ...) after `enumerate` carries the alias on
use std::collections::HashMap;
use zoo_mark as m;

pub fn register() {
    m::case("F/cont/ptr-iter-enumerate/vuln", vuln);
    m::case("F/cont/ptr-iter-enumerate/vuln2", vuln2);
    m::case("F/cont/ptr-iter-enumerate/vuln3", vuln3);
    m::case("F/cont/ptr-iter-enumerate/vuln4", vuln4);
    m::case("F/cont/ptr-iter-enumerate/vuln5", vuln5);
    m::case("F/cont/ptr-iter-enumerate/vuln6", vuln6);
    m::case("F/cont/ptr-iter-enumerate/vuln7", vuln7);
    m::case("F/cont/ptr-iter-enumerate/decoy", decoy);
    m::case("F/cont/ptr-iter-enumerate/fixed", fixed);
}

struct Boxed {
    v: String,
}

fn list() -> Vec<Boxed> {
    vec![Boxed { v: String::new() }]
}

fn table() -> HashMap<String, Boxed> {
    let mut t = HashMap::new();
    t.insert("a".to_string(), Boxed { v: String::new() });
    t
}

fn vuln() { // @vuln
    let mut l = list();
    for (_, p) in l.iter_mut().enumerate() {
        p.v = m::src("cont-ptr-iter-enumerate-vuln"); // @source(cont-ptr-iter-enumerate-vuln)
    }
    m::sink_cmd(&l[0].v); // @sink(cont-ptr-iter-enumerate-vuln)
}

fn vuln2() { // @vuln
    let mut t = table();
    for (_, (_, p)) in t.iter_mut().enumerate() {
        p.v = m::src("cont-ptr-iter-enumerate-vuln2"); // @source(cont-ptr-iter-enumerate-vuln2)
    }
    m::sink_cmd(&t["a"].v); // @sink(cont-ptr-iter-enumerate-vuln2)
}

fn vuln3() { // @vuln
    let mut l = list();
    for (_, p) in l.iter_mut().enumerate().skip(0) {
        p.v = m::src("cont-ptr-iter-enumerate-vuln3"); // @source(cont-ptr-iter-enumerate-vuln3)
    }
    m::sink_cmd(&l[0].v); // @sink(cont-ptr-iter-enumerate-vuln3)
}

fn vuln4() { // @vuln
    let mut l = list();
    for (_, p) in l.iter_mut().enumerate().filter(|(i, _)| *i == 0) {
        p.v = m::src("cont-ptr-iter-enumerate-vuln4"); // @source(cont-ptr-iter-enumerate-vuln4)
    }
    m::sink_cmd(&l[0].v); // @sink(cont-ptr-iter-enumerate-vuln4)
}

fn vuln5() { // @vuln
    let mut l = list();
    for (_, p) in l.iter_mut().by_ref().enumerate() {
        p.v = m::src("cont-ptr-iter-enumerate-vuln5"); // @source(cont-ptr-iter-enumerate-vuln5)
    }
    m::sink_cmd(&l[0].v); // @sink(cont-ptr-iter-enumerate-vuln5)
}

fn vuln6() { // @vuln
    let mut l = list();
    for p in l.iter_mut().step_by(2) {
        p.v = m::src("cont-ptr-iter-enumerate-vuln6"); // @source(cont-ptr-iter-enumerate-vuln6)
    }
    m::sink_cmd(&l[0].v); // @sink(cont-ptr-iter-enumerate-vuln6)
}

fn vuln7() { // @vuln
    let mut l = list();
    for (_, p) in l.iter_mut().enumerate().step_by(2) {
        p.v = m::src("cont-ptr-iter-enumerate-vuln7"); // @source(cont-ptr-iter-enumerate-vuln7)
    }
    m::sink_cmd(&l[0].v); // @sink(cont-ptr-iter-enumerate-vuln7)
}

fn fixed() { // @fixed
    let mut l = list();
    for (_, p) in l.iter_mut().enumerate() {
        p.v = m::clean_cmd(&m::src("cont-ptr-iter-enumerate-fixed"));
    }
    let mut t = table();
    for (_, (_, p)) in t.iter_mut().enumerate() {
        p.v = m::clean_cmd(&m::src("cont-ptr-iter-enumerate-fixed2"));
    }
    m::sink_cmd(&l[0].v); // @sink(none)
    m::sink_cmd(&t["a"].v); // @sink(none)
}

fn decoy() { // @decoy
    let mut l = list();
    let u = list();
    for (_, p) in l.iter_mut().enumerate() {
        p.v = m::src("cont-ptr-iter-enumerate-decoy"); // @source(cont-ptr-iter-enumerate-decoy)
    }
    m::sink_cmd(&u[0].v); // @sink(none)
    m::sink_sql(&l[0].v); // @sink(cont-ptr-iter-enumerate-decoy)
    let mut t = table();
    let u2 = table();
    for (_, (_, p)) in t.iter_mut().enumerate() {
        p.v = m::src("cont-ptr-iter-enumerate-decoy2"); // @source(cont-ptr-iter-enumerate-decoy2)
    }
    m::sink_cmd(&u2["a"].v); // @sink(none)
    m::sink_sql(&t["a"].v); // @sink(cont-ptr-iter-enumerate-decoy2)
    let mut l3 = list();
    let u3 = list();
    for (_, p) in l3.iter_mut().enumerate().filter(|(i, _)| *i == 0) {
        p.v = m::src("cont-ptr-iter-enumerate-decoy3"); // @source(cont-ptr-iter-enumerate-decoy3)
    }
    m::sink_cmd(&u3[0].v); // @sink(none)
    m::sink_sql(&l3[0].v); // @sink(cont-ptr-iter-enumerate-decoy3)
    let mut l4 = list();
    let u4 = list();
    for (_, p) in l4.iter_mut().by_ref().enumerate() {
        p.v = m::src("cont-ptr-iter-enumerate-decoy4"); // @source(cont-ptr-iter-enumerate-decoy4)
    }
    m::sink_cmd(&u4[0].v); // @sink(none)
    m::sink_sql(&l4[0].v); // @sink(cont-ptr-iter-enumerate-decoy4)
    let mut l2 = list();
    let u2 = list();
    for (_, p) in l2.iter_mut().enumerate().step_by(2) {
        p.v = m::src("cont-ptr-iter-enumerate-decoy5"); // @source(cont-ptr-iter-enumerate-decoy5)
    }
    m::sink_cmd(&u2[0].v); // @sink(none)
    m::sink_sql(&l2[0].v); // @sink(cont-ptr-iter-enumerate-decoy5)
    let mut l6 = list();
    let u6 = list();
    for p in l6.iter_mut().step_by(2) {
        p.v = m::src("cont-ptr-iter-enumerate-decoy6"); // @source(cont-ptr-iter-enumerate-decoy6)
    }
    m::sink_cmd(&u6[0].v); // @sink(none)
    m::sink_sql(&l6[0].v); // @sink(cont-ptr-iter-enumerate-decoy6)
}
