// @cell(F/cont/ptr-iter-mutref)
// @shape: a `for` loop over a `&mut` of a mutable iterator (`iter_mut().by_ref()`, `it.by_ref()`, `&mut it`; slice, HashMap, BTreeMap, VecDeque) hands out `&mut` to the elements of the container, so a field written through it is read from the container again
use std::collections::{BTreeMap, HashMap, VecDeque};
use zoo_mark as m;

pub fn register() {
    m::case("F/cont/ptr-iter-mutref/vuln", vuln);
    m::case("F/cont/ptr-iter-mutref/vuln2", vuln2);
    m::case("F/cont/ptr-iter-mutref/vuln3", vuln3);
    m::case("F/cont/ptr-iter-mutref/vuln4", vuln4);
    m::case("F/cont/ptr-iter-mutref/vuln5", vuln5);
    m::case("F/cont/ptr-iter-mutref/vuln6", vuln6);
    m::case("F/cont/ptr-iter-mutref/vuln7", vuln7);
    m::case("F/cont/ptr-iter-mutref/vuln8", vuln8);
    m::case("F/cont/ptr-iter-mutref/decoy", decoy);
    m::case("F/cont/ptr-iter-mutref/fixed", fixed);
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

fn btable() -> BTreeMap<String, Boxed> {
    let mut t = BTreeMap::new();
    t.insert("a".to_string(), Boxed { v: String::new() });
    t
}

fn deque() -> VecDeque<Boxed> {
    let mut d = VecDeque::new();
    d.push_back(Boxed { v: String::new() });
    d
}

fn vuln() { // @vuln
    let mut c = list();
    for p in c.iter_mut().by_ref() {
        p.v = m::src("cont-ptr-iter-mutref-vuln1"); // @source(cont-ptr-iter-mutref-vuln1)
    }
    m::sink_cmd(&c[0].v); // @sink(cont-ptr-iter-mutref-vuln1)
}

fn vuln2() { // @vuln
    let mut c = list();
    let mut it = c.iter_mut();
    for p in it.by_ref() {
        p.v = m::src("cont-ptr-iter-mutref-vuln2"); // @source(cont-ptr-iter-mutref-vuln2)
    }
    m::sink_cmd(&c[0].v); // @sink(cont-ptr-iter-mutref-vuln2)
}

fn vuln3() { // @vuln
    let mut c = list();
    let mut it = c.iter_mut();
    for p in &mut it {
        p.v = m::src("cont-ptr-iter-mutref-vuln3"); // @source(cont-ptr-iter-mutref-vuln3)
    }
    m::sink_cmd(&c[0].v); // @sink(cont-ptr-iter-mutref-vuln3)
}

fn vuln4() { // @vuln
    let mut c = table();
    for p in c.values_mut().by_ref() {
        p.v = m::src("cont-ptr-iter-mutref-vuln4"); // @source(cont-ptr-iter-mutref-vuln4)
    }
    m::sink_cmd(&c["a"].v); // @sink(cont-ptr-iter-mutref-vuln4)
}

fn vuln5() { // @vuln
    let mut c = table();
    for (_, p) in c.iter_mut().by_ref() {
        p.v = m::src("cont-ptr-iter-mutref-vuln5"); // @source(cont-ptr-iter-mutref-vuln5)
    }
    m::sink_cmd(&c["a"].v); // @sink(cont-ptr-iter-mutref-vuln5)
}

fn vuln6() { // @vuln
    let mut c = deque();
    let mut it = c.iter_mut();
    for p in &mut it {
        p.v = m::src("cont-ptr-iter-mutref-vuln6"); // @source(cont-ptr-iter-mutref-vuln6)
    }
    m::sink_cmd(&c[0].v); // @sink(cont-ptr-iter-mutref-vuln6)
}

fn vuln7() { // @vuln
    let mut c = btable();
    let mut it = c.values_mut();
    for p in &mut it {
        p.v = m::src("cont-ptr-iter-mutref-vuln7"); // @source(cont-ptr-iter-mutref-vuln7)
    }
    m::sink_cmd(&c["a"].v); // @sink(cont-ptr-iter-mutref-vuln7)
}

fn vuln8() { // @vuln
    let mut c = btable();
    let mut it = c.iter_mut();
    for (_, p) in &mut it {
        p.v = m::src("cont-ptr-iter-mutref-vuln8"); // @source(cont-ptr-iter-mutref-vuln8)
    }
    m::sink_cmd(&c["a"].v); // @sink(cont-ptr-iter-mutref-vuln8)
}

fn fixed() { // @fixed
    {
        let mut c = list();
        for p in c.iter_mut().by_ref() {
            p.v = m::clean_cmd(&m::src("cont-ptr-iter-mutref-fixed1"));
        }
        m::sink_cmd(&c[0].v); // @sink(none)
    }
    {
        let mut c = list();
        let mut it = c.iter_mut();
        for p in it.by_ref() {
            p.v = m::clean_cmd(&m::src("cont-ptr-iter-mutref-fixed2"));
        }
        m::sink_cmd(&c[0].v); // @sink(none)
    }
    {
        let mut c = list();
        let mut it = c.iter_mut();
        for p in &mut it {
            p.v = m::clean_cmd(&m::src("cont-ptr-iter-mutref-fixed3"));
        }
        m::sink_cmd(&c[0].v); // @sink(none)
    }
    {
        let mut c = table();
        for p in c.values_mut().by_ref() {
            p.v = m::clean_cmd(&m::src("cont-ptr-iter-mutref-fixed4"));
        }
        m::sink_cmd(&c["a"].v); // @sink(none)
    }
    {
        let mut c = table();
        for (_, p) in c.iter_mut().by_ref() {
            p.v = m::clean_cmd(&m::src("cont-ptr-iter-mutref-fixed5"));
        }
        m::sink_cmd(&c["a"].v); // @sink(none)
    }
    {
        let mut c = deque();
        let mut it = c.iter_mut();
        for p in &mut it {
            p.v = m::clean_cmd(&m::src("cont-ptr-iter-mutref-fixed6"));
        }
        m::sink_cmd(&c[0].v); // @sink(none)
    }
    {
        let mut c = btable();
        let mut it = c.values_mut();
        for p in &mut it {
            p.v = m::clean_cmd(&m::src("cont-ptr-iter-mutref-fixed7"));
        }
        m::sink_cmd(&c["a"].v); // @sink(none)
    }
    {
        let mut c = btable();
        let mut it = c.iter_mut();
        for (_, p) in &mut it {
            p.v = m::clean_cmd(&m::src("cont-ptr-iter-mutref-fixed8"));
        }
        m::sink_cmd(&c["a"].v); // @sink(none)
    }
}

fn decoy() { // @decoy
    {
        let mut c = list();
        let u = list();
        for p in c.iter_mut().by_ref() {
            p.v = m::src("cont-ptr-iter-mutref-decoy1"); // @source(cont-ptr-iter-mutref-decoy1)
        }
        m::sink_cmd(&u[0].v); // @sink(none)
        m::sink_sql(&c[0].v); // @sink(cont-ptr-iter-mutref-decoy1)
    }
    {
        let mut c = list();
        let mut it = c.iter_mut();
        let u = list();
        for p in it.by_ref() {
            p.v = m::src("cont-ptr-iter-mutref-decoy2"); // @source(cont-ptr-iter-mutref-decoy2)
        }
        m::sink_cmd(&u[0].v); // @sink(none)
        m::sink_sql(&c[0].v); // @sink(cont-ptr-iter-mutref-decoy2)
    }
    {
        let mut c = list();
        let mut it = c.iter_mut();
        let u = list();
        for p in &mut it {
            p.v = m::src("cont-ptr-iter-mutref-decoy3"); // @source(cont-ptr-iter-mutref-decoy3)
        }
        m::sink_cmd(&u[0].v); // @sink(none)
        m::sink_sql(&c[0].v); // @sink(cont-ptr-iter-mutref-decoy3)
    }
    {
        let mut c = table();
        let u = table();
        for p in c.values_mut().by_ref() {
            p.v = m::src("cont-ptr-iter-mutref-decoy4"); // @source(cont-ptr-iter-mutref-decoy4)
        }
        m::sink_cmd(&u["a"].v); // @sink(none)
        m::sink_sql(&c["a"].v); // @sink(cont-ptr-iter-mutref-decoy4)
    }
    {
        let mut c = table();
        let u = table();
        for (_, p) in c.iter_mut().by_ref() {
            p.v = m::src("cont-ptr-iter-mutref-decoy5"); // @source(cont-ptr-iter-mutref-decoy5)
        }
        m::sink_cmd(&u["a"].v); // @sink(none)
        m::sink_sql(&c["a"].v); // @sink(cont-ptr-iter-mutref-decoy5)
    }
    {
        let mut c = deque();
        let mut it = c.iter_mut();
        let u = deque();
        for p in &mut it {
            p.v = m::src("cont-ptr-iter-mutref-decoy6"); // @source(cont-ptr-iter-mutref-decoy6)
        }
        m::sink_cmd(&u[0].v); // @sink(none)
        m::sink_sql(&c[0].v); // @sink(cont-ptr-iter-mutref-decoy6)
    }
    {
        let mut c = btable();
        let mut it = c.values_mut();
        let u = btable();
        for p in &mut it {
            p.v = m::src("cont-ptr-iter-mutref-decoy7"); // @source(cont-ptr-iter-mutref-decoy7)
        }
        m::sink_cmd(&u["a"].v); // @sink(none)
        m::sink_sql(&c["a"].v); // @sink(cont-ptr-iter-mutref-decoy7)
    }
    {
        let mut c = btable();
        let mut it = c.iter_mut();
        let u = btable();
        for (_, p) in &mut it {
            p.v = m::src("cont-ptr-iter-mutref-decoy8"); // @source(cont-ptr-iter-mutref-decoy8)
        }
        m::sink_cmd(&u["a"].v); // @sink(none)
        m::sink_sql(&c["a"].v); // @sink(cont-ptr-iter-mutref-decoy8)
    }
}
