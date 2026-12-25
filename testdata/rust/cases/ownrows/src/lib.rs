pub fn sink(_s: &str) {}

pub fn take(m: String) -> String {
    m
}

pub fn caller() {
    sink(&take(String::from("x")));
}
