fn source() -> String {
    String::new()
}

fn sink(_s: String) {}

// the input goes in as a: the row finds it
fn pass_a() {
    sink(dep::direct(source(), String::new()));
}

// the input goes in as b: the body finds it
fn pass_b() {
    sink(dep::direct(String::new(), source()));
}

fn main() {
    pass_a();
    pass_b();
}
