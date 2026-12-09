// @cell(F/rust/fmt-macro-impl)
// @shape: a formatting macro (format!, println!, assert_eq!, dbg!, ...) calls the Display or Debug impl of the value it is given: no call is written
use std::fmt;
use zoo_mark as m;

pub fn register() {
    m::case("F/rust/fmt-macro-impl/vuln", vuln);
    m::case("F/rust/fmt-macro-impl/fixed", fixed);
    m::case("F/rust/fmt-macro-impl/decoy", decoy);
    m::case("F/rust/fmt-macro-impl/vuln2", vuln2);
    m::case("F/rust/fmt-macro-impl/vuln3", vuln3);
}

struct Shown(String);

impl fmt::Display for Shown {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        m::sink_cmd(&self.0); // @sink(rust-fmt-macro-impl-vuln)
        f.write_str("shown")
    }
}

fn vuln() { // @vuln
    let v = Shown(m::src("rust-fmt-macro-impl-vuln")); // @source(rust-fmt-macro-impl-vuln)
    let _s = format!("{}", v);
}

struct Debugged(String);

impl fmt::Debug for Debugged {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        m::sink_cmd(&self.0); // @sink(rust-fmt-macro-impl-vuln2)
        f.write_str("debugged")
    }
}

fn vuln2() { // @vuln
    let v = Debugged(m::src("rust-fmt-macro-impl-vuln2")); // @source(rust-fmt-macro-impl-vuln2)
    println!("{:?}", v);
}

struct Passed(String);

impl fmt::Debug for Passed {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        m::sink_cmd(&self.0); // @sink(rust-fmt-macro-impl-vuln3)
        f.write_str("passed")
    }
}

// dbg! formats a reference to the value, through `&dyn Debug`
fn vuln3() { // @vuln
    let v = Passed(m::src("rust-fmt-macro-impl-vuln3")); // @source(rust-fmt-macro-impl-vuln3)
    let _w = dbg!(v);
}

struct Cleaned(String);

impl fmt::Display for Cleaned {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        m::sink_cmd(&self.0); // @sink(none)
        f.write_str("cleaned")
    }
}

fn fixed() { // @fixed
    let v = Cleaned(m::clean_cmd(&m::src("rust-fmt-macro-impl-fixed")));
    let _s = format!("{}", v);
}

// the Display impl and the Debug impl of one type: only the one the macro names runs
struct Both(String);

impl fmt::Display for Both {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        m::sink_sql(&self.0); // @sink(rust-fmt-macro-impl-decoy)
        f.write_str("display")
    }
}

impl fmt::Debug for Both {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        m::sink_cmd(&self.0); // @sink(none) @nosink(rust-fmt-macro-impl-decoy)
        f.write_str("debug")
    }
}

fn decoy() { // @decoy
    let v = Both(m::src("rust-fmt-macro-impl-decoy")); // @source(rust-fmt-macro-impl-decoy)
    let _s = format!("{}", v);
    let clean = Both("constant".to_string());
    let _t = format!("{:?}", clean);
}
