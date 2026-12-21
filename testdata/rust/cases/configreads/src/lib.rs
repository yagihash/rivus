// The functions of std::env that read configuration return the deployment's value: what is given to the call (the name) does not
// come back out of it. A case is a function with a source; its name ends in F (a finding: the flow is real) or C (no finding).
// (cmd/rivus/configreads_test.go)

pub fn source() -> String {
    String::new()
}

pub fn sink(_s: &str) {}

pub fn direct_f() {
    let s = source();
    sink(&s);
}

pub fn env_var_c() {
    let k = source();
    let v = std::env::var(&k).unwrap_or_default();
    sink(&v);
}

pub fn env_var_os_c() {
    let k = source();
    let v = std::env::var_os(&k);
    sink(&format!("{:?}", v));
}
